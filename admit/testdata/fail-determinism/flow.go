package main

import _ "github.com/PithomLabs/miniapp-studio/t1/durable" // marker import for the declared D+pgnative substrate (fixture purpose is orthogonal; never compiled)
import (
	"math/rand"
	"time"
)

func f() {
	_ = time.Now()
	_ = rand.Intn(3)
}
