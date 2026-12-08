// Package boundaryb holds Boundary B acceptance tooling: the committed
// run provisioner test plus the Python harness under phases/, lib/,
// scripts/, and stub/. This file exists so the package builds outside
// test mode.
//
// Lane classification (L1, honest manual): NO automated lane
// executes this package (excluded from dbTestPackages by design;
// hermetic lane pins its skip). Owner-terminal/manual runs only:
// set BOUNDARY_DSN_FILE (owner DSN) + BOUNDARY_DIR (run dir
// holding approle/tokenA/tokenB), then run
// `go test ./e2e/boundary_b/ -run TestProvisionRun -count=1 -v`
// (full procedure in provision_test.go header). File the
// transcript per release; never cite hermetic green as
// boundary acceptance.
package boundaryb
