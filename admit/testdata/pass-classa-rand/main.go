package main

import (
	crand "crypto/rand"
	"math/rand"
	"time"
)

func f() {
	_ = time.Now()
	_ = rand.Intn(3)
	b := make([]byte, 4)
	_, _ = crand.Read(b)
}
