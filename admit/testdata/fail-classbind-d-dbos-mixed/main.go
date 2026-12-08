package main

import (
	"github.com/PithomLabs/miniapp-studio/t1/durable"
	dbos "github.com/dbos-inc/dbos-transact-golang/dbos"
)

// Mixed runtimes: DBOS markers and durable markers in one workflow's
// files are competing authoritative substrates (must fail
// substrate/dual, not silently pick one).
var _ = dbos.Version
var _ = durable.MaxIDLen
