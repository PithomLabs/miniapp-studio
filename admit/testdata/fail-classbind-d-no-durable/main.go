package main

// remind runs the invoice-reminder workflow without any durable
// runtime markers: no durable import, so the D+pgnative declaration
// has no runtime behind it (must fail class/runtime-mismatch).
func remind() string {
	return "sent"
}

var _ = remind
