module fixture.local/fail-inside-root-t1-provenance

go 1.24

require (
	github.com/PithomLabs/miniapp-studio/kernel v0.0.0
	github.com/PithomLabs/miniapp-studio/t1 v0.0.0
)

replace github.com/PithomLabs/miniapp-studio/kernel => ./trusted/kernel

replace github.com/PithomLabs/miniapp-studio/t1 => ./trusted/writable/fake-t1
