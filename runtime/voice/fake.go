package voice

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// FakeTranscriber is a scripted Transcriber for hermetic tests: each
// Transcribe call consumes the next script entry (last repeats).
type FakeTranscriber struct {
	mu     sync.Mutex
	script [][]TranscriptSegment
	at     int
}

// NewFakeTranscriber builds a scripted transcriber. Each argument is one
// call's segments.
func NewFakeTranscriber(script ...[]TranscriptSegment) *FakeTranscriber {
	return &FakeTranscriber{script: script}
}

func (f *FakeTranscriber) next() []TranscriptSegment {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.script) == 0 {
		return []TranscriptSegment{{Text: "", Final: true}}
	}
	s := f.script[f.at]
	if f.at < len(f.script)-1 {
		f.at++
	}
	return s
}

// Transcribe implements Transcriber.
func (f *FakeTranscriber) Transcribe(ctx context.Context, pcm16 []byte, _ TranscribeOptions) ([]TranscriptSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(pcm16) == 0 {
		return nil, fmt.Errorf("voice: empty audio")
	}
	return f.next(), nil
}

// TranscribeStream implements Transcriber: segments emit on Close.
func (f *FakeTranscriber) TranscribeStream(ctx context.Context, _ TranscribeOptions) (TranscriptionStream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sctx, cancel := context.WithCancel(ctx)
	return &fakeTranscriptionStream{fake: f, ctx: sctx, cancel: cancel,
		segs: make(chan TranscriptSegment, 8)}, nil
}

type fakeTranscriptionStream struct {
	fake   *FakeTranscriber
	ctx    context.Context
	cancel context.CancelFunc
	segs   chan TranscriptSegment
	once   sync.Once
}

func (s *fakeTranscriptionStream) WritePCM16(pcm []byte) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	if len(pcm) == 0 {
		return fmt.Errorf("voice: empty audio chunk")
	}
	return nil
}

func (s *fakeTranscriptionStream) Segments() <-chan TranscriptSegment { return s.segs }

func (s *fakeTranscriptionStream) Close() error {
	completed := false
	s.once.Do(func() {
		defer close(s.segs)
		defer s.cancel()
		if s.ctx.Err() != nil {
			return
		}
		for _, seg := range s.fake.next() {
			select {
			case s.segs <- seg:
			case <-s.ctx.Done():
				return
			}
		}
		completed = true
	})
	if completed {
		return nil
	}
	return context.Canceled
}

// FakeSynthesizer renders deterministic bytes framing the input text.
type FakeSynthesizer struct{ Format string }

// Synthesize implements Synthesizer.
func (f *FakeSynthesizer) Synthesize(ctx context.Context, text string, _ SynthesizeOptions) ([]byte, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if text == "" {
		return nil, "", fmt.Errorf("voice: empty text")
	}
	format := f.Format
	if format == "" {
		format = "fake-pcm16"
	}
	return []byte("FAKEAUDIO:" + text), format, nil
}

// SynthesizeStream implements Synthesizer by splitting the rendering.
func (f *FakeSynthesizer) SynthesizeStream(ctx context.Context, text string, opts SynthesizeOptions) (AudioStream, error) {
	full, _, err := f.Synthesize(ctx, text, opts)
	if err != nil {
		return nil, err
	}
	mid := len(full) / 2
	ch := make(chan []byte, 2)
	ch <- full[:mid]
	ch <- full[mid:]
	close(ch)
	return &fakeAudioStream{chunks: ch}, nil
}

type fakeAudioStream struct {
	chunks chan []byte
	closed bool
	mu     sync.Mutex
}

func (s *fakeAudioStream) Chunks() <-chan []byte { return s.chunks }

func (s *fakeAudioStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

// FakeVoice bundles scripted slots under a provider name.
func FakeVoice(name string, stt *FakeTranscriber, tts *FakeSynthesizer) Voice {
	return Voice{Name: name, STT: stt, TTS: tts}
}

// JoinSegments concatenates final segment texts.
func JoinSegments(segs []TranscriptSegment) string {
	var b strings.Builder
	for _, s := range segs {
		if s.Final {
			b.WriteString(s.Text)
		}
	}
	return b.String()
}
