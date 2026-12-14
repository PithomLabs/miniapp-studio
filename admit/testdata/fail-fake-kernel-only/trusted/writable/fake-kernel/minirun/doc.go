// Package minirun CLAIMS the canonical Kernel path while living at
// trusted/writable/fake-kernel: it reaches a denied Kernel handle.
package minirun

import "github.com/PithomLabs/miniapp-studio/kernel/receipts"

func Run() { receipts.Mutate() }
