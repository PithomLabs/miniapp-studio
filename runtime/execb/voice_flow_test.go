package execb

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/agent"
	"github.com/PithomLabs/miniapp-studio/runtime/voice"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// TestVoiceAgentFlowDB drives the Miniapp-shaped voice loop end to end:
// transcribe -> agent turn (real dispatch into a bound read capability)
// -> synthesize. Voice and model are fakes; wiring, bounds, and the tool
// path are real.
func TestVoiceAgentFlowDB(t *testing.T) {
	w := agentCapWorld(t)
	w.host.SetAgentModelFactory(func(context.Context) (agent.Model, error) {
		return agent.NewFakeModel(
			agent.FakeStep{Calls: []agent.FakeCall{{ID: "c1", Name: "test.reader", Args: `{"q":"acme"}`}}},
			agent.FakeStep{Text: "Acme is active."},
		), nil
	})
	w.host.SetVoiceFactory(func(provider string) (voice.Voice, error) {
		return voice.FakeVoice(provider,
			voice.NewFakeTranscriber([]voice.TranscriptSegment{{Text: "look up acme", Final: true}}),
			&voice.FakeSynthesizer{}), nil
	})
	var heard, spoken string
	var toolCalls int
	app := sdk.New("voiceflow")
	spec := sdk.Spec[verbIn]{Permission: "t.verb",
		LogicalKey: func(in verbIn) string { return "vf:" + in.ID }, Version: 1,
		Uses: []sdk.CapabilityRef{{ID: "test.reader"}}}
	ref := sdk.Job[verbIn](app, "t.voiceflow", spec, func(ctx sdk.Task, in verbIn) error { return nil })
	if err := BindJob(w.host, app, JobBinding[verbIn]{Ref: ref, Spec: spec,
		Handler: func(ctx sdk.Task, in verbIn) error {
			segs, err := sdk.VoiceTranscribe(ctx, "listen", sdk.VoiceTranscribeRequest{
				Provider: sdk.VoiceDeepgram, Audio: []byte{1, 2, 3},
			})
			if err != nil {
				return err
			}
			for _, s := range segs {
				if s.Final {
					heard += s.Text
				}
			}
			res, err := sdk.AgentTurn(ctx, "think", sdk.AgentRequest{
				Agent: "job-agent", Input: heard, Tools: []string{"test.reader"},
			})
			if err != nil {
				return err
			}
			toolCalls = len(res.ToolCalls)
			out, err := sdk.VoiceSynthesize(ctx, "speak", sdk.VoiceSynthesizeRequest{
				Provider: sdk.VoiceElevenLabs, Text: res.Text,
			})
			if err != nil {
				return err
			}
			spoken = string(out.Audio)
			return nil
		}}); err != nil {
		t.Fatal(err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:t.voiceflow", Operation: "t.verb"}
	if err := w.host.Invoke(context.Background(), "t.voiceflow", "ten1", "u1", perm, verbIn{ID: "v1"}); err != nil {
		t.Fatal(err)
	}
	if heard != "look up acme" {
		t.Fatalf("heard %q", heard)
	}
	if toolCalls != 1 {
		t.Fatalf("tool calls %d", toolCalls)
	}
	if !strings.Contains(spoken, "Acme is active.") {
		t.Fatalf("spoken %q", spoken)
	}
}
