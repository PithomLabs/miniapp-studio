package intake

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// DeliverKind is the outbox job kind for bundle deliveries.
const DeliverKind = "bundle-deliver"

// MaxDeliverAttempts bounds poison-delivery retries (mirrors the poll
// worker: terminal + UNKNOWN past the cap).
const MaxDeliverAttempts = 10

// DeliverPayload is the outbox job body: which bundle, to which
// generator endpoint. The fetch ref is minted at delivery time (fresh
// window), never stored in the job row. Target is explicit config
// (W3 enqueues with the task's generator URL).
type DeliverPayload struct {
	ManifestID string `json:"manifest_id"`
	Target     string `json:"target"`
}

// Commander sends one bundle_deliver command. Production signs over
// HTTPS; tests inject fakes. Sent outside any tx.
type Commander interface {
	Deliver(ctx context.Context, target, manifestID, digest, ref string) error
}

// DeliverOnce claims one delivery job, mints a fresh fetch ref, and
// sends it. Claimed=false means no job awaited. A commander failure
// requeues (the minted ref was never spent — it expires harmlessly).
func DeliverOnce(ctx context.Context, pool *pgxpool.Pool, tenant, claimer string, claimTTLSeconds int64, fetchKey []byte, fetchTTL time.Duration, cmd Commander) (claimed bool, err error) {
	if pool == nil || cmd == nil {
		return false, fmt.Errorf("intake: deliver requires pool and commander")
	}
	if !orch.ValidTenantID(tenant) {
		return false, fmt.Errorf("intake: invalid tenant")
	}
	var job orch.OutboxItem
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		got, err := orch.ClaimKind(ctx, tx, tenant, claimer, DeliverKind, 1, claimTTLSeconds)
		if err != nil {
			return err
		}
		if len(got) == 0 {
			return nil
		}
		job = got[0]
		return nil
	})
	if err != nil {
		return false, err
	}
	if job.ID == 0 {
		return false, nil
	}
	fail := func(reason string) (bool, error) {
		detail, _ := json.Marshal(map[string]string{"job": fmt.Sprint(job.ID), "reason": reason})
		err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
			terminal := true
			if reason == "command failed" {
				n, err := attempts(ctx, pool, tenant, job.ID)
				if err != nil {
					return err
				}
				terminal = n >= MaxDeliverAttempts
			}
			if err := orch.Fail(ctx, tx, job.ID, terminal); err != nil {
				return err
			}
			if terminal {
				_, _, err := orch.Record(ctx, tx, tenant, "deliver", fmt.Sprint(job.ID), fmt.Sprintf("deliver:%d", job.ID), detail)
				return err
			}
			return nil
		})
		return true, err
	}
	var payload DeliverPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fail(fmt.Sprintf("bad payload: %v", err))
	}
	if payload.ManifestID == "" || payload.Target == "" {
		return fail("payload lacks manifest or target")
	}
	var digest string
	err = store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT digest FROM studio.prompt_bundles WHERE tenant_id = $1 AND manifest_id = $2`,
			tenant, payload.ManifestID).Scan(&digest)
	})
	if err != nil {
		return fail("bundle not found")
	}
	ref, err := IssueFetchRef(fetchKey, tenant, payload.ManifestID, digest, fetchTTL, time.Now().UTC())
	if err != nil {
		return fail(fmt.Sprintf("issue: %v", err))
	}
	if err := cmd.Deliver(ctx, payload.Target, payload.ManifestID, digest, ref); err != nil {
		return fail("command failed")
	}
	if err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		return orch.Done(ctx, tx, job.ID)
	}); err != nil {
		return true, err
	}
	return true, nil
}
