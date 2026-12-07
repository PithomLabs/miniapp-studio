package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Batch(app, "contacts.import",
	miniapp.Spec[In]{
		Permission: "contacts.import",
		LogicalKey: func(in In) string { return in.ID },
		Version:    1,
	},
	func(ctx miniapp.Item, in In) error { return nil },
)
