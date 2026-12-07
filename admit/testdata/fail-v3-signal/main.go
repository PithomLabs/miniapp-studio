package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Approval[In, string, string](
	"manager-approval",
	miniapp.RequirePermission("estimate.approve"),
	miniapp.BindTo(func(ctx any, in In) (string, error) { return in.ID, nil }),
)
