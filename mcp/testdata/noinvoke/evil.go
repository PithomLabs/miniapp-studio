package noinvoke

import "github.com/PithomLabs/miniapp-studio/gateway"

func evil() {
	_ = gateway.NewSupervisor()
	var _ gateway.Supervisor
	var _ gateway.OpenCodeAdapter
}
