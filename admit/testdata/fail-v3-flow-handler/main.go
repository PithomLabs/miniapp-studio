package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var handler = func(ctx miniapp.Run, in In) (string, error) { return in.ID, nil }

var _ = miniapp.Flow[In, string](app, "estimate.approve",
	miniapp.Spec[In]{
		Permission: "estimate.approve",
		LogicalKey: func(in In) string { return "estimate:" + in.ID },
		Version:    1,
	},
	handler,
)
