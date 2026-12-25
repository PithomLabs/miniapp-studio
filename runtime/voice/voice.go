// Package voice is the provider-agnostic voice layer (ADR-0024): audio
// in/out around the runtime-owned agent loop. Providers adapt media
// transport only; reasoning and tool execution stay in runtime/agent.
// Deepgram and ElevenLabs each implement both slots, so either provider
// proves a swappable option for the same voice slot.
//
// Audio interchange: STT input is linear PCM16 mono 16kHz bytes; TTS
// output is provider-encoded bytes with a format label (e.g. "mp3").
package voice

import (
	"context"
	"fmt"
)

// TranscriptSegment is one STT result unit. Partial segments (Final=false)
// stream during transcription; the terminal segment has Final=true.
type TranscriptSegment struct {
	Text    string `json:"text"`
	Final   bool   `json:"final"`
	StartMs int64  `json:"start_ms,omitempty"`
	EndMs   int64  `json:"end_ms,omitempty"`
}

// TranscribeOptions tunes one transcription. Empty Model/Language select
// provider defaults.
type TranscribeOptions struct {
	Model    string `json:"model,omitempty"`
	Language string `json:"language,omitempty"`
}

// TranscriptionStream is an interruption-aware STT session: writes carry
// audio, Segments yields partials then finals, Close flushes. Context
// cancellation aborts the session; Close after cancel is a no-op success.
type TranscriptionStream interface {
	WritePCM16(pcm []byte) error
	Segments() <-chan TranscriptSegment
	Close() error
}

// Transcriber turns speech into text.
type Transcriber interface {
	// Transcribe converts one complete utterance.
	Transcribe(ctx context.Context, pcm16 []byte, opts TranscribeOptions) ([]TranscriptSegment, error)
	// TranscribeStream opens a streaming session.
	TranscribeStream(ctx context.Context, opts TranscribeOptions) (TranscriptionStream, error)
}

// SynthesizeOptions tunes one synthesis. Empty fields select provider
// defaults, except Voice, which providers requiring explicit voices
// reject when empty. Format is "mp3" (default) or "pcm16" for raw
// PCM16 mono 16kHz bytes that feed Transcribe directly.
type SynthesizeOptions struct {
	Voice  string `json:"voice,omitempty"`
	Model  string `json:"model,omitempty"`
	Format string `json:"format,omitempty"`
}

// TTS output formats.
const (
	FormatMP3   = "mp3"
	FormatPCM16 = "pcm16"
)

// AudioStream is an interruptible TTS session: Chunks yields audio bytes
// until the channel closes; Close stops synthesis early.
type AudioStream interface {
	Chunks() <-chan []byte
	Close() error
}

// Synthesizer turns text into speech.
type Synthesizer interface {
	// Synthesize renders complete audio for text.
	Synthesize(ctx context.Context, text string, opts SynthesizeOptions) (audio []byte, format string, err error)
	// SynthesizeStream renders incrementally.
	SynthesizeStream(ctx context.Context, text string, opts SynthesizeOptions) (AudioStream, error)
}

// Voice bundles one provider's slots: the interchangeable unit the live
// proof runs end to end.
type Voice struct {
	Name string
	STT  Transcriber
	TTS  Synthesizer
}

func (v Voice) validate() error {
	if v.Name == "" || v.STT == nil || v.TTS == nil {
		return fmt.Errorf("voice: incomplete provider bundle")
	}
	return nil
}
