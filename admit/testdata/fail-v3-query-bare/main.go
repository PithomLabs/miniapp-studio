package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Query[In, string](app, "lead.search",
	miniapp.Spec[In]{Permission: "lead.read"},
	func(ctx miniapp.Reader, q In) (string, error) { return q.ID, nil },
)
