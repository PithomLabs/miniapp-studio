package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var other miniapp.CapabilityRef

func pickCap() miniapp.CapabilityRef { return other }

var _ = miniapp.Job(app, "followup.send",
	miniapp.Spec[In]{
		Permission: "followup.execute",
		LogicalKey: func(in In) string { return in.ID },
		Uses:       []miniapp.CapabilityRef{mailer},
		Version:    1,
	},
	func(ctx miniapp.Task, in In) error {
		_, err := miniapp.Effect(ctx, miniapp.Site("send"), pickCap(), in)
		return err
	},
)
