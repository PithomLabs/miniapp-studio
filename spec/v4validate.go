package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PithomLabs/miniapp-studio/secretspan"
)

// V4Errors is a v4 validation failure list.
type V4Errors []Error

func (e V4Errors) Error() string {
	parts := make([]string, 0, len(e))
	for _, v := range e {
		parts = append(parts, v.Error())
	}
	return strings.Join(parts, "; ")
}

// ParseV4 decodes and validates a v4 document per miniappspec_v4.md
// §10: strict decode (unknown fields, duplicate keys, wrong types,
// trailing values refuse), exact schema version, non-empty ordered
// messages, all six fields per message, speaker enum, platform ID
// formats, RFC 3339 timestamps, unique message IDs, valid UTF-8,
// and terminal-spoofing control characters refused (multiline text
// preserved). Message content matching a known secret span is refused
// outright (refuse-only: no flag, no override). It never reorders,
// rewrites, or interprets content.
//
// Secret detection uses the shared span table (secretspan package,
// a leaf so no import cycle): pattern detection is not proof that
// arbitrary secrets are absent — unknown shapes pass by design.
func ParseV4(raw []byte) (V4Doc, []Error) {
	var errs []Error
	fail := func(code Code, path, format string, args ...any) {
		errs = append(errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if !utf8.Valid(raw) {
		return V4Doc{}, []Error{{Code: ESchema, Path: "$", Message: "invalid UTF-8"}}
	}
	if err := checkDuplicateJSONKeys(raw); err != nil {
		return V4Doc{}, []Error{{Code: ESchema, Path: "$", Message: err.Error()}}
	}
	var doc V4Doc
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return V4Doc{}, []Error{{Code: ESchema, Path: "$", Message: "invalid JSON: " + err.Error()}}
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return V4Doc{}, []Error{{Code: ESchema, Path: "$", Message: "trailing data after JSON document"}}
	}
	if doc.SchemaVersion != SchemaV4 {
		fail(ESchemaVersion, "$.schemaVersion", "want exactly %q", SchemaV4)
	}
	if len(doc.Messages) == 0 {
		fail(ESchema, "$.messages", "messages must be non-empty")
	}
	seen := map[string]int{}
	for i, m := range doc.Messages {
		p := fmt.Sprintf("$.messages[%d]", i)
		checkV4ID(fail, p+".messageId", m.MessageID)
		checkV4ID(fail, p+".conversationId", m.ConversationID)
		if m.Speaker != SpeakerHuman && m.Speaker != SpeakerAgent {
			fail(ESchema, p+".speaker", "want %q or %q", SpeakerHuman, SpeakerAgent)
		}
		if m.ActorID == "" {
			fail(ESchema, p+".actorId", "actorId is required")
		} else if !DisplayOK(m.ActorID, false) {
			fail(ESchema, p+".actorId", "actorId has unsafe characters")
		}
		if _, err := time.Parse(time.RFC3339, m.CreatedAt); err != nil {
			fail(ESchema, p+".createdAt", "createdAt must be RFC 3339: %v", err)
		}
		if m.Content == "" {
			fail(ESchema, p+".content", "content is required")
		} else if !DisplayOK(m.Content, true) {
			fail(ESchema, p+".content", "content has unsafe control characters")
		}
		// Independent security property: secret presence is always
		// reported explicitly, alongside any other content issue.
		if secretspan.MatchSecretSpan(m.Content) {
			fail(ESecret, p+".content", "content matches a known secret pattern")
		}
		if prev, dup := seen[m.MessageID]; dup && m.MessageID != "" {
			fail(ESchema, p+".messageId", "duplicate messageId (first at messages[%d])", prev)
		} else {
			seen[m.MessageID] = i
		}
	}
	if len(errs) > 0 {
		return V4Doc{}, errs
	}
	return doc, nil
}

// checkV4ID validates a platform opaque ID: the 32-lowercase-hex
// shape produced by the shared randomID generator.
func checkV4ID(fail func(Code, string, string, ...any), path, id string) {
	if len(id) != 32 {
		fail(ESchema, path, "ID must be 32 lowercase hex chars")
		return
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			fail(ESchema, path, "ID must be 32 lowercase hex chars")
			return
		}
	}
}

// checkDuplicateJSONKeys reports any duplicate object key in raw.
// encoding/json cannot detect these, so a token walk does: malformed
// input stays silent here (strict decode reports it instead).
func checkDuplicateJSONKeys(raw []byte) error {
	type level struct {
		obj       bool
		keys      map[string]struct{}
		expectKey bool
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var stack []level
	valueDone := func() {
		if n := len(stack); n > 0 && stack[n-1].obj {
			stack[n-1].expectKey = true
		}
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return nil
		}
		switch t := tok.(type) {
		case json.Delim:
			switch t {
			case '{', '[':
				valueDone()
				l := level{keys: map[string]struct{}{}, expectKey: true}
				l.obj = (t == '{')
				stack = append(stack, l)
			default:
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
				valueDone()
			}
		case string:
			if n := len(stack); n > 0 && stack[n-1].obj && stack[n-1].expectKey {
				if _, dup := stack[n-1].keys[t]; dup {
					return fmt.Errorf("duplicate object key %q", t)
				}
				stack[n-1].keys[t] = struct{}{}
				stack[n-1].expectKey = false
			} else {
				valueDone()
			}
		default:
			valueDone()
		}
	}
}
