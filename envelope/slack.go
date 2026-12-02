package envelope

import "fmt"

// SlackEnvelope maps one Slack message/action onto the approval-command
// shape plus provider proofs. COMPLETION: field names below follow the
// table prose (provider event ID, thread→task proof, sender→identity
// proof, signature result, received-at); signature vocabulary stays open
// for W2, which implements verification (roadmap §9.4).
type SlackEnvelope struct {
	Command             ApprovalCommand `json:"command"`
	ProviderEventID     string          `json:"providerEventId"`
	ThreadTaskProof     string          `json:"threadTaskProof"`
	SenderIdentityProof string          `json:"senderIdentityProof"`
	SignatureResult     string          `json:"signatureResult"`
	ReceivedAt          string          `json:"receivedAt"`
}

// ValidateSlack strict-validates one Slack event envelope, including its
// embedded approval command (paths prefixed $.command).
func ValidateSlack(raw []byte) (*SlackEnvelope, []Error) {
	var s SlackEnvelope
	if err := decodeStrict(raw, &s); err != nil {
		return nil, []Error{{Code: ESchema, Path: "$", Message: err.Error()}}
	}
	var errs []Error
	fail := func(code Code, path, format string, args ...any) {
		errs = append(errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	validateCommandValue(s.Command, "$.command", fail)
	requireString(fail, "$.providerEventId", s.ProviderEventID)
	requireString(fail, "$.threadTaskProof", s.ThreadTaskProof)
	requireString(fail, "$.senderIdentityProof", s.SenderIdentityProof)
	requireString(fail, "$.signatureResult", s.SignatureResult)
	if !isRFC3339UTC(s.ReceivedAt) {
		fail(ESchema, "$.receivedAt", "want RFC 3339 UTC")
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return &s, nil
}
