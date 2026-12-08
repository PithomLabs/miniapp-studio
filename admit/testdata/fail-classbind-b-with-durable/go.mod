module fixture.local/fail-classbind-b-with-durable

go 1.27.3

require github.com/PithomLabs/miniapp-studio/kernel v0.0.0
require github.com/PithomLabs/miniapp-studio v0.0.0
require github.com/riverqueue/river v0.0.0

replace github.com/PithomLabs/miniapp-studio/kernel => ./.stubs/kernel

replace github.com/PithomLabs/miniapp-studio => ./.stubs/studio

replace github.com/riverqueue/river => ./.stubs/river

require github.com/PithomLabs/miniapp-studio/t1 v0.0.0

replace github.com/PithomLabs/miniapp-studio/t1 => ./.stubs/t1
