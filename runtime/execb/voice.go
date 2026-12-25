package execb

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/PithomLabs/miniapp-studio/runtime/voice"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// Voice hook wiring (ADR-0024 voice layer): binds the sdk voice verbs to
// provider bundles. Providers adapt media transport only; keys are
// deployment env, memory-only, never logged.

// VoiceFactory builds a provider bundle. Tests override it with fakes.
type VoiceFactory func(provider string) (voice.Voice, error)

// SetVoiceFactory overrides provider construction (tests inject fakes;
// production defaults to env-keyed live providers).
func (h *Host) SetVoiceFactory(f VoiceFactory) {
	h.bindMu.Lock()
	defer h.bindMu.Unlock()
	h.voiceFactory = f
}

func (h *Host) voiceBundle(provider string) (voice.Voice, error) {
	if h.voiceFactory != nil {
		return h.voiceFactory(provider)
	}
	switch provider {
	case sdk.VoiceDeepgram:
		key := strings.TrimSpace(os.Getenv(voice.EnvDeepgramAPIKey))
		if key == "" {
			return voice.Voice{}, fmt.Errorf("execb: %s not set (voice refused)", voice.EnvDeepgramAPIKey)
		}
		return voice.DeepgramVoice(key, os.Getenv("VOICE_STT_MODEL"), os.Getenv("VOICE_TTS_MODEL"))
	case sdk.VoiceElevenLabs:
		key := strings.TrimSpace(os.Getenv(voice.EnvElevenLabsAPIKey))
		if key == "" {
			return voice.Voice{}, fmt.Errorf("execb: %s not set (voice refused)", voice.EnvElevenLabsAPIKey)
		}
		return voice.ElevenLabsVoice(key, os.Getenv("VOICE_STT_MODEL"), os.Getenv("VOICE_TTS_MODEL"))
	default:
		return voice.Voice{}, fmt.Errorf("execb: unknown voice provider %q", provider)
	}
}

// voiceHookFuncs returns the four sdk voice hooks. Audio payloads are
// bounded in both directions; provider errors propagate verbatim.
func (h *Host) voiceHookFuncs(ctx context.Context) (
	func(string, sdk.VoiceTranscribeRequest) ([]sdk.VoiceSegment, error),
	func(string, sdk.VoiceTranscribeRequest, func(sdk.VoiceSegment) error) error,
	func(string, sdk.VoiceSynthesizeRequest) (sdk.VoiceAudio, error),
	func(string, sdk.VoiceSynthesizeRequest, func([]byte) error) error,
) {
	transcribe := func(_ string, req sdk.VoiceTranscribeRequest) ([]sdk.VoiceSegment, error) {
		if len(req.Audio) > voice.MaxAudioBytes {
			return nil, fmt.Errorf("execb: voice audio %d bytes exceeds bound %d", len(req.Audio), voice.MaxAudioBytes)
		}
		v, err := h.voiceBundle(req.Provider)
		if err != nil {
			return nil, err
		}
		segs, err := v.STT.Transcribe(ctx, req.Audio, voice.TranscribeOptions{
			Model: req.Model, Language: req.Language,
		})
		if err != nil {
			return nil, err
		}
		out := make([]sdk.VoiceSegment, 0, len(segs))
		for _, s := range segs {
			out = append(out, sdk.VoiceSegment{Text: s.Text, Final: s.Final, StartMs: s.StartMs, EndMs: s.EndMs})
		}
		return out, nil
	}
	transcribeStream := func(_ string, req sdk.VoiceTranscribeRequest, emit func(sdk.VoiceSegment) error) error {
		if len(req.Audio) > voice.MaxAudioBytes {
			return fmt.Errorf("execb: voice audio %d bytes exceeds bound %d", len(req.Audio), voice.MaxAudioBytes)
		}
		v, err := h.voiceBundle(req.Provider)
		if err != nil {
			return err
		}
		st, err := v.STT.TranscribeStream(ctx, voice.TranscribeOptions{
			Model: req.Model, Language: req.Language,
		})
		if err != nil {
			return err
		}
		if err := st.WritePCM16(req.Audio); err != nil {
			_ = st.Close()
			return err
		}
		if err := st.Close(); err != nil {
			return err
		}
		for s := range st.Segments() {
			if err := emit(sdk.VoiceSegment{Text: s.Text, Final: s.Final, StartMs: s.StartMs, EndMs: s.EndMs}); err != nil {
				return err
			}
		}
		return nil
	}
	synthesize := func(_ string, req sdk.VoiceSynthesizeRequest) (sdk.VoiceAudio, error) {
		v, err := h.voiceBundle(req.Provider)
		if err != nil {
			return sdk.VoiceAudio{}, err
		}
		audio, format, err := v.TTS.Synthesize(ctx, req.Text, voice.SynthesizeOptions{
			Voice: req.Voice, Model: req.Model, Format: req.Format,
		})
		if err != nil {
			return sdk.VoiceAudio{}, err
		}
		if len(audio) > voice.MaxAudioBytes {
			return sdk.VoiceAudio{}, fmt.Errorf("execb: voice audio %d bytes exceeds bound %d", len(audio), voice.MaxAudioBytes)
		}
		return sdk.VoiceAudio{Audio: audio, Format: format}, nil
	}
	synthesizeStream := func(_ string, req sdk.VoiceSynthesizeRequest, emit func([]byte) error) error {
		v, err := h.voiceBundle(req.Provider)
		if err != nil {
			return err
		}
		st, err := v.TTS.SynthesizeStream(ctx, req.Text, voice.SynthesizeOptions{
			Voice: req.Voice, Model: req.Model, Format: req.Format,
		})
		if err != nil {
			return err
		}
		// Safety net for early returns; the explicit Close below is
		// the reporting path (all AudioStream Closes are idempotent).
		defer func() { _ = st.Close() }()
		total := 0
		for c := range st.Chunks() {
			total += len(c)
			if total > voice.MaxAudioBytes {
				return fmt.Errorf("execb: voice audio exceeds bound %d", voice.MaxAudioBytes)
			}
			if err := emit(c); err != nil {
				return err
			}
		}
		// Failed delivery must not report successful synthesis.
		if err := st.Close(); err != nil {
			return err
		}
		return nil
	}
	return transcribe, transcribeStream, synthesize, synthesizeStream
}
