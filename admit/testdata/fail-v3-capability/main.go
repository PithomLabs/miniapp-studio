package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Job(app, "followup.send",
	miniapp.Spec[In]{
		Permission: "followup.execute",
		LogicalKey: func(in In) string { return in.ID },
		Uses:       []miniapp.CapabilityRef{ghost},
		Version:    1,
	},
	func(ctx miniapp.Task, in In) error { return nil },
)
