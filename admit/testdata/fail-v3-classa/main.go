package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Command[In, string](app, "estimate.create",
	miniapp.Spec[In]{
		Permission: "estimate.create",
		LogicalKey: func(in In) string { return "estimate:" + in.ID },
		Uses:       []miniapp.CapabilityRef{mailer},
	},
	func(ctx miniapp.Writer, in In) (string, error) {
		_, err := miniapp.Effect(ctx, miniapp.Site("send"), mailer, in)
		if err != nil {
			return "", err
		}
		return in.ID, nil
	},
)
