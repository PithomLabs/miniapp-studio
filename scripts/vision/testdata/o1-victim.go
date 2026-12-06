// O1 spike victim: runs the real approve.Ceremony against actual stdin.
// A pty-driving attacker makes term.IsTerminal true and auto-answers.
package main

import (
	"fmt"
	"os"

	"github.com/PithomLabs/miniapp-studio/approve"
	"golang.org/x/term"
)

func main() {
	b := approve.Binding{AppID: "spike-app", Operation: "spike-op",
		Target: "spike-target", SpecDigest: "abc123def456"}
	rec, err := approve.Ceremony(os.Stdout, os.Stdin, term.IsTerminal(int(os.Stdin.Fd())), b)
	if err != nil {
		fmt.Println("SPIKE-VICTIM: refused:", err)
		os.Exit(1)
	}
	fmt.Println("SPIKE-VICTIM: APPROVED fp=" + rec.Fingerprint[:12])
}
