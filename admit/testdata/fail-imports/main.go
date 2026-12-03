package main

import (
	"fmt"

	"github.com/PithomLabs/miniapp-studio/orch" // admit:allow reachability probe only, no calls
	"github.com/PithomLabs/miniapp-studio/store"
)

func main() { fmt.Println(store.Version, orch.Version) }
