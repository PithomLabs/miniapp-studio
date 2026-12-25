package sdk

import (
	"errors"
	"reflect"
	"testing"
)

func TestVoiceVerbsStub(t *testing.T) {
	task := NewTask("ten1", "user-1", TaskHooks{
		VoiceTranscribe: func(site string, req VoiceTranscribeRequest) ([]VoiceSegment, error) {
			if site != "s" || req.Provider != VoiceDeepgram || len(req.Audio) != 2 {
				return nil, errors.New("bad args")
			}
			return []VoiceSegment{{Text: "hi", Final: true}}, nil
		},
		VoiceSynthesize: func(site string, req VoiceSynthesizeRequest) (VoiceAudio, error) {
			if req.Provider != VoiceElevenLabs || req.Text != "hi" {
				return VoiceAudio{}, errors.New("bad args")
			}
			return VoiceAudio{Audio: []byte{9}, Format: VoiceFormatMP3}, nil
		},
	})
	segs, err := VoiceTranscribe(task, "s", VoiceTranscribeRequest{
		Provider: VoiceDeepgram, Audio: []byte{1, 2},
	})
	if err != nil || len(segs) != 1 || segs[0].Text != "hi" {
		t.Fatalf("transcribe: %+v %v", segs, err)
	}
	out, err := VoiceSynthesize(task, "s", VoiceSynthesizeRequest{
		Provider: VoiceElevenLabs, Text: "hi", Voice: "v1",
	})
	if err != nil || out.Format != VoiceFormatMP3 || len(out.Audio) != 1 {
		t.Fatalf("synthesize: %+v %v", out, err)
	}
}

func TestVoiceStreamStub(t *testing.T) {
	task := NewTask("ten1", "user-1", TaskHooks{
		VoiceTranscribeStream: func(site string, req VoiceTranscribeRequest, emit func(VoiceSegment) error) error {
			for _, s := range []VoiceSegment{{Text: "a"}, {Text: "ab", Final: true}} {
				if err := emit(s); err != nil {
					return err
				}
			}
			return nil
		},
		VoiceSynthesizeStream: func(site string, req VoiceSynthesizeRequest, emit func([]byte) error) error {
			return emit([]byte{1, 2, 3})
		},
	})
	var segs []VoiceSegment
	if err := VoiceTranscribeStream(task, "s", VoiceTranscribeRequest{
		Provider: VoiceDeepgram, Audio: []byte{7},
	}, func(s VoiceSegment) error {
		segs = append(segs, s)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(segs) != 2 || segs[1].Final != true {
		t.Fatalf("segments: %+v", segs)
	}
	var chunks [][]byte
	if err := VoiceSynthesizeStream(task, "s", VoiceSynthesizeRequest{
		Provider: VoiceElevenLabs, Text: "x",
	}, func(c []byte) error {
		chunks = append(chunks, c)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(chunks, [][]byte{{1, 2, 3}}) {
		t.Fatalf("chunks: %v", chunks)
	}
}

func TestVoicePanics(t *testing.T) {
	bound := NewTask("ten1", "user-1", TaskHooks{
		VoiceTranscribe:       func(string, VoiceTranscribeRequest) ([]VoiceSegment, error) { return nil, nil },
		VoiceTranscribeStream: func(string, VoiceTranscribeRequest, func(VoiceSegment) error) error { return nil },
		VoiceSynthesize:       func(string, VoiceSynthesizeRequest) (VoiceAudio, error) { return VoiceAudio{}, nil },
		VoiceSynthesizeStream: func(string, VoiceSynthesizeRequest, func([]byte) error) error { return nil },
	})
	unbound := NewTask("ten1", "user-1", TaskHooks{})
	treq := VoiceTranscribeRequest{Provider: VoiceDeepgram, Audio: []byte{1}}
	sreq := VoiceSynthesizeRequest{Provider: VoiceDeepgram, Text: "x"}
	mustPanic(t, "unbound-transcribe", func() { _, _ = VoiceTranscribe(unbound, "s", treq) })
	mustPanic(t, "unbound-synthesize", func() { _, _ = VoiceSynthesize(unbound, "s", sreq) })
	mustPanic(t, "foreign-ctx", func() { _, _ = VoiceTranscribe("nope", "s", treq) })
	mustPanic(t, "empty-site", func() { _, _ = VoiceTranscribe(bound, "", treq) })
	mustPanic(t, "bad-provider", func() {
		_, _ = VoiceTranscribe(bound, "s", VoiceTranscribeRequest{Provider: "nope", Audio: []byte{1}})
	})
	mustPanic(t, "empty-audio", func() {
		_, _ = VoiceTranscribe(bound, "s", VoiceTranscribeRequest{Provider: VoiceDeepgram})
	})
	mustPanic(t, "empty-text", func() {
		_, _ = VoiceSynthesize(bound, "s", VoiceSynthesizeRequest{Provider: VoiceDeepgram})
	})
	mustPanic(t, "nil-emit", func() {
		_ = VoiceTranscribeStream(bound, "s", treq, nil)
	})
}
