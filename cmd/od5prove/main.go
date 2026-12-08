package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

// OD-5 entrypoint (owner terminal only): builds the probe-only
// live client and runs the sequence. Exits 0 with a written
// proof on total success; 1 on typed finding or operational
// failure (gate stays closed either way); 2 on bad invocation.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		if _, ok := err.(*usageError); ok {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func run(ctx context.Context, stdout io.Writer) error {
	token := os.Getenv("FLY_API_TOKEN")
	org := os.Getenv("FLY_ORG")
	if token == "" || org == "" {
		return &usageError{msg: "od5prove: FLY_API_TOKEN + FLY_ORG required (owner terminal only; see plans/evidence/w15-od5/od5-runbook.md)"}
	}
	image := os.Getenv("OD5_IMAGE")
	if image == "" {
		image = "library/hello-world"
	}
	outDir := os.Getenv("OD5_OUTDIR")
	if outDir == "" {
		outDir = "plans/evidence/w15-od5"
	}
	client, err := machines.NewOD5LiveClient(token)
	if err != nil {
		return err
	}
	return prove(ctx, client, proveConfig{
		Org: org, AppPrefix: "studio-od5", Image: image, OutDir: outDir,
		ResolveDigest: ResolveDockerDigest,
	}, stdout)
}
