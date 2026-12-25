package voice

import (
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
)

// Voice SDKs stay confined: only this package may import the Deepgram
// or ElevenLabs SDKs anywhere in the runtime module.
func TestVoiceSDKImportsConfined(t *testing.T) {
	_, file, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	modDir := filepath.Dir(filepath.Dir(file))
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain required for the voice-boundary gate")
	}
	for _, field := range []string{"Imports", "TestImports"} {
		cmd := exec.Command(goBin, "list", "-f",
			"{{.ImportPath}} <- {{join ."+field+" \" \"}}", "./...")
		cmd.Dir = modDir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list %s: %v", field, err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			parts := strings.SplitN(line, " <- ", 2)
			if len(parts) != 2 {
				continue
			}
			pkg, imports := parts[0], parts[1]
			if !strings.Contains(imports, "deepgram/deepgram-go-sdk") &&
				!strings.Contains(imports, "elevenlabs/elevenlabs-go") {
				continue
			}
			if !strings.HasSuffix(pkg, "/runtime/voice") {
				t.Errorf("voice sdk import outside voice package: %s (%s)", pkg, field)
			}
		}
	}
}
