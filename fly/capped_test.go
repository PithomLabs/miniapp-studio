package fly

import (
	"errors"
	"strings"
	"testing"
)

func TestCappedWriter(t *testing.T) {
	t.Run("under bound passes through", func(t *testing.T) {
		w := &cappedWriter{limit: 8, name: "stdout"}
		n, err := w.Write([]byte("12345678"))
		if err != nil || n != 8 || w.buf.String() != "12345678" {
			t.Fatalf("n=%d err=%v buf=%q", n, err, w.buf.String())
		}
	})
	t.Run("byte past bound fails typed", func(t *testing.T) {
		w := &cappedWriter{limit: 4, name: "stderr"}
		if _, err := w.Write([]byte("1234")); err != nil {
			t.Fatal(err)
		}
		if w.exceeded() {
			t.Fatal("exact bound flagged")
		}
		if _, err := w.Write([]byte("5")); err == nil {
			t.Fatal("overflow accepted")
		} else {
			var tl *OutputTooLargeError
			if !errors.As(err, &tl) || tl.Stream != "stderr" {
				t.Fatalf("err = %T %v", err, err)
			}
			if strings.Contains(err.Error(), "12345") {
				t.Fatalf("error leaks content: %v", err)
			}
		}
		if !w.exceeded() || w.buf.Len() != 4 {
			t.Fatalf("exceeded=%v len=%d", w.exceeded(), w.buf.Len())
		}
	})
	t.Run("single huge write fails without buffering it all", func(t *testing.T) {
		w := &cappedWriter{limit: 4, name: "stdout"}
		big := make([]byte, 1<<20)
		n, err := w.Write(big)
		if err == nil {
			t.Fatal("1MB write accepted")
		}
		if n != 4 || w.buf.Len() != 4 || !w.exceeded() {
			t.Fatalf("n=%d len=%d exceeded=%v", n, w.buf.Len(), w.exceeded())
		}
	})
	t.Run("stays failed and bounded after overflow", func(t *testing.T) {
		w := &cappedWriter{limit: 2, name: "stdout"}
		if _, err := w.Write([]byte("12345")); err == nil {
			t.Fatal("overflow accepted")
		}
		for i := 0; i < 3; i++ {
			if _, err := w.Write([]byte("xy")); err == nil {
				t.Fatal("post-overflow write accepted")
			}
		}
		if w.buf.Len() != 2 || !w.exceeded() {
			t.Fatalf("len=%d exceeded=%v", w.buf.Len(), w.exceeded())
		}
	})
	t.Run("empty writes ok", func(t *testing.T) {
		w := &cappedWriter{limit: 1, name: "stdout"}
		if n, err := w.Write(nil); err != nil || n != 0 {
			t.Fatalf("n=%d err=%v", n, err)
		}
	})
}
