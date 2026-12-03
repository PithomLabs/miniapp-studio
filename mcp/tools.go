package mcp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/tools"
)

// readTools maps MCP tool names to canonical Studio read tools. MCP
// names use underscores (the protocol name charset excludes dots).
// This table is the complete WU-MCP1 mutation-free surface: every
// entry delegates to a canonical read; nothing here writes.
var readTools = []struct {
	mcpName     string
	canonical   string
	description string
}{
	{"build_packet", tools.ToolBuildPacket, "Assemble the versioned read-only execution packet for one build."},
	{"build_status", tools.ToolBuildStatus, "Read one build with its current turn and open questions."},
	{"conversation_get", tools.ToolConversationGet, "Read one conversation with its builds and open questions."},
	{"conversation_list", tools.ToolConversationList, "List tenant conversations, newest first."},
	{"conversation_stream", tools.ToolConversationStream, "Page the unified conversation stream after a cursor (bounded polling, not push)."},
	{"spec_get", tools.ToolSpecGet, "Read one spec version (latest by default)."},
	{"artifact_status", tools.ToolArtifactStatus, "Read artifact review state for one conversation (metadata only)."},
	{"activity_list", tools.ToolActivityList, "List tenant audit events with redaction."},
}

// strictDecode parses MCP arguments the way canonical tools parse
// theirs: the value must be a JSON object, unknown fields and trailing
// data are rejected, and failures carry no input excerpts.
func strictDecode(raw json.RawMessage, out any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = json.RawMessage("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("mcp: invalid arguments")
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return fmt.Errorf("mcp: invalid arguments")
	}
	return nil
}

// newOpKey mints one fresh idempotency key per call. Reads are
// naturally idempotent; the key satisfies the invoke contract.
func newOpKey() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("mcp: random: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}

// canonicalSchema returns the shared input schema for a canonical
// tool, so MCP registration can never drift from the contract.
func canonicalSchema(canonical string) (json.RawMessage, error) {
	raw, ok := tools.InputSchema(canonical)
	if !ok {
		return nil, fmt.Errorf("mcp: no canonical schema for %s", canonical)
	}
	return raw, nil
}

// invokeRead strict-decodes MCP arguments, then delegates to the
// canonical tool with the server-derived tenant. Arguments must be a
// JSON object whose keys are a subset of the canonical schema's
// properties with all required keys present (unknown fields rejected
// here, not just downstream); the canonical handler re-validates
// everything, including value types and bounds.
func invokeRead(ctx context.Context, inv Invoker, princ Principal, canonical string, args json.RawMessage) (map[string]any, error) {
	schema, err := canonicalSchema(canonical)
	if err != nil {
		return nil, err
	}
	var shaped map[string]any
	if err := strictDecode(args, &shaped); err != nil {
		return nil, err
	}
	if err := checkKeys(shaped, schema); err != nil {
		return nil, err
	}
	key, err := newOpKey()
	if err != nil {
		return nil, err
	}
	out, err := inv.Invoke(ctx, princ.Tenant, canonical, shaped, key)
	if err != nil {
		// Canonical errors are already safe-shaped ("studio: ...");
		// attach the tool name, never input excerpts.
		return nil, fmt.Errorf("mcp: %s: %v", canonical, err)
	}
	return out, nil
}

// inputShape is the key subset of a canonical input schema the MCP
// layer enforces: top-level property names and required names. All
// canonical read schemas are flat objects; value validation stays
// canonical-side.
type inputShape struct {
	props    map[string]bool
	required []string
}

// parseInputShape reads properties/required from a canonical schema.
func parseInputShape(schema json.RawMessage) (inputShape, error) {
	var doc struct {
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
	}
	if err := json.Unmarshal(schema, &doc); err != nil {
		return inputShape{}, fmt.Errorf("mcp: bad canonical schema")
	}
	shape := inputShape{props: map[string]bool{}, required: doc.Required}
	for k := range doc.Properties {
		shape.props[k] = true
	}
	return shape, nil
}

// checkKeys rejects unknown or missing top-level argument keys.
func checkKeys(args map[string]any, schema json.RawMessage) error {
	shape, err := parseInputShape(schema)
	if err != nil {
		return err
	}
	for k := range args {
		if !shape.props[k] {
			return fmt.Errorf("mcp: invalid arguments")
		}
	}
	for _, k := range shape.required {
		if _, ok := args[k]; !ok {
			return fmt.Errorf("mcp: invalid arguments")
		}
	}
	return nil
}
