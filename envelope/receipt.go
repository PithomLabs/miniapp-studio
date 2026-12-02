package envelope

import "fmt"

// ReceiptSchemaVersion is the only accepted receipt version.
const ReceiptSchemaVersion = "studio-receipt/v1"

var receiptKinds = map[string]bool{
	"decision": true, "refusal": true, "void": true, "effect": true, "error": true,
}

var receiptModes = map[string]bool{
	"live": true, "scripted-double": true, "mock": true,
}

// ReceiptDigests binds the exact decided artifacts. COMPLETION: the table
// mixes "IDs + SHA-256 hex" without per-field shapes, so each entry is a
// required non-empty string with no ID-vs-digest distinction enforced.
type ReceiptDigests struct {
	Prompt string `json:"prompt"`
	Plan   string `json:"plan"`
	Target string `json:"target"`
}

// ReceiptProvider names the provenance source.
type ReceiptProvider struct {
	Name      string `json:"name"`
	RequestID string `json:"requestId"`
}

// Receipt is one studio-receipt/v1 decision/refusal/effect record.
type Receipt struct {
	SchemaVersion string          `json:"schemaVersion"`
	ReceiptID     string          `json:"receiptId"`
	TaskID        string          `json:"taskId"`
	Correlates    []string        `json:"correlates"`
	Kind          string          `json:"kind"`
	Actor         string          `json:"actor"`
	Channel       string          `json:"channel"`
	At            string          `json:"at"`
	Digests       ReceiptDigests  `json:"digests"`
	Detail        any             `json:"detail"`
	Provider      ReceiptProvider `json:"provider"`
	Mode          string          `json:"mode"`
}

// ValidateReceipt strict-validates one receipt document.
func ValidateReceipt(raw []byte) (*Receipt, []Error) {
	var r Receipt
	if err := decodeStrict(raw, &r); err != nil {
		return nil, []Error{{Code: ESchema, Path: "$", Message: err.Error()}}
	}
	var errs []Error
	fail := func(code Code, path, format string, args ...any) {
		errs = append(errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if r.SchemaVersion != ReceiptSchemaVersion {
		fail(ESchemaVersion, "$.schemaVersion", "want exactly %q", ReceiptSchemaVersion)
	}
	requireString(fail, "$.receiptId", r.ReceiptID)
	if !isUUID7(r.TaskID) {
		fail(ESchema, "$.taskId", "want uuid7")
	}
	checkStringArray(fail, "$.correlates", r.Correlates)
	if !receiptKinds[r.Kind] {
		fail(ESchema, "$.kind", "want decision, refusal, void, effect, or error")
	}
	// COMPLETION: actor/channel vocabularies stay open — receipts also
	// cover orchestrator/system effects beyond box|slack humans.
	requireString(fail, "$.actor", r.Actor)
	requireString(fail, "$.channel", r.Channel)
	if !isRFC3339UTC(r.At) {
		fail(ESchema, "$.at", "want RFC 3339 UTC")
	}
	requireString(fail, "$.digests.prompt", r.Digests.Prompt)
	requireString(fail, "$.digests.plan", r.Digests.Plan)
	requireString(fail, "$.digests.target", r.Digests.Target)
	// COMPLETION: "typed reason" reads as a non-empty object; a bare
	// string carries no type.
	if m, ok := r.Detail.(map[string]any); !ok || len(m) == 0 {
		fail(ESchema, "$.detail", "want non-empty object")
	}
	requireString(fail, "$.provider.name", r.Provider.Name)
	if !receiptModes[r.Mode] {
		fail(ESchema, "$.mode", "want live, scripted-double, or mock")
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return &r, nil
}
