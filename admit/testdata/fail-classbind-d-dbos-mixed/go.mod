module fixture.local/fail-classbind-d-dbos-mixed

go 1.27.3

require github.com/PithomLabs/miniapp-studio v0.0.0
require github.com/dbos-inc/dbos-transact-golang v0.0.0

replace github.com/PithomLabs/miniapp-studio => ./.stubs/studio

replace github.com/dbos-inc/dbos-transact-golang => ./.stubs/dbos

require github.com/PithomLabs/miniapp-studio/t1 v0.0.0

replace github.com/PithomLabs/miniapp-studio/t1 => ./.stubs/t1
