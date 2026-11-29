package spec

import (
	"fmt"
	"io"
	"os"
)

// TooLargeError reports oversized specification input. Callers map it
// to typed user-facing errors; it never carries input content.
type TooLargeError struct {
	Path  string
	Limit int
}

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("spec %s exceeds %d bytes", e.Path, e.Limit)
}

// ReadSpecFile reads a specification file with a streaming size bound:
// at most MaxSpecBytes+1 are ever buffered, so a concurrently growing
// or sparse file cannot exhaust memory. Oversize input errors without
// decoding anything.
func ReadSpecFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxSpecBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxSpecBytes {
		return nil, &TooLargeError{Path: path, Limit: MaxSpecBytes}
	}
	return raw, nil
}
