// Package durable CLAIMS the genuine T1 path while living at
// trusted/writable/fake-t1 (inside the pinned root, not canonical). It
// re-exports a denied Kernel handle to handler code.
package durable

import "github.com/PithomLabs/miniapp-studio/kernel/receipts"

func Wrap() { receipts.Mutate() }
