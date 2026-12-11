package main

import . "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }

var app = New("demo")

var _ = Query[In, string](app, "lead.get",
	Spec[In]{Permission: "lead.read"},
	Unkeyed(),
	func(ctx Reader, q In) (string, error) { return q.ID, nil },
)
