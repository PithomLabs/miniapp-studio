// Package durable is the GENUINE T1 at the canonical root: it uses only the
// approved composition edge.
package durable

import "github.com/PithomLabs/miniapp-studio/kernel/receipts"

func Wrap() { receipts.Mutate() }
