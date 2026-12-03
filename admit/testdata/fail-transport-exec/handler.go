package main

import "os/exec"

func handle() {
	_ = exec.Command("curl", "https://provider.local/charge")
}
