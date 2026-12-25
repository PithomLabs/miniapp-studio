// Command agent-defaults prints a provider's live-model defaults as
// shell assignments (single source of truth for the live task prompts).
// Usage: agent-defaults [provider] (default: openai).
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/PithomLabs/miniapp-studio/runtime/agent"
)

func quote(s string) string {
	out := "'"
	for _, r := range s {
		if r == '\'' {
			out += "'\\''"
		} else {
			out += string(r)
		}
	}
	return out + "'"
}

func main() {
	name := agent.DefaultProvider
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	p, err := agent.ProviderByName(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var names []string
	for _, q := range agent.Providers {
		names = append(names, q.Name)
	}
	fmt.Printf("NAMES=%s\n", quote(strings.Join(names, " ")))
	fmt.Printf("PROVIDER=%s\n", quote(p.Name))
	fmt.Printf("DEFAULT_BASE_URL=%s\n", quote(p.BaseURLDefault))
	fmt.Printf("DEFAULT_MODEL=%s\n", quote(p.ModelDefault))
}
