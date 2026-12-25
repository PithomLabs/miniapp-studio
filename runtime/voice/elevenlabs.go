package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"

	elclient "github.com/elevenlabs/elevenlabs-go/client"
	elstt "github.com/elevenlabs/elevenlabs-go/speechtotext/client"
	eltypes "github.com/elevenlabs/elevenlabs-go/types"
)

// ElevenLabs environment + defaults. Models are best-effort and always
// overridable; the live proof arbitrates them. The default voice is a
// documented premade voice usable without a paid plan; the owner may
// override it with any dashboard voice id.
const (
	EnvElevenLabsAPIKey = "ELEVENLABS_API_KEY"

	ElevenLabsDefaultSTTModel = "scribe_v2"
	ElevenLabsDefaultTTSModel = "eleven_multilingual_v2"
	// ElevenLabsDefaultVoiceID is the long-stable premade "Adam" voice,
	// verified present in the public /v1/voices lineup (the older Rachel
	// id has rotated out of the catalog).
	ElevenLabsDefaultVoiceID = "pNInz6obpgDQGcFmaJgB"

	elevenLabsAudioFormat = "pcm_16000"
	elevenLabsBaseURL     = "https://api.elevenlabs.io"

	// elMaxErrBody caps upstream error bodies in wrapped errors: the API
	// echoes request payloads on 422, which once dumped 300KB of WAV
	// into a transcript. The JSON head keeps the useful Detail.
	elMaxErrBody = 2048
)

// elErrf wraps an upstream error, truncating long bodies.
func elErrf(action string, err error) error {
	msg := err.Error()
	if len(msg) > elMaxErrBody {
		msg = msg[:elMaxErrBody] + "…(truncated)"
	}
	return fmt.Errorf("voice: elevenlabs %s: %s", action, msg)
}

// ElevenLabsVoice builds the ElevenLabs slot pair. Empty models select
// provider defaults.
func ElevenLabsVoice(apiKey, sttModel, ttsModel string) (Voice, error) {
	if strings.TrimSpace(apiKey) == "" {
		return Voice{}, fmt.Errorf("voice: %s required", EnvElevenLabsAPIKey)
	}
	if sttModel == "" {
		sttModel = ElevenLabsDefaultSTTModel
	}
	if ttsModel == "" {
		ttsModel = ElevenLabsDefaultTTSModel
	}
	return Voice{
		Name: "elevenlabs",
		STT:  &elevenLabsSTT{key: apiKey, model: sttModel},
		TTS:  &elevenLabsTTS{key: apiKey, model: ttsModel},
	}, nil
}

// pcm16ToWAV frames raw PCM16 mono 16kHz bytes in a WAV container so
// file-based STT endpoints accept them.
func pcm16ToWAV(pcm []byte) []byte {
	var h bytes.Buffer
	h.WriteString("RIFF")
	_ = binary.Write(&h, binary.LittleEndian, uint32(36+len(pcm)))
	h.WriteString("WAVEfmt ")
	_ = binary.Write(&h, binary.LittleEndian, uint32(16))
	_ = binary.Write(&h, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(&h, binary.LittleEndian, uint16(1)) // mono
	_ = binary.Write(&h, binary.LittleEndian, uint32(16000))
	_ = binary.Write(&h, binary.LittleEndian, uint32(16000*2))
	_ = binary.Write(&h, binary.LittleEndian, uint16(2))
	_ = binary.Write(&h, binary.LittleEndian, uint16(16))
	h.WriteString("data")
	_ = binary.Write(&h, binary.LittleEndian, uint32(len(pcm)))
	return append(h.Bytes(), pcm...)
}

type elevenLabsSTT struct {
	key   string
	model string
}

func (s *elevenLabsSTT) client() *elclient.Client {
	return elclient.NewClient(elclient.WithApiKey(&s.key))
}

// Transcribe implements Transcriber via Scribe, hand-rolled multipart:
// the SDK's Convert takes File as *string, which the API rejects with
// 422 (it requires a real file part). WAV-framed PCM16 rides as a
// named file part alongside model_id.
func (s *elevenLabsSTT) Transcribe(ctx context.Context, pcm16 []byte, opts TranscribeOptions) ([]TranscriptSegment, error) {
	if len(pcm16) == 0 {
		return nil, fmt.Errorf("voice: empty audio")
	}
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, err := w.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe form: %w", err)
	}
	if _, err := fw.Write(pcm16ToWAV(pcm16)); err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe form: %w", err)
	}
	if err := w.WriteField("model_id", model); err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe form: %w", err)
	}
	if opts.Language != "" {
		if err := w.WriteField("language_code", opts.Language); err != nil {
			return nil, fmt.Errorf("voice: elevenlabs transcribe form: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe form: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		elevenLabsBaseURL+"/v1/speech-to-text", &body)
	if err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe request: %w", err)
	}
	req.Header.Set("xi-api-key", s.key)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxAudioBytes+1))
	if err != nil {
		return nil, fmt.Errorf("voice: elevenlabs transcribe read: %w", err)
	}
	if resp.StatusCode/100 != 2 {
		return nil, elErrf("transcribe",
			fmt.Errorf("%d: %s", resp.StatusCode, strings.TrimSpace(string(raw))))
	}
	var out struct {
		Text  string `json:"text"`
		Words []struct {
			Start *float64 `json:"start"`
			End   *float64 `json:"end"`
		} `json:"words"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, elErrf("transcribe decode", err)
	}
	seg := TranscriptSegment{Text: out.Text, Final: true}
	if len(out.Words) > 0 {
		if st := out.Words[0].Start; st != nil {
			seg.StartMs = int64(*st * 1000)
		}
		if e := out.Words[len(out.Words)-1].End; e != nil {
			seg.EndMs = int64(*e * 1000)
		}
	}
	return []TranscriptSegment{seg}, nil
}

// TranscribeStream implements Transcriber via the Scribe realtime socket.
func (s *elevenLabsSTT) TranscribeStream(ctx context.Context, opts TranscribeOptions) (TranscriptionStream, error) {
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	format := elevenLabsAudioFormat
	req := &elstt.SpeechToTextConnectRequest{
		ModelId:     eltypes.SpeechToTextRealtimeModelId(model),
		AudioFormat: &format,
	}
	if opts.Language != "" {
		req.LanguageCode = &opts.Language
	}
	sctx, cancel := context.WithCancel(ctx)
	sock, err := s.client().SpeechToText.Realtime(sctx, req)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("voice: elevenlabs stream: %w", err)
	}
	st := &elevenLabsStream{
		sock: sock, sender: newStreamSender[TranscriptSegment](),
		ctx: sctx, cancel: cancel,
	}
	sock.OnReceiveTranscription(func(rt *eltypes.ReceiveTranscription) {
		if rt == nil {
			return
		}
		var seg TranscriptSegment
		switch {
		case rt.PartialTranscript != nil:
			seg = TranscriptSegment{Text: rt.PartialTranscript.Text}
		case rt.CommittedTranscript != nil:
			seg = TranscriptSegment{Text: rt.CommittedTranscript.Text, Final: true}
		default:
			return
		}
		if seg.Final {
			// Committed transcripts deliver reliably or fail the
			// stream loudly; the void callback records the error
			// for Close to report.
			if err := st.sender.emitReliable(sctx, seg); err != nil {
				st.mu.Lock()
				if st.err == nil {
					st.err = err
				}
				st.mu.Unlock()
			}
			return
		}
		// Partials shed past capacity. Never blocks, never panics,
		// even racing Close.
		st.sender.emit(seg)
	})
	sock.OnError(func(err error) {
		st.mu.Lock()
		if st.err == nil {
			st.err = fmt.Errorf("voice: elevenlabs stream: %w", err)
		}
		st.mu.Unlock()
	})
	sock.Start()
	return st, nil
}

type elevenLabsStream struct {
	sock interface {
		SendBinary(context.Context, []byte) error
		Close() error
	}
	sender *streamSender[TranscriptSegment]
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
	mu     sync.Mutex
	err    error
}

func (s *elevenLabsStream) WritePCM16(pcm []byte) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	if len(pcm) == 0 {
		return fmt.Errorf("voice: empty audio chunk")
	}
	return s.sock.SendBinary(s.ctx, pcm)
}

func (s *elevenLabsStream) Segments() <-chan TranscriptSegment { return s.sender.channel() }

func (s *elevenLabsStream) Close() error {
	s.once.Do(func() {
		// Cancel first so the socket loop stops invoking callbacks,
		// then close transport, then the segments channel exactly once.
		s.cancel()
		_ = s.sock.Close()
		s.sender.shutdown()
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

type elevenLabsTTS struct {
	key   string
	model string
}

// Synthesize implements Synthesizer via TTS Convert (mp3).
func (s *elevenLabsTTS) Synthesize(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, string, error) {
	if text == "" {
		return nil, "", fmt.Errorf("voice: empty text")
	}
	voice := opts.Voice
	if voice == "" {
		voice = ElevenLabsDefaultVoiceID
	}
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	body := &eltypes.BodyTextToSpeechFull{Text: text, ModelId: &model}
	format := FormatMP3
	if opts.Format == FormatPCM16 {
		pcm := eltypes.ConvertTextToSpeechRequestOutputFormatPcm16000
		body.OutputFormat = &pcm
		format = FormatPCM16
	}
	r, err := s.client().TextToSpeech.Convert(ctx, voice, body)
	if err != nil {
		return nil, "", elErrf("synthesize", err)
	}
	audio, err := io.ReadAll(io.LimitReader(r, MaxAudioBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("voice: elevenlabs read audio: %w", err)
	}
	if len(audio) > MaxAudioBytes {
		return nil, "", fmt.Errorf("voice: audio %d bytes exceeds bound %d", len(audio), MaxAudioBytes)
	}
	return audio, format, nil
}

func (s *elevenLabsTTS) client() *elclient.Client {
	return elclient.NewClient(elclient.WithApiKey(&s.key))
}

// SynthesizeStream implements Synthesizer via TTS streaming.
func (s *elevenLabsTTS) SynthesizeStream(ctx context.Context, text string, opts SynthesizeOptions) (AudioStream, error) {
	if text == "" {
		return nil, fmt.Errorf("voice: empty text")
	}
	voice := opts.Voice
	if voice == "" {
		voice = ElevenLabsDefaultVoiceID
	}
	model := s.model
	if opts.Model != "" {
		model = opts.Model
	}
	req := &eltypes.StreamTextToSpeechRequest{Text: text, ModelId: &model}
	if opts.Format == FormatPCM16 {
		pcm := eltypes.StreamTextToSpeechRequestOutputFormatPcm16000
		req.OutputFormat = &pcm
	}
	r, err := s.client().TextToSpeech.Stream(ctx, voice, req)
	if err != nil {
		return nil, elErrf("stream", err)
	}
	sctx, cancel := context.WithCancel(ctx)
	out := &elevenReaderStream{chunks: make(chan []byte, 8), cancel: cancel}
	// The SDK types the body as io.Reader; the concrete value is the
	// HTTP response body. Retaining the Closer lets Close unblock the
	// pump's Read instead of leaking it.
	if c, ok := r.(io.Closer); ok {
		out.body = c
	}
	out.wg.Add(1)
	go out.pump(sctx, r)
	return out, nil
}

// MaxAudioBytes bounds one voice payload in either direction
// (8 MiB ≈ 90s of mp3 speech, ≈ 4min of PCM16 mono 16kHz).
const MaxAudioBytes = 8 << 20

type elevenReaderStream struct {
	chunks chan []byte
	cancel context.CancelFunc
	body   io.Closer
	wg     sync.WaitGroup
	once   sync.Once
	mu     sync.Mutex
	err    error
}

func (s *elevenReaderStream) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.err = err
	}
}

func (s *elevenReaderStream) pump(ctx context.Context, r io.Reader) {
	defer s.wg.Done()
	defer close(s.chunks)
	defer s.cancel()
	buf := make([]byte, 32<<10)
	total := 0
	for {
		n, err := r.Read(buf)
		if n > 0 {
			total += n
			if total > MaxAudioBytes {
				s.fail(fmt.Errorf("voice: audio exceeds bound %d", MaxAudioBytes))
				return
			}
			cp := bytes.Clone(buf[:n])
			select {
			case s.chunks <- cp:
			case <-ctx.Done():
				return
			}
		}
		if err != nil {
			// EOF is clean termination; errors racing our own
			// cancel (e.g. read on the body we just closed) are
			// quiet — anything else fails delivery loudly.
			if err != io.EOF && ctx.Err() == nil {
				s.fail(fmt.Errorf("voice: elevenlabs stream read: %w", err))
			}
			return
		}
	}
}

func (s *elevenReaderStream) Chunks() <-chan []byte { return s.chunks }

func (s *elevenReaderStream) Close() error {
	s.once.Do(func() {
		s.cancel()
		// Unblock the pump's Read, then join it: no goroutine
		// outlives the stream and no failure goes unreported.
		if s.body != nil {
			_ = s.body.Close()
		}
		s.wg.Wait()
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}
