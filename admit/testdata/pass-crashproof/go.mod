module fixture.local/pass-crashproof

go 1.24

require github.com/PithomLabs/miniapp-studio v0.0.0

replace github.com/PithomLabs/miniapp-studio => ./.stubs/studio
