package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Command(app)
