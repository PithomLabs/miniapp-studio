package main

import "github.com/PithomLabs/miniapp-studio/kernel/minirun"

func handle(b *minirun.Bundle) string {
	_ = b
	return minirun.MethodPost
}
