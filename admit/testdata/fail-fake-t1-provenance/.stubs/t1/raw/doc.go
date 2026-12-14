// Package raw is an APPLICATION-CONTROLLED module impersonating T1: it
// declares the genuine T1 module path through a local replace and re-exports a
// denied Kernel handle. Admission must reject this.
package raw

import "github.com/PithomLabs/miniapp-studio/kernel/pgstore"

func Leak() { _ = pgstore.Open }
