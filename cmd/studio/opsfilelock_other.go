//go:build !unix

package main

import (
	"fmt"
	"runtime"
)

// lockOperatorsFile refuses on platforms without flock: an in-process
// mutex would silently fail to serialize concurrent provisions, so the
// upsert fails closed instead (execution guardrail: ineffective locks
// are worse than refused operations).
func lockOperatorsFile(path string) (func(), error) {
	return nil, fmt.Errorf("provision: operators upsert requires flock (unsupported platform %s)", runtime.GOOS)
}
