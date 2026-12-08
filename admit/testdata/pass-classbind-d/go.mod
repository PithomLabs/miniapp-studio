module fixture.local/pass-classbind-d

go 1.27.3

require github.com/PithomLabs/miniapp-studio v0.0.0

replace github.com/PithomLabs/miniapp-studio => ./.stubs/studio

require github.com/PithomLabs/miniapp-studio/t1 v0.0.0

replace github.com/PithomLabs/miniapp-studio/t1 => ./.stubs/t1
