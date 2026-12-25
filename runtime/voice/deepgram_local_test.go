package voice

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	dgws "github.com/dvonthenen/websocket"
)

// fakeListenServer is a hermetic Deepgram live-transcription stand-in:
// it records audio frames and control text, answers Finalize with one
// canned final, then closes. It proves what our adapter puts on the
// wire without spending or network.
type fakeListenServer struct {
	t      *testing.T
	mu     sync.Mutex
	binary [][]byte
	texts  []string
	srv    *httptest.Server
}

func newFakeListenServer(t *testing.T) *fakeListenServer {
	t.Helper()
	f := &fakeListenServer{t: t}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		up := dgws.Upgrader{}
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("fake listen upgrade: %v", err)
			return
		}
		defer c.Close()
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				return
			}
			f.mu.Lock()
			switch mt {
			case dgws.BinaryMessage:
				cp := append([]byte(nil), msg...)
				f.binary = append(f.binary, cp)
			case dgws.TextMessage:
				f.texts = append(f.texts, string(msg))
			}
			finalize := mt == dgws.TextMessage && strings.Contains(string(msg), "Finalize")
			f.mu.Unlock()
			if finalize {
				results := `{"type":"Results","channel_index":[0,1],"duration":0.5,` +
					`"start":0.0,"is_final":true,"speech_final":true,` +
					`"channel":{"alternatives":[{"transcript":"the quick brown fox",` +
					`"confidence":0.99,"words":[]}]},` +
					`"metadata":{"request_id":"local","model_info":{"name":"fake",` +
					`"version":"fake","arch":"fake"},"model_uuid":"local"},` +
					`"from_finalize":true}`
				if err := c.WriteMessage(dgws.TextMessage, []byte(results)); err != nil {
					t.Errorf("fake listen write results: %v", err)
					return
				}
				// Graceful protocol close (a text {"type":"Close"} is NOT
				// routed by the SDK; only the close frame is).
				if err := c.WriteMessage(dgws.CloseMessage,
					dgws.FormatCloseMessage(dgws.CloseNormalClosure, "")); err != nil {
					t.Errorf("fake listen write close: %v", err)
					return
				}
				// Drain until the client goes away (ctx end), then exit.
				_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
				for {
					if _, _, err := c.ReadMessage(); err != nil {
						return
					}
				}
			}
		}
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeListenServer) host() string {
	return "ws://" + strings.TrimPrefix(f.srv.URL, "http://")
}

// TestDeepgramListenStreamLocal drives the real adapter (real SDK) against
// the fake: audio halves must arrive as binary frames, Close must
// finalize, and the canned final must surface as a segment.
func TestDeepgramListenStreamLocal(t *testing.T) {
	f := newFakeListenServer(t)
	t.Setenv(EnvDeepgramHost, f.host())
	v, err := DeepgramVoice("local-test-key", "", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ss, err := v.STT.TranscribeStream(ctx, TranscribeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	first := make([]byte, 512)
	for i := range first {
		first[i] = byte(i)
	}
	second := make([]byte, 512)
	for i := range second {
		second[i] = byte(255 - i)
	}
	if err := ss.WritePCM16(first); err != nil {
		t.Fatal(err)
	}
	if err := ss.WritePCM16(second); err != nil {
		t.Fatal(err)
	}
	if err := ss.Close(); err != nil {
		t.Fatal(err)
	}
	var segs []TranscriptSegment
	for s := range ss.Segments() {
		segs = append(segs, s)
	}
	if got := JoinSegments(segs); !strings.Contains(strings.ToLower(got), "fox") {
		t.Fatalf("local stream transcript %q lacks 'fox' (segments=%d)", got, len(segs))
	}
	// F-002 proof: cancelling before Close still shuts down cleanly —
	// Stop/Finish run unconditionally, no hang, no error.
	cancelFirst := func(t *testing.T) {
		t.Helper()
		f2 := newFakeListenServer(t)
		t.Setenv(EnvDeepgramHost, f2.host())
		v2, err := DeepgramVoice("local-test-key", "", "")
		if err != nil {
			t.Fatal(err)
		}
		ctx2, cancel2 := context.WithCancel(context.Background())
		ss2, err := v2.STT.TranscribeStream(ctx2, TranscribeOptions{})
		if err != nil {
			t.Fatal(err)
		}
		cancel2()
		deadline := time.After(30 * time.Second)
		errCh := make(chan error, 1)
		go func() { errCh <- ss2.Close() }()
		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("Close after cancel: %v", err)
			}
		case <-deadline:
			t.Fatal("Close after cancel hung")
		}
		select {
		case _, ok := <-ss2.Segments():
			if ok {
				t.Fatal("Segments open after Close")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("Segments never closed")
		}
	}
	t.Run("cancelClose", cancelFirst)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.binary) != 2 {
		t.Fatalf("server saw %d binary frames, want 2", len(f.binary))
	}
	if string(f.binary[0]) != string(first) || string(f.binary[1]) != string(second) {
		t.Fatal("server binary frames do not match written halves")
	}
	sawFinalize := false
	for _, tx := range f.texts {
		if strings.Contains(tx, "Finalize") {
			sawFinalize = true
		}
	}
	if !sawFinalize {
		t.Fatalf("server saw no Finalize (texts=%q)", f.texts)
	}
}
