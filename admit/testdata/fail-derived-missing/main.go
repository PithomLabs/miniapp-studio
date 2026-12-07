package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Query[In, string](app, "lead.get",
	miniapp.Spec[In]{Permission: "lead.read"},
	miniapp.Unkeyed(),
	func(ctx miniapp.Reader, q In) (string, error) { return q.ID, nil },
)

var _ = miniapp.Command[In, string](app, "estimate.create",
	miniapp.Spec[In]{
		Permission: "estimate.create",
		LogicalKey: func(in In) string { return "estimate:" + in.ID },
	},
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil },
)
