package spec

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v4idA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const v4idB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
const v4conv = "cccccccccccccccccccccccccccccccc"

func v4msg(id, speaker, content string) V4Message {
	return V4Message{
		MessageID: id, ConversationID: v4conv, Speaker: speaker,
		ActorID: "user_7", CreatedAt: "2026-12-01T09:00:00Z", Content: content,
	}
}

func v4doc(msgs ...V4Message) V4Doc {
	return V4Doc{SchemaVersion: SchemaV4, Messages: msgs}
}

func mustMarshalV4(t *testing.T, doc V4Doc) []byte {
	t.Helper()
	raw, err := MarshalV4(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func parseErr(t *testing.T, raw []byte) []Error {
	t.Helper()
	_, errs := ParseV4(raw)
	if len(errs) == 0 {
		t.Fatal("accepted, want refusal")
	}
	return errs
}

func TestV4RoundTrip(t *testing.T) {
	doc := v4doc(v4msg(v4idA, SpeakerHuman, "Build it.\nSecond line."), v4msg(v4idB, SpeakerAgent, "On it."))
	raw := mustMarshalV4(t, doc)
	got, errs := ParseV4(raw)
	if len(errs) != 0 {
		t.Fatalf("valid doc refused: %v", errs)
	}
	if len(got.Messages) != 2 || got.Messages[0].MessageID != v4idA || got.Messages[1].MessageID != v4idB {
		t.Fatalf("order/content changed: %+v", got.Messages)
	}
	if got.Messages[0].Content != "Build it.\nSecond line." {
		t.Errorf("multiline content changed: %q", got.Messages[0].Content)
	}
	again, err := MarshalV4(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(raw) {
		t.Error("marshal not stable across round-trip")
	}
}

func TestV4CanonicalShape(t *testing.T) {
	raw := mustMarshalV4(t, v4doc(v4msg(v4idA, SpeakerHuman, "hi")))
	want := `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA +
		`","conversationId":"` + v4conv + `","speaker":"human","actorId":"user_7",` +
		`"createdAt":"2026-12-01T09:00:00Z","content":"hi"}]}`
	if string(raw) != want {
		t.Errorf("canonical bytes differ:\n got: %s\nwant: %s", raw, want)
	}
}

func TestV4Refusals(t *testing.T) {
	cases := map[string]string{
		"wrong version":        `{"schemaVersion":"miniappspec/v1","messages":[]}`,
		"unknown top field":    `{"schemaVersion":"miniappspec/v4","messages":[],"zzz":1}`,
		"unknown msg field":    `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x","zzz":1}]}`,
		"empty messages":       `{"schemaVersion":"miniappspec/v4","messages":[]}`,
		"missing content":      `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z"}]}`,
		"bad speaker":          `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"system","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`,
		"bad timestamp":        `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"yesterday","content":"x"}]}`,
		"malformed":            `{"schemaVersion":`,
		"trailing value":       `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"}]} {}`,
		"dup key":              `{"schemaVersion":"miniappspec/v4","schemaVersion":"miniappspec/v4","messages":[]}`,
		"dup nested key":       `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","messageId":"` + v4idB + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`,
		"wrong type":           `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":5,"actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`,
		"short id":             `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"abc","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`,
		"nonhex id":            `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`,
		"control char":         `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"xy"}]}`,
		"bidi override":        `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x‮y"}]}`,
		"control char escaped": `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x` + string(rune(0x5c)) + `u0007y"}]}`,
		"empty content":        `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":""}]}`,
		"dup messageId":        `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"human","actorId":"u","createdAt":"2026-12-01T09:00:00Z","content":"x"},{"messageId":"` + v4idA + `","conversationId":"` + v4conv + `","speaker":"agent","actorId":"u","createdAt":"2026-12-01T09:00:01Z","content":"y"}]}`,
		"invalid utf8":         "{\"schemaVersion\":\"miniappspec/v4\",\"messages\":[{\xff}]}",
	}
	for name, body := range cases {
		if errs := parseErr(t, []byte(body)); len(errs) == 0 {
			t.Errorf("%s: accepted, want refusal", name)
		}
	}
}

func TestV4SpeakerAndMultiConversation(t *testing.T) {
	conv2 := "dddddddddddddddddddddddddddddddd"
	doc := v4doc(v4msg(v4idA, SpeakerHuman, "do X"))
	doc.Messages = append(doc.Messages, V4Message{
		MessageID: v4idB, ConversationID: conv2, Speaker: SpeakerAgent,
		ActorID: "agent_1", CreatedAt: "2026-12-01T09:01:00Z", Content: "doing X",
	})
	got, errs := ParseV4(mustMarshalV4(t, doc))
	if len(errs) != 0 {
		t.Fatalf("refused: %v", errs)
	}
	if got.Messages[0].Speaker != SpeakerHuman || got.Messages[1].Speaker != SpeakerAgent {
		t.Error("speakers not distinguishable")
	}
	if got.Messages[1].ConversationID != conv2 {
		t.Error("second conversation identity lost")
	}
}

func TestV1RejectsV4Shape(t *testing.T) {
	v4 := `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","conversationId":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","speaker":"human","actorId":"user_7","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`
	if _, errs := Validate([]byte(v4)); len(errs) == 0 {
		t.Fatal("v1 Validate accepted v4 bytes")
	}
}

func TestReadV4File(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	if err := os.WriteFile(good, mustMarshalV4(t, v4doc(v4msg(v4idA, SpeakerHuman, "x"))), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadV4File(good); err != nil {
		t.Errorf("valid 0600 refused: %v", err)
	}
	loose := filepath.Join(dir, "loose.json")
	if err := os.WriteFile(loose, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadV4File(loose); err == nil {
		t.Error("0644 accepted, want refusal")
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadV4File(link); err == nil {
		t.Error("symlink accepted, want refusal")
	}
	big := filepath.Join(dir, "big.json")
	pad := strings.Repeat("x", MaxSpecBytes)
	if err := os.WriteFile(big, []byte(`{"schemaVersion":"miniappspec/v4","messages":[],"pad":"`+pad+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ReadV4File(big)
	var tooLarge *TooLargeError
	if !errors.As(err, &tooLarge) {
		t.Errorf("oversize err = %v, want TooLargeError", err)
	}
}

func TestParseV4RefusesSecretSpans(t *testing.T) {
	// One shape per secretspan table family. Fixtures are structural
	// fakes (fixed affixes + repeated filler), never real credentials.
	shapes := map[string]string{
		"sk-live":    "sk-live-" + strings.Repeat("a", 20),
		"sk_":        "sk_test_" + strings.Repeat("a", 20),
		"sk-proj":    "sk-proj-" + strings.Repeat("a", 20),
		"akia":       "AKIA" + strings.Repeat("X", 16),
		"xox":        "xoxb-" + strings.Repeat("a", 12),
		"ghp":        "ghp_" + strings.Repeat("a", 24),
		"gho":        "gho_" + strings.Repeat("a", 24),
		"github_pat": "github_pat_" + strings.Repeat("a", 24),
		"gsk":        "gsk_" + strings.Repeat("a", 24),
		"bearer":     "Bearer " + strings.Repeat("a", 20),
		"jwt":        "eyJ" + strings.Repeat("a", 10) + "." + strings.Repeat("b", 10) + "." + strings.Repeat("c", 10),
		"urlpw":      "postgres://u:" + strings.Repeat("p", 8) + "@h/db",
		"pem":        "-----BEGIN RSA PRIVATE KEY-----\nX\n-----END RSA PRIVATE KEY-----",
	}
	for name, shape := range shapes {
		raw := mustMarshalV4(t, v4doc(v4msg(v4idA, SpeakerHuman, "note "+shape+" done")))
		errs := parseErr(t, raw)
		found := false
		for _, e := range errs {
			if e.Code == ESecret {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: refused without ESecret code: %v", name, errs)
		}
	}
}

func TestParseV4SecretControlsValidate(t *testing.T) {
	controls := []string{
		"sk-abc",
		"AKIA7",
		"-----BEGIN PUBLIC KEY-----\nX\n-----END PUBLIC KEY-----",
		"flask-session",
		"password=s3kret",
		"ordinary prose with no credentials",
	}
	for _, c := range controls {
		raw := mustMarshalV4(t, v4doc(v4msg(v4idA, SpeakerHuman, c)))
		if _, errs := ParseV4(raw); len(errs) != 0 {
			t.Errorf("control refused %q: %v", c, errs)
		}
	}
}
