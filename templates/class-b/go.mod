module example.local/miniapp-demo-b

go 1.24

require github.com/PithomLabs/miniapp-studio/sdk v0.0.0

// Local-first: point at your Studio checkout. A future
// `studio miniapp scaffold` command writes this line.
replace github.com/PithomLabs/miniapp-studio/sdk => REPLACE_WITH_STUDIO_CHECKOUT/sdk
