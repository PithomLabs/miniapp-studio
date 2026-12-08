package kerneltest

import (
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

// Memory suites: every Kernel contract holds on the in-memory
// implementations with no database (T1).

func TestK1Identity(t *testing.T) { CheckIdentity(t) }

func TestK2Tenant(t *testing.T) { CheckTenant(t) }

func TestK3AuthzStatic(t *testing.T) {
	CheckAuthz(t, "static", authz.NewStaticPolicy([]authz.Grant{
		{Subject: "owner", Object: "campaign:7", Operation: "send"},
	}))
}

func TestK4AuditMemory(t *testing.T) {
	m := &audit.Memory{}
	CheckAuditSink(t, "memory", m, m.Events)
}

func TestK6IdempotencyMemory(t *testing.T) {
	CheckIdempotencyStore(t, "memory", func() idempotency.Store {
		return idempotency.NewMemory()
	})
}

func TestK6FencesMemory(t *testing.T) {
	CheckFencedLeases(t, "memory", func() idempotency.Store {
		return idempotency.NewMemory()
	})
}

func TestTickRedriveMemory(t *testing.T) {
	CheckTickRedrive(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestDoEffectFencesMemory(t *testing.T) {
	CheckDoEffectFences(t, "memory", func() *minirun.Stores {
		s := minirun.MemoryStores()
		s.Authz = authz.NewStaticPolicy([]authz.Grant{
			{Subject: "owner", Object: "campaign:7", Operation: "send"},
		})
		return s
	})
}

func TestCursorMemory(t *testing.T) {
	CheckCursor(t, "memory", func() minirun.CursorStore {
		return minirun.NewMemoryCursor()
	})
}

func TestBatchRedriveMemory(t *testing.T) {
	CheckBatchRedrive(t, "memory", func() *minirun.Stores {
		s := minirun.MemoryStores()
		s.Authz = authz.NewStaticPolicy([]authz.Grant{
			{Subject: "owner", Object: "campaign:7", Operation: "send"},
		})
		return AllowRunnerAuthz(s)
	})
}

func TestEvidenceFailureMemory(t *testing.T) {
	CheckEvidenceFailure(t, "memory", func() *minirun.Stores {
		s := minirun.MemoryStores()
		s.Authz = authz.NewStaticPolicy([]authz.Grant{
			{Subject: "owner", Object: "campaign:7", Operation: "send"},
		})
		return AllowRunnerAuthz(s)
	})
}

func TestBatchKeyIsolationMemory(t *testing.T) {
	CheckBatchKeyIsolation(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestK5JournalMemory(t *testing.T) {
	CheckJournal(t, "memory", func() journal.Store {
		return journal.NewMemory()
	})
}

func TestK7Retry(t *testing.T) { CheckRetry(t) }

func TestK8ReceiptsMemory(t *testing.T) {
	CheckReceipts(t, "memory", func() receipts.Store {
		return receipts.NewMemory()
	})
}

func TestTickMemory(t *testing.T) {
	CheckTick(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestBatchMemory(t *testing.T) {
	CheckBatch(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestDoEffectMemory(t *testing.T) {
	CheckDoEffect(t, "memory", func() *minirun.Stores {
		s := minirun.MemoryStores()
		s.Authz = authz.NewStaticPolicy([]authz.Grant{
			{Subject: "owner", Object: "campaign:7", Operation: "send"},
		})
		return s
	})
}

func allowMemoryStores() *minirun.Stores {
	s := minirun.MemoryStores()
	s.Authz = authz.NewStaticPolicy([]authz.Grant{
		{Subject: "owner", Object: "campaign:7", Operation: "send"},
	})
	return AllowRunnerAuthz(s)
}

func readMemoryAudit(s *minirun.Stores) []audit.Event {
	return s.Audit.(*audit.Memory).Events()
}

func TestAuthorizedLifecycleMemory(t *testing.T) {
	CheckAuthorizedLifecycle(t, "memory", allowMemoryStores, readMemoryAudit)
}

func TestAtomicRaceMemory(t *testing.T) {
	CheckAtomicRace(t, "memory", allowMemoryStores, readMemoryAudit)
}

func TestAtomicCrashMemory(t *testing.T) {
	CheckAtomicCrash(t, "memory", allowMemoryStores, readMemoryAudit)
}

func TestSuccessReadbacksMemory(t *testing.T) {
	CheckSuccessReadbacks(t, "memory", allowMemoryStores, readMemoryAudit)
}

func TestTickAuthzMemory(t *testing.T) {
	CheckTickAuthz(t, "memory", minirun.MemoryStores, readMemoryAudit)
}

func TestBatchAuthzMemory(t *testing.T) {
	CheckBatchAuthz(t, "memory", minirun.MemoryStores, readMemoryAudit)
}

func TestDecideRecheckMemory(t *testing.T) {
	CheckDecideRecheck(t, "memory", minirun.MemoryStores, readMemoryAudit)
}

func TestTickTimeoutMemory(t *testing.T) {
	CheckTickTimeout(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	}, readMemoryAudit)
}

func TestBatchBoundsMemory(t *testing.T) {
	CheckBatchBounds(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	}, readMemoryAudit)
}

func TestTickEffectCompositionMemory(t *testing.T) {
	CheckTickEffectComposition(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestTickTenantMemory(t *testing.T) {
	CheckTickTenant(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestBatchTenantMemory(t *testing.T) {
	CheckBatchTenant(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestCrashMidChunkMemory(t *testing.T) {
	CheckCrashMidChunk(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestSelectiveRetryMemory(t *testing.T) {
	CheckSelectiveRetry(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestItemSingleChargeMemory(t *testing.T) {
	CheckItemSingleCharge(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestDuplicateItemDeliveryMemory(t *testing.T) {
	CheckDuplicateItemDelivery(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestItemRenewalStanddownMemory(t *testing.T) {
	CheckItemRenewalStanddown(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestConflictRedriveConvergeMemory(t *testing.T) {
	CheckConflictRedriveConverge(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestConflictingListsMemory(t *testing.T) {
	CheckConflictingLists(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestOrderingEnforcedMemory(t *testing.T) {
	CheckOrderingEnforced(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestRetryExhaustionReportMemory(t *testing.T) {
	CheckRetryExhaustionReport(t, "memory", func() *minirun.Stores {
		return AllowRunnerAuthz(minirun.MemoryStores())
	})
}

func TestCancelLifecycleMemory(t *testing.T) {
	CheckCancelLifecycle(t, "memory", minirun.MemoryStores, readMemoryAudit, newMemCancelPolicy)
}
