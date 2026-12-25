package voice

import (
	"context"
	"strings"
	"testing"
)

func TestFakeTranscriber(t *testing.T) {
	f := NewFakeTranscriber(
		[]TranscriptSegment{{Text: "he", Final: true}},
		[]TranscriptSegment{{Text: "llo", Final: true}},
	)
	segs, err := f.Transcribe(context.Background(), []byte{1, 2}, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if JoinSegments(segs) != "he" {
		t.Fatalf("got %q", JoinSegments(segs))
	}
	segs, _ = f.Transcribe(context.Background(), []byte{1}, TranscribeOptions{})
	if JoinSegments(segs) != "llo" {
		t.Fatalf("second call got %q", JoinSegments(segs))
	}
	if _, err := f.Transcribe(context.Background(), nil, TranscribeOptions{}); err == nil {
		t.Fatal("empty audio accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.Transcribe(ctx, []byte{1}, TranscribeOptions{}); err == nil {
		t.Fatal("cancelled ctx accepted")
	}
}

func TestFakeTranscriptionStream(t *testing.T) {
	f := NewFakeTranscriber([]TranscriptSegment{
		{Text: "par", Final: false}, {Text: "partial", Final: true},
	})
	st, err := f.TranscribeStream(context.Background(), TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.WritePCM16([]byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := st.WritePCM16(nil); err == nil {
		t.Fatal("empty chunk accepted")
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	var got []TranscriptSegment
	for s := range st.Segments() {
		got = append(got, s)
	}
	if len(got) != 2 || got[0].Final || !got[1].Final {
		t.Fatalf("segments: %+v", got)
	}
}

func TestFakeTranscriptionStreamCancel(t *testing.T) {
	f := NewFakeTranscriber([]TranscriptSegment{{Text: "x", Final: true}})
	ctx, cancel := context.WithCancel(context.Background())
	st, err := f.TranscribeStream(ctx, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := st.WritePCM16([]byte{1}); err == nil {
		t.Fatal("write after cancel accepted")
	}
	_ = st.Close()
	n := 0
	for range st.Segments() {
		n++
	}
	if n != 0 {
		t.Fatalf("cancelled stream emitted %d segments", n)
	}
}

func TestFakeSynthesizer(t *testing.T) {
	f := &FakeSynthesizer{}
	audio, format, err := f.Synthesize(context.Background(), "hi", SynthesizeOptions{})
	if err != nil || format == "" || !strings.Contains(string(audio), "hi") {
		t.Fatalf("audio=%q format=%q err=%v", audio, format, err)
	}
	if _, _, err := f.Synthesize(context.Background(), "", SynthesizeOptions{}); err == nil {
		t.Fatal("empty text accepted")
	}
	st, err := f.SynthesizeStream(context.Background(), "hello world", SynthesizeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var parts [][]byte
	for c := range st.Chunks() {
		parts = append(parts, c)
	}
	if len(parts) != 2 || string(append(parts[0], parts[1]...)) != "FAKEAUDIO:hello world" {
		t.Fatalf("chunks: %q", parts)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestProviderConstructors(t *testing.T) {
	if _, err := DeepgramVoice("", "", ""); err == nil {
		t.Fatal("deepgram empty key accepted")
	}
	dg, err := DeepgramVoice("k", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if dg.Name != "deepgram" || dg.STT == nil || dg.TTS == nil {
		t.Fatalf("bad bundle %+v", dg)
	}
	if _, err := ElevenLabsVoice("", "", ""); err == nil {
		t.Fatal("elevenlabs empty key accepted")
	}
	el, err := ElevenLabsVoice("k", "scribe-x", "tts-y")
	if err != nil {
		t.Fatal(err)
	}
	if el.Name != "elevenlabs" {
		t.Fatalf("bad bundle %+v", el)
	}
}

func TestPCM16ToWAV(t *testing.T) {
	pcm := []byte{1, 2, 3, 4}
	wav := pcm16ToWAV(pcm)
	if len(wav) != 44+len(pcm) {
		t.Fatalf("len %d", len(wav))
	}
	if string(wav[0:4]) != "RIFF" || string(wav[8:16]) != "WAVEfmt " || string(wav[36:40]) != "data" {
		t.Fatal("bad wav framing")
	}
}

func TestJoinSegmentsFinalsOnly(t *testing.T) {
	got := JoinSegments([]TranscriptSegment{
		{Text: "a", Final: false}, {Text: "b", Final: true}, {Text: "c", Final: true},
	})
	if got != "bc" {
		t.Fatalf("got %q", got)
	}
}
