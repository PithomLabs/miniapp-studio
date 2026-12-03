package main

import "math/rand"

func f() {
	r := rand.New(rand.NewSource(9))
	_ = r.Intn(3)
}
