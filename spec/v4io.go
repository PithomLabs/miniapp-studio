package spec

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// ReadV4File reads and validates a v4 document through the audited
// opener (symlink-safe, owner-only) with a streaming size cap at the
// platform document bound (MaxSpecBytes — one shared limit, no
// competing v4-specific cap). Oversize input errors without decoding
// anything. Returns validation errors as V4Errors.
func ReadV4File(path string) (V4Doc, error) {
	f, err := secrets.OpenSecure(path)
	if err != nil {
		return V4Doc{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxSpecBytes+1))
	if err != nil {
		return V4Doc{}, err
	}
	if len(raw) > MaxSpecBytes {
		return V4Doc{}, &TooLargeError{Path: path, Limit: MaxSpecBytes}
	}
	doc, errs := ParseV4(raw)
	if len(errs) > 0 {
		return V4Doc{}, V4Errors(errs)
	}
	return doc, nil
}

// MarshalV4 renders a v4 document in canonical form: compact JSON
// with declaration-ordered fields, deterministic across runs (the
// structs hold no maps). It does not validate; readers and the
// generator validate explicitly at their boundaries.
func MarshalV4(doc V4Doc) ([]byte, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("marshal v4: %w", err)
	}
	return raw, nil
}
