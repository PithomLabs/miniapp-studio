module fixture.local/fail-manifest-deny-t1-composition

go 1.24

require (
	github.com/PithomLabs/miniapp-studio/kernel v0.0.0
	github.com/PithomLabs/miniapp-studio/t1 v0.0.0
)

replace github.com/PithomLabs/miniapp-studio/kernel => ./.stubs/kernel

replace github.com/PithomLabs/miniapp-studio/t1 => ./.stubs/t1
