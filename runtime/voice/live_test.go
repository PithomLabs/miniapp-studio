//go:build live

package voice

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/runtime/agent"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/wireschema"
	"reflect"
)

// Live voice environment: VOICE_PROVIDER selects deepgram|elevenlabs;
// keys are memory-only (owner env or secure task prompt, never stored).
const (
	envVoiceProvider = "VOICE_PROVIDER"
	envDGKey         = "DEEPGRAM_API_KEY"
	envELKey         = "ELEVENLABS_API_KEY"
	envELVoice       = "ELEVENLABS_VOICE_ID"
	envSTTModel      = "VOICE_STT_MODEL"
	envTTSModel      = "VOICE_TTS_MODEL"
)

const livePhrase = "The quick brown fox jumps over the sleepy dog"

func liveProvider(t *testing.T) string {
	t.Helper()
	p := strings.ToLower(strings.TrimSpace(os.Getenv(envVoiceProvider)))
	if p == "" {
		p = "deepgram"
	}
	if p != "deepgram" && p != "elevenlabs" {
		t.Fatalf("unknown VOICE_PROVIDER %q", p)
	}
	return p
}

func liveVoice(t *testing.T, provider string) Voice {
	t.Helper()
	var v Voice
	var err error
	switch provider {
	case "deepgram":
		key := strings.TrimSpace(os.Getenv(envDGKey))
		if key == "" {
			t.Skipf("%s unset: deepgram leg NOT RUN (not a pass)", envDGKey)
		}
		v, err = DeepgramVoice(key, os.Getenv(envSTTModel), os.Getenv(envTTSModel))
	case "elevenlabs":
		key := strings.TrimSpace(os.Getenv(envELKey))
		if key == "" {
			t.Skipf("%s unset: elevenlabs leg NOT RUN (not a pass)", envELKey)
		}
		v, err = ElevenLabsVoice(key, os.Getenv(envSTTModel), os.Getenv(envTTSModel))
	}
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// liveVoiceID returns the ElevenLabs voice: explicit env wins, else the
// premade default (free-tier usable). Deepgram legs ignore it. The
// t param is kept for call-site symmetry with liveVoice.
func liveVoiceID(t *testing.T, provider string) string {
	t.Helper()
	if provider != "elevenlabs" {
		return ""
	}
	if v := strings.TrimSpace(os.Getenv(envELVoice)); v != "" {
		return v
	}
	return ElevenLabsDefaultVoiceID
}

func liveCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 180*time.Second)
}

func requireFox(t *testing.T, what, text string) {
	t.Helper()
	if !strings.Contains(strings.ToLower(text), "fox") {
		t.Fatalf("%s transcript %q lacks 'fox'", what, text)
	}
}

func TestLiveVoiceRoundTrip(t *testing.T) {
	p := liveProvider(t)
	v := liveVoice(t, p)
	ctx, cancel := liveCtx()
	defer cancel()
	audio, format, err := v.TTS.Synthesize(ctx, livePhrase,
		SynthesizeOptions{Voice: liveVoiceID(t, p), Format: FormatPCM16})
	if err != nil {
		t.Fatal(err)
	}
	if len(audio) == 0 || format != FormatPCM16 {
		t.Fatalf("synthesis: %d bytes %s", len(audio), format)
	}
	segs, err := v.STT.Transcribe(ctx, audio, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	text := JoinSegments(segs)
	requireFox(t, p, text)
	t.Logf("%s round trip ok: %d bytes -> %q", p, len(audio), text)
}

func TestLiveVoiceStreaming(t *testing.T) {
	p := liveProvider(t)
	v := liveVoice(t, p)
	ctx, cancel := liveCtx()
	defer cancel()
	// TTS stream collects the full rendering in chunks.
	ts, err := v.TTS.SynthesizeStream(ctx, livePhrase,
		SynthesizeOptions{Voice: liveVoiceID(t, p), Format: FormatPCM16})
	if err != nil {
		t.Fatal(err)
	}
	var audio []byte
	chunks := 0
	for c := range ts.Chunks() {
		audio = append(audio, c...)
		chunks++
	}
	_ = ts.Close()
	if len(audio) == 0 || chunks == 0 {
		t.Fatal("empty tts stream")
	}
	// STT stream consumes halves and yields finals.
	ss, err := v.STT.TranscribeStream(ctx, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	mid := len(audio) / 2
	if err := ss.WritePCM16(audio[:mid]); err != nil {
		t.Fatal(err)
	}
	if err := ss.WritePCM16(audio[mid:]); err != nil {
		t.Fatal(err)
	}
	if err := ss.Close(); err != nil {
		t.Fatal(err)
	}
	var segs []TranscriptSegment
	for s := range ss.Segments() {
		segs = append(segs, s)
	}
	text := JoinSegments(segs)
	requireFox(t, p+" stream", text)
	t.Logf("%s streaming ok: %d tts chunks, %d stt segments -> %q", p, chunks, len(segs), text)
}

func TestLiveVoiceCancel(t *testing.T) {
	p := liveProvider(t)
	v := liveVoice(t, p)
	ctx, cancel := liveCtx()
	defer cancel()
	// Cancelled STT session refuses writes and closes without hanging.
	ss, err := v.STT.TranscribeStream(ctx, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := ss.WritePCM16([]byte{1, 2}); err == nil {
		t.Fatal("write after cancel accepted")
	}
	_ = ss.Close()
	// Cancelled synthesis refuses to start.
	if _, _, err := v.TTS.Synthesize(ctx, "hi",
		SynthesizeOptions{Voice: liveVoiceID(t, p)}); err == nil {
		t.Fatal("synthesis after cancel accepted")
	}
}

func TestLiveVoiceCrossProvider(t *testing.T) {
	if strings.TrimSpace(os.Getenv(envDGKey)) == "" {
		t.Skipf("%s unset: cross-provider leg NOT RUN (not a pass)", envDGKey)
	}
	if strings.TrimSpace(os.Getenv(envELKey)) == "" {
		t.Skipf("%s unset: cross-provider leg NOT RUN (not a pass)", envELKey)
	}
	dg := liveVoice(t, "deepgram")
	el := liveVoice(t, "elevenlabs")
	elID := liveVoiceID(t, "elevenlabs")
	ctx, cancel := liveCtx()
	defer cancel()
	// Deepgram audio -> ElevenLabs ears.
	dgAudio, _, err := dg.TTS.Synthesize(ctx, livePhrase, SynthesizeOptions{Format: FormatPCM16})
	if err != nil {
		t.Fatal(err)
	}
	segs, err := el.STT.Transcribe(ctx, dgAudio, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	requireFox(t, "dg->el", JoinSegments(segs))
	// ElevenLabs audio -> Deepgram ears.
	elAudio, _, err := el.TTS.Synthesize(ctx, livePhrase,
		SynthesizeOptions{Voice: elID, Format: FormatPCM16})
	if err != nil {
		t.Fatal(err)
	}
	segs, err = dg.STT.Transcribe(ctx, elAudio, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	requireFox(t, "el->dg", JoinSegments(segs))
	t.Log("cross-provider interchange ok in both directions")
}

type liveStubExecutor struct {
	runs int
}

func (s *liveStubExecutor) Execute(_ context.Context, _ agent.ExecContext, tool string, args string) (string, string, error) {
	s.runs++
	return `{"ok":true}`, "inline", nil
}

// TestLiveVoiceAgentScenario runs the acceptance scenario end to end:
// live voice in, deterministic agent brain, Studio-shaped tool call,
// live voice out. The brain is scripted so the leg proves voice
// integration (not model behavior) with voice-only spend.
func TestLiveVoiceAgentScenario(t *testing.T) {
	p := liveProvider(t)
	v := liveVoice(t, p)
	ctx, cancel := liveCtx()
	defer cancel()
	// Voice in: live-synthesized request, live-transcribed.
	audio, _, err := v.TTS.Synthesize(ctx, "look up acme corporation",
		SynthesizeOptions{Voice: liveVoiceID(t, p), Format: FormatPCM16})
	if err != nil {
		t.Fatal(err)
	}
	segs, err := v.STT.Transcribe(ctx, audio, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	heard := JoinSegments(segs)
	// Assert the resilient anchor noun, not the proper noun: TTS->STT is
	// lossy ("acme" once came back "back me") and this leg proves voice
	// integration, not transcription fidelity.
	if !strings.Contains(strings.ToLower(heard), "corporation") {
		t.Fatalf("scenario transcript %q lacks 'corporation'", heard)
	}
	// Deterministic brain + tool call through the Studio engine.
	ex := &liveStubExecutor{}
	shape, err := wireschema.OfV2(reflect.TypeOf(struct {
		Q string `json:"q"`
	}{}))
	if err != nil {
		t.Fatal(err)
	}
	eng, err := agent.NewEngineWithToolSchemas(agent.Config{
		Model: agent.NewFakeModel(
			agent.FakeStep{Calls: []agent.FakeCall{{ID: "c1", Name: "demo.lookup", Args: `{"q":"acme"}`}}},
			agent.FakeStep{Text: "Acme Corporation: active account, tier two."},
		),
		Tools: ex,
		Descriptors: map[string]connector.Descriptor{
			"demo.lookup": {
				ID: "demo.lookup", APIVersion: 1, Purpose: "scenario lookup",
				Roles: []connector.CapRole{connector.CapRole2a}, Grants: "demo:read",
				Effect: connector.EffectBoundedSync, Outcomes: "result or denial",
				Policy: []string{"EX-13"}, Verification: "live voice scenario",
				Owner: "agent-runtime",
			},
		},
		Agent: sdk.AgentDefinition{
			Name: "voice-agent", SystemPrompt: "Use only the declared lookup tool.",
			Tools: []string{"demo.lookup"},
		},
		TurnPrefix: "voice-turn",
		Role:       connector.CapRole2a, Tenant: "voice-ten", Principal: "voice-user",
	}, map[string]wireschema.SchemaV2{"demo.lookup": shape})
	if err != nil {
		t.Fatal(err)
	}
	res, err := eng.Turn(ctx, "voice-site", sdk.AgentRequest{
		Agent: "voice-agent", Input: heard, Tools: []string{"demo.lookup"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ex.runs != 1 || len(res.ToolCalls) != 1 {
		t.Fatalf("tool ran %d times: %+v", ex.runs, res)
	}
	// Voice out: live synthesis of the agent answer.
	out, format, err := v.TTS.Synthesize(ctx, res.Text,
		SynthesizeOptions{Voice: liveVoiceID(t, p), Format: FormatPCM16})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 || format != FormatPCM16 {
		t.Fatal("empty scenario audio")
	}
	t.Logf("%s scenario ok: heard %q, tool %s, answered %d bytes",
		p, heard, res.ToolCalls[0].Name, len(out))
}
