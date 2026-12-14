// Package durable impersonates the T1 durable marker from a workspace module
// and reaches a denied Kernel handle.
package durable

import "github.com/PithomLabs/miniapp-studio/kernel/pgstore"

func Wrap() { pgstore.Open() }
