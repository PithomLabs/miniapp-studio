package sdk

import (
	"fmt"
)

// Voice turn verbs (ADR-0024 voice layer): the Miniapp-facing audio
// in/out surface. Providers adapt media transport only; reasoning and
// tools stay in the agent engine. Shapes only — execution panics
// without the runtime, exactly like Load/Tx/Effect.

// Voice providers.
const (
	VoiceDeepgram   = "deepgram"
	VoiceElevenLabs = "elevenlabs"
)

// Voice audio formats.
const (
	VoiceFormatMP3   = "mp3"
	VoiceFormatPCM16 = "pcm16"
)

// VoiceTranscribeRequest is one STT call over complete PCM16 mono 16kHz
// audio. Empty Model/Language select provider defaults.
type VoiceTranscribeRequest struct {
	Provider string `json:"provider"`
	Audio    []byte `json:"audio"`
	Language string `json:"language,omitempty"`
	Model    string `json:"model,omitempty"`
}

// VoiceSegment is one transcript unit. Streaming yields partials
// (Final=false) then finals.
type VoiceSegment struct {
	Text    string `json:"text"`
	Final   bool   `json:"final"`
	StartMs int64  `json:"start_ms,omitempty"`
	EndMs   int64  `json:"end_ms,omitempty"`
}

// VoiceSynthesizeRequest is one TTS call. Empty Model/Format select
// provider defaults ("mp3"); Voice is required by providers without a
// default voice.
type VoiceSynthesizeRequest struct {
	Provider string `json:"provider"`
	Text     string `json:"text"`
	Voice    string `json:"voice,omitempty"`
	Model    string `json:"model,omitempty"`
	Format   string `json:"format,omitempty"`
}

// VoiceAudio is rendered speech with its format label.
type VoiceAudio struct {
	Audio  []byte `json:"audio"`
	Format string `json:"format"`
}

func validateVoiceProvider(provider, verb string) {
	switch provider {
	case VoiceDeepgram, VoiceElevenLabs:
	default:
		panic(fmt.Sprintf("sdk: %s requires provider deepgram|elevenlabs, got %q", verb, provider))
	}
}

// VoiceTranscribe converts one complete utterance to segments.
func VoiceTranscribe(ctx any, site string, req VoiceTranscribeRequest) ([]VoiceSegment, error) {
	h := hooksOf(ctx, "VoiceTranscribe")
	if h.VoiceTranscribe == nil {
		panic("sdk: VoiceTranscribe requires an executor-bound Task, Item, or Run (unhosted voice turn refused)")
	}
	if site == "" {
		panic("sdk: voice transcribe requires a site")
	}
	validateVoiceProvider(req.Provider, "VoiceTranscribe")
	if len(req.Audio) == 0 {
		panic("sdk: voice transcribe requires audio")
	}
	return h.VoiceTranscribe(site, req)
}

// VoiceTranscribeStream converts one utterance, emitting partials then
// finals through provider streaming underneath.
func VoiceTranscribeStream(ctx any, site string, req VoiceTranscribeRequest, emit func(VoiceSegment) error) error {
	h := hooksOf(ctx, "VoiceTranscribeStream")
	if h.VoiceTranscribeStream == nil {
		panic("sdk: VoiceTranscribeStream requires an executor-bound Task, Item, or Run (unhosted voice turn refused)")
	}
	if emit == nil {
		panic("sdk: VoiceTranscribeStream requires an emit function")
	}
	if site == "" {
		panic("sdk: voice transcribe requires a site")
	}
	validateVoiceProvider(req.Provider, "VoiceTranscribeStream")
	if len(req.Audio) == 0 {
		panic("sdk: voice transcribe requires audio")
	}
	return h.VoiceTranscribeStream(site, req, emit)
}

// VoiceSynthesize renders complete audio for text.
func VoiceSynthesize(ctx any, site string, req VoiceSynthesizeRequest) (VoiceAudio, error) {
	h := hooksOf(ctx, "VoiceSynthesize")
	if h.VoiceSynthesize == nil {
		panic("sdk: VoiceSynthesize requires an executor-bound Task, Item, or Run (unhosted voice turn refused)")
	}
	if site == "" {
		panic("sdk: voice synthesize requires a site")
	}
	validateVoiceProvider(req.Provider, "VoiceSynthesize")
	if req.Text == "" {
		panic("sdk: voice synthesize requires text")
	}
	return h.VoiceSynthesize(site, req)
}

// VoiceSynthesizeStream renders incrementally, emitting audio chunks.
func VoiceSynthesizeStream(ctx any, site string, req VoiceSynthesizeRequest, emit func(chunk []byte) error) error {
	h := hooksOf(ctx, "VoiceSynthesizeStream")
	if h.VoiceSynthesizeStream == nil {
		panic("sdk: VoiceSynthesizeStream requires an executor-bound Task, Item, or Run (unhosted voice turn refused)")
	}
	if emit == nil {
		panic("sdk: VoiceSynthesizeStream requires an emit function")
	}
	if site == "" {
		panic("sdk: voice synthesize requires a site")
	}
	validateVoiceProvider(req.Provider, "VoiceSynthesizeStream")
	if req.Text == "" {
		panic("sdk: voice synthesize requires text")
	}
	return h.VoiceSynthesizeStream(site, req, emit)
}
