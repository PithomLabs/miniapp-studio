module fixture.local/fail-fake-kernel-only

go 1.24

require github.com/PithomLabs/miniapp-studio/kernel v0.0.0

replace github.com/PithomLabs/miniapp-studio/kernel => ./trusted/writable/fake-kernel
