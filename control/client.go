package control

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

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
	if _, err := conn.Write(encoded); err != nil {
		return fmt.Errorf("control: write: %w", err)
	}
	// Half-close the write side so the server sees EOF on its bounded
	// read; UnixConn supports it.
	if uc, ok := conn.(*net.UnixConn); ok {
		_ = uc.CloseWrite()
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
		return fmt.Errorf("control: %s", resp.Error)
	}
	if out != nil && len(resp.Data) > 0 {
		if err := json.Unmarshal(resp.Data, out); err != nil {
			return fmt.Errorf("control: decode data: %w", err)
		}
	}
	return nil
}
