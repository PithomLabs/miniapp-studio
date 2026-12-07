package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("demo")

// Bare signal: no mode, no expiry disposition (both required).
var _ = miniapp.NewSignal[string]("wake")
