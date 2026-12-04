// Package durable is a fixture-only module-resolution stub.
// Fixtures import the REAL studio-durable path for marker detection, but
// fixtures never compile: this stub exists solely so `go list` resolves
// the import offline without dragging the application graph. It must stay
// import-free; behavior always comes from the real package. Hidden in a
// dot-dir so fixture scanners never see it; replace targets must stay
// inside the fixture (Digest rejects outside replaces).
package durable
