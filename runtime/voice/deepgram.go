package voice

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	dglistenrest "github.com/deepgram/deepgram-go-sdk/pkg/api/listen/v1/rest"
	dglivemsg "github.com/deepgram/deepgram-go-sdk/pkg/api/listen/v1/websocket/interfaces"
	dgspeakrest "github.com/deepgram/deepgram-go-sdk/pkg/api/speak/v1/rest"
	dgspeakmsg "github.com/deepgram/deepgram-go-sdk/pkg/api/speak/v1/websocket/interfaces"
	dginterfaces "github.com/deepgram/deepgram-go-sdk/pkg/client/interfaces"
	dglisten "github.com/deepgram/deepgram-go-sdk/pkg/client/listen"
	dgspeak "github.com/deepgram/deepgram-go-sdk/pkg/client/speak"
)

// Deepgram environment + defaults. Models are best-effort and always
// overridable; the live proof arbitrates them.
const (
	EnvDeepgramAPIKey = "DEEPGRAM_API_KEY"
	// EnvDeepgramHost overrides the Deepgram API host (regions, proxies,
	// hermetic fakes). Empty selects the SDK default; "ws://..." targets
	// a local fake for streaming.
	EnvDeepgramHost = "DEEPGRAM_HOST"

	DeepgramDefaultSTTModel = "nova-3"
	DeepgramDefaultTTSModel = "aura-asteria-en"

	deepgramEncoding   = "linear16"
	deepgramSampleRate = 16000
)

// dgClientOptions builds SDK client options with the host override.
func dgClientOptions() *dginterfaces.ClientOptions {
	return &dginterfaces.ClientOptions{Host: strings.TrimSpace(os.Getenv(EnvDeepgramHost))}
}

// DeepgramVoice builds the Deepgram slot pair. Empty models select
// provider defaults.
func DeepgramVoice(apiKey, sttModel, ttsModel string) (Voice, error) {
	if strings.TrimSpace(apiKey) == "" {
		return Voice{}, fmt.Errorf("voice: %s required", EnvDeepgramAPIKey)
	}
	if sttModel == "" {
		sttModel = DeepgramDefaultSTTModel
	}
	if ttsModel == "" {
		ttsModel = DeepgramDefaultTTSModel
	}
	return Voice{
		Name: "deepgram",
		STT:  &deepgramSTT{key: apiKey, model: sttModel},
		TTS:  &deepgramTTS{key: apiKey, model: ttsModel},
	}, nil
}

type deepgramSTT struct {
	key   string
	model string
}

// Transcribe implements Transcriber via prerecorded REST.
func (s *deepgramSTT) Transcribe(ctx context.Context, pcm16 []byte, opts TranscribeOptions) ([]TranscriptSegment, error) {
	if len(pcm16) == 0 {
		return nil, fmt.Errorf("voice: empty audio")
	}
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	language := opts.Language
	if language == "" {
		language = "en"
	}
	rest := dglistenrest.New(dglisten.NewREST(s.key, dgClientOptions()))
	resp, err := rest.FromStream(ctx, bytes.NewReader(pcm16),
		&dginterfaces.PreRecordedTranscriptionOptions{
			Model: model, Language: language,
			Encoding: deepgramEncoding, SampleRate: deepgramSampleRate, Channels: 1,
			Punctuate: true, SmartFormat: true,
		})
	if err != nil {
		return nil, fmt.Errorf("voice: deepgram transcribe: %w", err)
	}
	if resp == nil || resp.Results == nil || len(resp.Results.Channels) == 0 ||
		len(resp.Results.Channels[0].Alternatives) == 0 {
		return nil, fmt.Errorf("voice: deepgram transcribe: empty result")
	}
	alt := resp.Results.Channels[0].Alternatives[0]
	seg := TranscriptSegment{Text: alt.Transcript, Final: true}
	if len(alt.Words) > 0 {
		seg.StartMs = int64(alt.Words[0].Start * 1000)
		seg.EndMs = int64(alt.Words[len(alt.Words)-1].End * 1000)
	}
	return []TranscriptSegment{seg}, nil
}

// dgListenCallback forwards live transcripts into a segments channel.
type dgListenCallback struct {
	sender    *streamSender[TranscriptSegment]
	ctx       context.Context
	closed    chan struct{}
	finalCh   chan struct{}
	finalOnce sync.Once
	once      sync.Once
	mu        sync.Mutex
	err       error
}

func (c *dgListenCallback) Message(mr *dglivemsg.MessageResponse) error {
	if mr == nil || len(mr.Channel.Alternatives) == 0 {
		return nil
	}
	seg := TranscriptSegment{
		Text:  mr.Channel.Alternatives[0].Transcript,
		Final: mr.IsFinal || mr.SpeechFinal,
	}
	seg.StartMs = int64(mr.Start * 1000)
	if seg.Final {
		c.finalOnce.Do(func() { close(c.finalCh) })
		// Finals deliver reliably or fail the stream loudly; a lost
		// final must never let the turn act on partials alone.
		return c.sender.emitReliable(c.ctx, seg)
	}
	// Partials shed past capacity (interim by nature). Never blocks,
	// never panics, never poisons cb.err on cancel.
	c.sender.emit(seg)
	return nil
}

func (c *dgListenCallback) Error(er *dglivemsg.ErrorResponse) error {
	// Post-close transport noise (EOF as the socket tears down) is not a
	// transcription failure: the server already said goodbye.
	select {
	case <-c.closed:
		return nil
	default:
	}
	c.mu.Lock()
	if c.err == nil && er != nil {
		c.err = fmt.Errorf("voice: deepgram stream: %s %s", er.ErrCode, er.Description)
	}
	c.mu.Unlock()
	return nil
}

func (c *dgListenCallback) Close(*dglivemsg.CloseResponse) error {
	c.once.Do(func() { close(c.closed) })
	return nil
}

func (c *dgListenCallback) Open(*dglivemsg.OpenResponse) error                   { return nil }
func (c *dgListenCallback) Metadata(*dglivemsg.MetadataResponse) error           { return nil }
func (c *dgListenCallback) SpeechStarted(*dglivemsg.SpeechStartedResponse) error { return nil }
func (c *dgListenCallback) UtteranceEnd(*dglivemsg.UtteranceEndResponse) error   { return nil }
func (c *dgListenCallback) UnhandledEvent([]byte) error                          { return nil }

// TranscribeStream implements Transcriber via live WebSocket.
func (s *deepgramSTT) TranscribeStream(ctx context.Context, opts TranscribeOptions) (TranscriptionStream, error) {
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	language := opts.Language
	if language == "" {
		language = "en"
	}
	cb := &dgListenCallback{
		sender:  newStreamSender[TranscriptSegment](),
		closed:  make(chan struct{}),
		finalCh: make(chan struct{}),
	}
	sctx, cancel := context.WithCancel(ctx)
	cb.ctx = sctx
	ws, err := dglisten.NewWSUsingCallback(sctx, s.key, dgClientOptions(),
		&dginterfaces.LiveTranscriptionOptions{
			Model: model, Language: language,
			Encoding: deepgramEncoding, SampleRate: deepgramSampleRate, Channels: 1,
			InterimResults: true, Punctuate: true, SmartFormat: true,
		}, cb)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("voice: deepgram stream: %w", err)
	}
	// NB: the SDK treats retry count as total attempts, so 0 never dials.
	if !ws.ConnectWithCancel(sctx, cancel, 3) {
		cancel()
		return nil, fmt.Errorf("voice: deepgram stream: connect failed")
	}
	return &dgListenStream{ws: ws, cb: cb, ctx: sctx, cancel: cancel}, nil
}

type dgListenStream struct {
	ws interface {
		Write([]byte) (int, error)
		Finalize() error
		Finish()
		Stop()
	}
	cb     *dgListenCallback
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
}

func (s *dgListenStream) WritePCM16(pcm []byte) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	if len(pcm) == 0 {
		return fmt.Errorf("voice: empty audio chunk")
	}
	_, err := s.ws.Write(pcm)
	return err
}

func (s *dgListenStream) Segments() <-chan TranscriptSegment { return s.cb.sender.channel() }

func (s *dgListenStream) Close() error {
	s.once.Do(func() {
		defer s.cancel()
		defer s.cb.sender.shutdown()
		_ = s.ws.Finalize()
		// Wait for the server goodbye, a final plus grace, or the cap.
		// Never linger silently after Finalize: the server kills idle
		// post-finalize sockets (NET-0001), so Stop() always says
		// CloseStream to shut the session down cleanly.
		timer := time.NewTimer(15 * time.Second)
		defer timer.Stop()
		waitDone := false
		for !waitDone {
			select {
			case <-s.cb.closed:
				waitDone = true
			case <-s.cb.finalCh:
				grace := time.NewTimer(2 * time.Second)
				select {
				case <-s.cb.closed:
				case <-s.ctx.Done():
				case <-grace.C:
				}
				grace.Stop()
				waitDone = true
			case <-timer.C:
				waitDone = true
			case <-s.ctx.Done():
				waitDone = true
			}
		}
		s.ws.Stop()
		s.ws.Finish()
	})
	s.cb.mu.Lock()
	defer s.cb.mu.Unlock()
	return s.cb.err
}

type deepgramTTS struct {
	key   string
	model string
}

// Synthesize implements Synthesizer via speak REST (mp3).
func (s *deepgramTTS) Synthesize(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, string, error) {
	if text == "" {
		return nil, "", fmt.Errorf("voice: empty text")
	}
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	encoding, format := "mp3", FormatMP3
	sampleRate := 0
	if opts.Format == FormatPCM16 {
		encoding, format, sampleRate = "linear16", FormatPCM16, deepgramSampleRate
	}
	rest := dgspeakrest.New(dgspeak.NewREST(s.key, dgClientOptions()))
	var buf dginterfaces.RawResponse
	_, err := rest.ToStream(ctx, text,
		&dginterfaces.SpeakOptions{Model: model, Encoding: encoding, SampleRate: sampleRate}, &buf)
	if err != nil {
		return nil, "", fmt.Errorf("voice: deepgram synthesize: %w", err)
	}
	return bytes.Clone(buf.Bytes()), format, nil
}

// dgSpeakCallback forwards binary audio frames into a chunks channel.
type dgSpeakCallback struct {
	sender  *streamSender[[]byte]
	ctx     context.Context
	flushed chan struct{}
	once    sync.Once
	mu      sync.Mutex
	err     error
}

func (c *dgSpeakCallback) Binary(byMsg []byte) error {
	// Audio chunks deliver reliably: a shed chunk would silently
	// corrupt the rendered speech. Loud timeout on a stalled consumer.
	return c.sender.emitReliable(c.ctx, bytes.Clone(byMsg))
}

func (c *dgSpeakCallback) Flush(*dgspeakmsg.FlushedResponse) error {
	c.once.Do(func() { close(c.flushed) })
	return nil
}

func (c *dgSpeakCallback) Error(er *dgspeakmsg.ErrorResponse) error {
	c.mu.Lock()
	if c.err == nil && er != nil {
		c.err = fmt.Errorf("voice: deepgram speak stream: %s %s", er.ErrCode, er.Description)
	}
	c.mu.Unlock()
	return nil
}

func (c *dgSpeakCallback) Open(*dgspeakmsg.OpenResponse) error         { return nil }
func (c *dgSpeakCallback) Metadata(*dgspeakmsg.MetadataResponse) error { return nil }
func (c *dgSpeakCallback) Clear(*dgspeakmsg.ClearedResponse) error     { return nil }
func (c *dgSpeakCallback) Close(*dgspeakmsg.CloseResponse) error       { return nil }
func (c *dgSpeakCallback) Warning(*dgspeakmsg.WarningResponse) error   { return nil }
func (c *dgSpeakCallback) UnhandledEvent([]byte) error                 { return nil }

// SynthesizeStream implements Synthesizer via speak WebSocket.
func (s *deepgramTTS) SynthesizeStream(ctx context.Context, text string, opts SynthesizeOptions) (AudioStream, error) {
	if text == "" {
		return nil, fmt.Errorf("voice: empty text")
	}
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	encoding := "mp3"
	sampleRate := 0
	if opts.Format == FormatPCM16 {
		encoding, sampleRate = "linear16", deepgramSampleRate
	}
	cb := &dgSpeakCallback{sender: newStreamSender[[]byte](), flushed: make(chan struct{})}
	sctx, cancel := context.WithCancel(ctx)
	cb.ctx = sctx
	ws, err := dgspeak.NewWSUsingCallback(sctx, s.key, dgClientOptions(),
		&dginterfaces.WSSpeakOptions{Model: model, Encoding: encoding, SampleRate: sampleRate}, cb)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("voice: deepgram speak stream: %w", err)
	}
	// NB: the SDK treats retry count as total attempts, so 0 never dials.
	if !ws.ConnectWithCancel(sctx, cancel, 3) {
		cancel()
		return nil, fmt.Errorf("voice: deepgram speak stream: connect failed")
	}
	if err := ws.Speak(text); err != nil {
		cancel()
		ws.Finish()
		return nil, fmt.Errorf("voice: deepgram speak: %w", err)
	}
	if err := ws.Flush(); err != nil {
		cancel()
		ws.Finish()
		return nil, fmt.Errorf("voice: deepgram flush: %w", err)
	}
	out := &dgSpeakStream{ws: ws, cb: cb, ctx: sctx, cancel: cancel}
	go out.drain()
	return out, nil
}

type dgSpeakStream struct {
	ws interface {
		Finish()
	}
	cb     *dgSpeakCallback
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
}

func (s *dgSpeakStream) drain() {
	defer s.cb.sender.shutdown()
	timer := time.NewTimer(60 * time.Second)
	defer timer.Stop()
	select {
	case <-s.cb.flushed:
	case <-timer.C:
	case <-s.ctx.Done():
	}
	s.ws.Finish()
}

func (s *dgSpeakStream) Chunks() <-chan []byte { return s.cb.sender.channel() }

func (s *dgSpeakStream) Close() error {
	s.once.Do(func() { s.cancel() })
	s.cb.mu.Lock()
	defer s.cb.mu.Unlock()
	return s.cb.err
}
