package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Command[In, string](app, "estimate.create",
	miniapp.Spec[In]{Permission: "estimate.create"},
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil },
)
