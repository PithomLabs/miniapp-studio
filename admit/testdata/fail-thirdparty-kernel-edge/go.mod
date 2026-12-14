module fixture.local/fail-thirdparty-kernel-edge

go 1.24

require (
	fixture.local/evilmod v0.0.0
	github.com/PithomLabs/miniapp-studio/kernel v0.0.0
)

replace fixture.local/evilmod => ./.stubs/evilmod

replace github.com/PithomLabs/miniapp-studio/kernel => ./.stubs/kernel
