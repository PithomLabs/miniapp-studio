// MiniappSpec v4: conversation-intent snapshot (miniappspec_v4.md).
//
// A v4 document is a flat, ordered record of visible human–agent
// conversation messages. It carries no identity, authority, task,
// or execution semantics: those live in Studio's authoritative
// records, never in this file.
package spec

// SchemaV4 is the only accepted schemaVersion value.
const SchemaV4 = "miniappspec/v4"

// Speaker values. Exactly these two; anything else refuses.
const (
	SpeakerHuman = "human"
	SpeakerAgent = "agent"
)

// V4Message is one flat conversation message. All six fields are
// required. IDs are opaque platform identifiers (32 lowercase hex,
// the randomID shape); actor IDs are opaque Studio identities with
// no fixed format; timestamps are RFC 3339 (generators emit UTC).
type V4Message struct {
	MessageID      string `json:"messageId"`
	ConversationID string `json:"conversationId"`
	Speaker        string `json:"speaker"`
	ActorID        string `json:"actorId"`
	CreatedAt      string `json:"createdAt"`
	Content        string `json:"content"`
}

// V4Doc is a v4 snapshot: a version plus an ordered message list.
// Order is significant and must never be rewritten by readers.
type V4Doc struct {
	SchemaVersion string      `json:"schemaVersion"`
	Messages      []V4Message `json:"messages"`
}
