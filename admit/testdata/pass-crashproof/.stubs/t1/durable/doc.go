// Package durable is a fixture-only module-resolution stub.
// Mirrors the .stubs/studio convention for the relocated T1 module:
// fixtures import the REAL miniapp-studio/t1 path for marker detection but
// never compile; this stub exists solely so `go list` resolves the
// import offline. Must stay import-free; replace targets must stay
// inside the fixture.
package durable
