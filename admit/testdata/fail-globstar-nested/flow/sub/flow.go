package sub

import _ "github.com/PithomLabs/miniapp-studio/durable" // marker import for the declared D+pgnative substrate (fixture purpose is orthogonal; never compiled)
import "time"

func When() time.Time { return time.Now() }
