package main

import _ "github.com/PithomLabs/miniapp-studio/durable" // marker import for the declared D+pgnative substrate (fixture purpose is orthogonal; never compiled)
import . "math/rand"

func f() {
	_ = Intn(3)
}
