package execb

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/voice"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// Hermetic: Host with fake voice providers, no DB, no network.
func voiceTestHost() *Host {
	h := &Host{}
	h.SetVoiceFactory(func(provider string) (voice.Voice, error) {
		return voice.FakeVoice(provider,
			voice.NewFakeTranscriber([]voice.TranscriptSegment{{Text: "hello " + provider, Final: true}}),
			&voice.FakeSynthesizer{}), nil
	})
	return h
}

func TestVoiceHooksTranscribe(t *testing.T) {
	h := voiceTestHost()
	tr, _, _, _ := h.voiceHookFuncs(context.Background())
	segs, err := tr("s", sdk.VoiceTranscribeRequest{Provider: sdk.VoiceDeepgram, Audio: []byte{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if len(segs) != 1 || segs[0].Text != "hello deepgram" || !segs[0].Final {
		t.Fatalf("segments: %+v", segs)
	}
	big := make([]byte, voice.MaxAudioBytes+1)
	if _, err := tr("s", sdk.VoiceTranscribeRequest{Provider: sdk.VoiceDeepgram, Audio: big}); err == nil {
		t.Fatal("oversized audio accepted")
	}
}

func TestVoiceHooksSynthesize(t *testing.T) {
	h := voiceTestHost()
	_, _, sy, sys := h.voiceHookFuncs(context.Background())
	out, err := sy("s", sdk.VoiceSynthesizeRequest{Provider: sdk.VoiceElevenLabs, Text: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out.Audio), "hi") || out.Format == "" {
		t.Fatalf("audio: %+v", out)
	}
	var chunks [][]byte
	if err := sys("s", sdk.VoiceSynthesizeRequest{Provider: sdk.VoiceDeepgram, Text: "ab"},
		func(c []byte) error {
			chunks = append(chunks, c)
			return nil
		}); err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunks: %d", len(chunks))
	}
}

func TestVoiceHooksRefusedInFlow(t *testing.T) {
	h := &Host{}
	hooks := h.flowHooks(&flowStepCtx{
		ctx: context.Background(), op: "t.flow", tenant: "ten1",
		perm: authz.Permission{Subject: "u1"},
	})
	if _, err := hooks.VoiceTranscribe("s", sdk.VoiceTranscribeRequest{
		Provider: sdk.VoiceDeepgram, Audio: []byte{1},
	}); err == nil || !strings.Contains(err.Error(), "unsupported in Flow") {
		t.Fatalf("flow transcribe = %v, want refusal", err)
	}
	if _, err := hooks.VoiceSynthesize("s", sdk.VoiceSynthesizeRequest{
		Provider: sdk.VoiceDeepgram, Text: "x",
	}); err == nil || !strings.Contains(err.Error(), "unsupported in Flow") {
		t.Fatalf("flow synthesize = %v, want refusal", err)
	}
}

func TestVoiceHooksStreamAndRefusals(t *testing.T) {
	h := voiceTestHost()
	_, trs, _, _ := h.voiceHookFuncs(context.Background())
	var segs []sdk.VoiceSegment
	if err := trs("s", sdk.VoiceTranscribeRequest{Provider: sdk.VoiceElevenLabs, Audio: []byte{5}},
		func(s sdk.VoiceSegment) error {
			segs = append(segs, s)
			return nil
		}); err != nil {
		t.Fatal(err)
	}
	if len(segs) != 1 || segs[0].Text != "hello elevenlabs" {
		t.Fatalf("segments: %+v", segs)
	}
	plain := &Host{}
	_, trs2, _, _ := plain.voiceHookFuncs(context.Background())
	if err := trs2("s", sdk.VoiceTranscribeRequest{Provider: "nope", Audio: []byte{1}},
		func(sdk.VoiceSegment) error { return nil }); err == nil {
		t.Fatal("unknown provider accepted")
	}
}
