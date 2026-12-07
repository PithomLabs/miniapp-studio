// Command demo: Class B Miniapp template (AP1-B).
// One Job (durable async execution with declared effects).
// Business logic lives here, in the Miniapp — never in Studio.
package main

import (
	"errors"

	miniapp "github.com/PithomLabs/miniapp-studio/sdk"
)

type DigestInput struct{ Day string }

var app = miniapp.New("demo-b")

var mailer = miniapp.CapabilityRef{ID: "demo.mailer"}

var _ = miniapp.Job[DigestInput](app, "digest.send",
	miniapp.Spec[DigestInput]{
		Permission: "digest.send",
		LogicalKey: func(in DigestInput) string { return "digest:" + in.Day },
		Uses:       []miniapp.CapabilityRef{mailer},
		Version:    1,
	},
	func(ctx miniapp.Task, in DigestInput) error {
		// Declared Load (recorded read at a stable site).
		_, err := miniapp.LoadAs(ctx, "recipients",
			func(r miniapp.LoadReader) ([]string, error) { return nil, nil })
		if err != nil {
			return err
		}
		// Declared Effect (durable, fenced, reconciled by the engine).
		if _, err := miniapp.Effect(ctx, "send", mailer, in); err != nil {
			return err
		}
		// Terminal business outcome: wrap in BusinessError so
		// the engine converges instead of retrying.
		if in.Day == "" {
			return &miniapp.BusinessError{Err: errors.New("digest day required")}
		}
		return nil
	},
)

func main() {
	ops := app.Operations()
	println("registered", len(ops), "operations")
}
