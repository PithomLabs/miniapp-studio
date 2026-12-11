module fixture.local/fail-v3-site-uses

go 1.24

require github.com/PithomLabs/miniapp-studio/sdk v0.0.0

replace github.com/PithomLabs/miniapp-studio/sdk => ./.stubs/miniapp
