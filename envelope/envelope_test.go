package envelope

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadGolden(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// mutate decodes a golden, applies f, and re-encodes.
func mutate(t *testing.T, name string, f func(m map[string]any)) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(loadGolden(t, name), &m); err != nil {
		t.Fatal(err)
	}
	f(m)
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func mustRefuse(t *testing.T, errs []Error, wantCode Code, wantPath string) {
	t.Helper()
	if len(errs) == 0 {
		t.Fatalf("accepted, want %s at %s", wantCode, wantPath)
	}
	for _, e := range errs {
		if e.Code == wantCode && e.Path == wantPath {
			return
		}
	}
	t.Fatalf("missing %s at %s in %v", wantCode, wantPath, errs)
}

func TestDuplicateKeysRefused(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		call func([]byte) []Error
	}{
		{"task-top", `{"schemaVersion":"studio-task/v1","schemaVersion":"studio-task/v1"}`,
			func(b []byte) []Error { _, e := ValidateTask(b); return e }},
		{"task-nested", `{"repo":{"org":"a","org":"b"}}`,
			func(b []byte) []Error { _, e := ValidateTask(b); return e }},
		{"plan-nested", `{"target":{"repo":"x","repo":"y"}}`,
			func(b []byte) []Error { _, e := ValidatePlan(b); return e }},
		{"command-top", `{"command":"PAUSE_TASK","command":"PAUSE_TASK"}`,
			func(b []byte) []Error { _, e := ValidateCommand(b); return e }},
		{"slack-nested", `{"command":{"command":"PAUSE_TASK","command":"PAUSE_TASK"}}`,
			func(b []byte) []Error { _, e := ValidateSlack(b); return e }},
		{"receipt-array-ok", `{"correlates":["a","a"]}`,
			nil}, // arrays may repeat; must NOT trip the walk (fails later on schema)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.call == nil {
				if err := rejectDuplicateKeys([]byte(tc.raw)); err != nil {
					t.Fatalf("array values flagged: %v", err)
				}
				return
			}
			mustRefuse(t, tc.call([]byte(tc.raw)), ESchema, "$")
		})
	}
}

func TestDecodeSizeBound(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal(loadGolden(t, "plan.json"), &m); err != nil {
		t.Fatal(err)
	}
	m["objective"] = ""
	base, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	// Exactly at the cap: accepted.
	m["objective"] = strings.Repeat("x", MaxEnvelopeBytes-len(base))
	raw, _ := json.Marshal(m)
	if len(raw) != MaxEnvelopeBytes {
		t.Fatalf("boundary size = %d", len(raw))
	}
	if _, errs := ValidatePlan(raw); len(errs) != 0 {
		t.Fatalf("boundary errs = %v", errs)
	}
	// One byte over: refused.
	m["objective"] = strings.Repeat("x", MaxEnvelopeBytes-len(base)+1)
	raw, _ = json.Marshal(m)
	if _, errs := ValidatePlan(raw); len(errs) == 0 {
		t.Fatal("oversize accepted")
	}
}

func TestTaskGolden(t *testing.T) {
	doc, errs := ValidateTask(loadGolden(t, "task.json"))
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	if doc.TaskID == "" || doc.State != "PLAN_READY" {
		t.Fatalf("doc = %+v", doc)
	}
}

func TestTaskRefusals(t *testing.T) {
	cases := []struct {
		name string
		raw  func(t *testing.T) []byte
		code Code
		path string
	}{
		{"unknown-field", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) { m["bogus"] = 1 })
		}, ESchema, "$"},
		{"nested-unknown", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["repo"].(map[string]any)["bogus"] = 1
			})
		}, ESchema, "$"},
		{"bad-version", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) { m["schemaVersion"] = "studio-task/v9" })
		}, ESchemaVersion, "$.schemaVersion"},
		{"bad-uuid", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) { m["taskId"] = "not-a-uuid" })
		}, ESchema, "$.taskId"},
		{"v4-uuid-refused", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["taskId"] = "0192e3d4-9f8a-4b6c-8d5e-4f3a2b1c0d9e"
			})
		}, ESchema, "$.taskId"},
		{"bad-state", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) { m["state"] = "DREAMING" })
		}, ESchema, "$.state"},
		{"bad-digest", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["promptBundle"].(map[string]any)["digest"] = "xyz"
			})
		}, ESchema, "$.promptBundle.digest"},
		{"upper-digest", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["promptBundle"].(map[string]any)["digest"] = strings.Repeat("A", 64)
			})
		}, ESchema, "$.promptBundle.digest"},
		{"bad-sha", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["repo"].(map[string]any)["baseSha"] = "zzz"
			})
		}, ESchema, "$.repo.baseSha"},
		{"offset-time", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) { m["createdAt"] = "2026-12-02T10:00:00+02:00" })
		}, ESchema, "$.createdAt"},
		{"float-budget", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["budgets"].(map[string]any)["tokens"] = 1.5
			})
		}, ESchema, "$"},
		{"negative-budget", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) {
				m["budgets"].(map[string]any)["tokens"] = -5
			})
		}, ESchema, "$.budgets.tokens"},
		{"empty-approval", func(t *testing.T) []byte {
			return mutate(t, "task.json", func(m map[string]any) { m["approvals"] = []string{""} })
		}, ESchema, "$.approvals[0]"},
		{"trailing", func(t *testing.T) []byte {
			return append(loadGolden(t, "task.json"), " "[0], '{', '}')
		}, ESchema, "$"},
		{"empty", func(t *testing.T) []byte { return []byte{} }, ESchema, "$"},
		{"wrong-shape", func(t *testing.T) []byte { return []byte(`[]`) }, ESchema, "$"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ValidateTask(tc.raw(t))
			mustRefuse(t, errs, tc.code, tc.path)
		})
	}
}

func TestPlanGoldenAndPins(t *testing.T) {
	doc, errs := ValidatePlan(loadGolden(t, "plan.json"))
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	if doc.PlanID != "plan-9" || len(doc.Skills) != 1 {
		t.Fatalf("doc = %+v", doc)
	}
	// COMPLETION PIN: revision 1 plans omit parentRevision.
	raw := mutate(t, "plan.json", func(m map[string]any) {
		m["revision"] = "1"
		delete(m, "parentRevision")
	})
	if _, errs := ValidatePlan(raw); len(errs) != 0 {
		t.Fatalf("rev-1 errs = %v", errs)
	}
}

func TestPlanRefusals(t *testing.T) {
	cases := []struct {
		name string
		raw  func(t *testing.T) []byte
		code Code
		path string
	}{
		{"unknown-field", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) { m["bogus"] = 1 })
		}, ESchema, "$"},
		{"bad-version", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) { m["schemaVersion"] = "studio-plan/v0" })
		}, ESchemaVersion, "$.schemaVersion"},
		{"missing-authorizes", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) { m["authorizes"] = "" })
		}, ESchema, "$.authorizes"},
		{"missing-does-not", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) { delete(m, "doesNotAuthorize") })
		}, ESchema, "$.doesNotAuthorize"},
		{"bad-skill-digest", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) {
				m["skills"].([]any)[0].(map[string]any)["digest"] = "short"
			})
		}, ESchema, "$.skills[0].digest"},
		{"empty-design", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) {
				m["design"] = []any{map[string]any{}}
			})
		}, ESchema, "$.design[0]"},
		{"string-node", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) {
				m["taskDag"].(map[string]any)["nodes"] = []any{"build"}
			})
		}, ESchema, "$.taskDag.nodes[0]"},
		{"empty-rollback", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) { m["rollback"] = "" })
		}, ESchema, "$.rollback"},
		{"negative-retries", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) {
				m["retryPolicy"].(map[string]any)["maxRetries"] = -1
			})
		}, ESchema, "$.retryPolicy.maxRetries"},
		{"bad-taskid", func(t *testing.T) []byte {
			return mutate(t, "plan.json", func(m map[string]any) { m["taskId"] = "x" })
		}, ESchema, "$.taskId"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ValidatePlan(tc.raw(t))
			mustRefuse(t, errs, tc.code, tc.path)
		})
	}
}

func TestCommandGoldenAndPins(t *testing.T) {
	doc, errs := ValidateCommand(loadGolden(t, "approve.json"))
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	if doc.Command != "APPROVE_PLAN" {
		t.Fatalf("doc = %+v", doc)
	}
	// COMPLETION PINS: non-plan commands carry no binding; binding on a
	// non-approve command refuses.
	reject := mutate(t, "approve.json", func(m map[string]any) {
		m["command"] = "REJECT_PLAN"
		for _, k := range []string{"promptDigest", "repo", "baseSha", "actionSet", "skillVersions", "permissions", "budget", "expiry"} {
			delete(m, k)
		}
	})
	if _, errs := ValidateCommand(reject); len(errs) != 0 {
		t.Fatalf("reject errs = %v", errs)
	}
	bound := mutate(t, "approve.json", func(m map[string]any) { m["command"] = "CANCEL_TASK" })
	_, errs2 := ValidateCommand(bound)
	mustRefuse(t, errs2, ESchema, "$")
}

func TestCommandRefusals(t *testing.T) {
	cases := []struct {
		name string
		raw  func(t *testing.T) []byte
		code Code
		path string
	}{
		{"bad-verb", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) { m["command"] = "MERGE_NOW" })
		}, ESchema, "$.command"},
		{"bad-channel", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) { m["channel"] = "sms" })
		}, ESchema, "$.channel"},
		{"missing-target", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) { m["targetRevision"] = "" })
		}, ESchema, "$.targetRevision"},
		{"digest-without-revision", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) {
				m["command"] = "PAUSE_TASK"
				m["targetRevision"] = ""
				for _, k := range []string{"promptDigest", "repo", "baseSha", "actionSet", "skillVersions", "permissions", "budget", "expiry"} {
					delete(m, k)
				}
			})
		}, ESchema, "$.targetDigest"},
		{"missing-expiry", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) { m["expiry"] = "" })
		}, ESchema, "$.expiry"},
		{"unknown-field", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) { m["bogus"] = 1 })
		}, ESchema, "$"},
		{"bad-time", func(t *testing.T) []byte {
			return mutate(t, "approve.json", func(m map[string]any) { m["timestamp"] = "yesterday" })
		}, ESchema, "$.timestamp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ValidateCommand(tc.raw(t))
			mustRefuse(t, errs, tc.code, tc.path)
		})
	}
}

func TestSlackGolden(t *testing.T) {
	doc, errs := ValidateSlack(loadGolden(t, "slack.json"))
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	if doc.ProviderEventID != "ev-1" || doc.Command.Command != "APPROVE_PLAN" {
		t.Fatalf("doc = %+v", doc)
	}
	// Embedded command errors carry $.command paths.
	raw := mutate(t, "slack.json", func(m map[string]any) {
		m["command"].(map[string]any)["channel"] = "sms"
	})
	_, errs2 := ValidateSlack(raw)
	mustRefuse(t, errs2, ESchema, "$.command.channel")
	// Missing proof refuses.
	raw2 := mutate(t, "slack.json", func(m map[string]any) { m["threadTaskProof"] = "" })
	_, errs3 := ValidateSlack(raw2)
	mustRefuse(t, errs3, ESchema, "$.threadTaskProof")
}

func TestReceiptGolden(t *testing.T) {
	doc, errs := ValidateReceipt(loadGolden(t, "receipt.json"))
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	if doc.Kind != "effect" || doc.Mode != "live" {
		t.Fatalf("doc = %+v", doc)
	}
}

func TestReceiptRefusals(t *testing.T) {
	cases := []struct {
		name string
		raw  func(t *testing.T) []byte
		code Code
		path string
	}{
		{"bad-version", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["schemaVersion"] = "studio-receipt/v9" })
		}, ESchemaVersion, "$.schemaVersion"},
		{"bad-kind", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["kind"] = "maybe" })
		}, ESchema, "$.kind"},
		{"bad-mode", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["mode"] = "live-ish" })
		}, ESchema, "$.mode"},
		{"string-detail", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["detail"] = "timeout" })
		}, ESchema, "$.detail"},
		{"empty-detail", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["detail"] = map[string]any{} })
		}, ESchema, "$.detail"},
		{"bad-taskid", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["taskId"] = "rcpt-task" })
		}, ESchema, "$.taskId"},
		{"unknown-field", func(t *testing.T) []byte {
			return mutate(t, "receipt.json", func(m map[string]any) { m["bogus"] = 1 })
		}, ESchema, "$"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ValidateReceipt(tc.raw(t))
			mustRefuse(t, errs, tc.code, tc.path)
		})
	}
}
