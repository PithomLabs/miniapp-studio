// Package durable mirrors the real T1→Kernel framework composition
// (t1/durable imports kernel/receipts) so the transitive classifier is
// tested against an actual go list edge, not a mocked path helper.
package durable

import _ "github.com/PithomLabs/miniapp-studio/kernel/receipts"
