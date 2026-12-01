package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// CallError is a failed control response with its machine-readable
// stage code preserved ("" for transport failures and legacy
// codeless responses). Error() keeps the historical "control: <msg>"
// shape so existing readers are unaffected.
type CallError struct {
	Code string
	Msg  string
}

func (e *CallError) Error() string { return "control: " + e.Msg }

// CallCode extracts the stage code from a Call error, or "".
func CallCode(err error) string {
	var ce *CallError
	if errors.As(err, &ce) {
		return ce.Code
	}
	return ""
}

// Client dials the control socket. One call per connection; the token
// travels only over the local socket, never in argv or env.
type Client struct {
	SocketPath string
	Timeout    time.Duration
}

// Call invokes one op and decodes the data payload into out (nil out
// skips decoding). Server-side failures arrive as Go errors naming the
// cause, never secret material.
func (c Client) Call(op, token string, payload any, out any) error {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = ioTimeout
	}
	conn, err := net.DialTimeout("unix", c.SocketPath, timeout)
	if err != nil {
		return fmt.Errorf("control: dial: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	var rawPayload json.RawMessage
	if payload != nil {
		rawPayload, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("control: encode payload: %w", err)
		}
	}
	encoded, err := json.Marshal(Request{Op: op, Token: token, Payload: rawPayload})
	if err != nil {
		return fmt.Errorf("control: encode request: %w", err)
	}
	// Length-prefixed frame; the write side stays OPEN (no half-close)
	// so the server can distinguish a live client from a dead one for
	// dispatch cancellation. Both ends ship in one binary — no mixed
	// versions in production (bootstrap restarts both together).
	var hdr [frameLenBytes]byte
	n := len(encoded)
	hdr[0], hdr[1], hdr[2], hdr[3] = byte(n>>24), byte(n>>16), byte(n>>8), byte(n)
	if _, err := conn.Write(append(hdr[:], encoded...)); err != nil {
		return fmt.Errorf("control: write: %w", err)
	}
	raw, err := io.ReadAll(io.LimitReader(conn, MaxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("control: read: %w", err)
	}
	var resp Response
	if err := json.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("control: decode response: %w", err)
	}
	if !resp.OK {
		return &CallError{Code: resp.Code, Msg: resp.Error}
	}
	if out != nil && len(resp.Data) > 0 {
		if err := json.Unmarshal(resp.Data, out); err != nil {
			return fmt.Errorf("control: decode data: %w", err)
		}
	}
	return nil
}
