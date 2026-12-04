package main

import _ "github.com/PithomLabs/miniapp-studio/durable" // marker import for the declared D+pgnative substrate (fixture purpose is orthogonal; never compiled)
import "math/rand"

func f() {
	r := rand.New(rand.NewSource(9))
	_ = r.Intn(3)
}
