// Package wizard is the OPS conversational front end for miniapp
// creation (S4). It turns plain-English business intent into a
// validated MiniappSpec through the generator, asking one question
// at a time, and persists a local workspace.
//
// Capability-only by construction: everything shown to the user
// renders from spec.BusinessView, which cannot name a primitive.
// Primitives, execution classes, and technical contracts surface
// only in DEV/agent mode (later phases), never here.
package wizard

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/PithomLabs/miniapp-studio/agentenv"
	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/gateway"
	"github.com/PithomLabs/miniapp-studio/generate"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// MaxClarifyRounds bounds the clarification loop: 1 initial attempt
// plus this many regenerations. The wizard never loops forever.
const MaxClarifyRounds = 3

var rxAppDir = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Config drives one wizard run.
type Config struct {
	Agent       generate.Agent // builder lane (fake in tests, local agent live)
	Interactive bool           // false = headless: no reads, ambiguity errors
	Intent      string         // preset intent (headless, or skips the first ask)
	AppID       string         // declared app id
	Owner       string         // tenant anchor
	Model       string         // pinned model id
	WorkRoot    string         // workspace parent dir; <root>/<appid>/ is created
	BuildID     string         // generation build id
}

// Outcome is a completed wizard run.
type Outcome struct {
	Spec       *spec.MiniappSpec
	Digest     string
	Dir        string
	Rounds     int // generation attempts used
	PromptHash string
}

// NeedsInputError asks the caller for clarification (headless mode only;
// interactive mode asks the user directly).
type NeedsInputError struct{ Question string }

func (e *NeedsInputError) Error() string { return "needs input: " + e.Question }

// Run executes the wizard conversation.
func Run(ctx context.Context, in io.Reader, out io.Writer, cfg Config) (*Outcome, error) {
	if cfg.Agent == nil {
		return nil, fmt.Errorf("wizard: agent is required")
	}
	if cfg.AppID == "" || cfg.Owner == "" || cfg.Model == "" || cfg.BuildID == "" || cfg.WorkRoot == "" {
		return nil, fmt.Errorf("wizard: appID, owner, model, buildID, and workRoot are required")
	}
	rd := bufio.NewReader(in)
	intent := strings.TrimSpace(cfg.Intent)
	if intent == "" {
		if !cfg.Interactive {
			return nil, fmt.Errorf("wizard: headless run needs preset intent")
		}
		fmt.Fprintln(out, "What would you like to automate?")
		fmt.Fprintln(out, "(Describe the outcome in plain English, end with a blank line.)")
		var err error
		intent, err = readMultiline(rd, generate.MaxIntentBytes)
		if err != nil {
			return nil, fmt.Errorf("wizard: %w", err)
		}
	}
	var res *generate.Result
	rounds := 0
	for rounds = 1; ; rounds++ {
		var gerr error
		res, gerr = generate.Generate(ctx, cfg.Agent, generate.Request{
			Intent: intent, AppID: cfg.AppID, Owner: cfg.Owner,
			Model: cfg.Model, BuildID: fmt.Sprintf("%s-r%d", cfg.BuildID, rounds),
			WorkDir: cfg.WorkRoot,
		})
		var amb *generate.GenerateError
		if gerr == nil {
			break
		}
		if errors.As(gerr, &amb) && amb.Code == generate.ErrAmbiguous && rounds <= MaxClarifyRounds {
			if !cfg.Interactive {
				return nil, &NeedsInputError{Question: amb.Question}
			}
			fmt.Fprintln(out, "I need to clarify something:")
			fmt.Fprintln(out, spec.SanitizeLine(amb.Question))
			ans, err := readLine(rd, 4096)
			if err != nil {
				return nil, fmt.Errorf("wizard: %w", err)
			}
			intent += "\nClarification: " + amb.Question + " / " + ans
			if len(intent) > generate.MaxIntentBytes {
				return nil, fmt.Errorf("wizard: intent exceeds size bound after clarification")
			}
			continue
		}
		return nil, fmt.Errorf("wizard: generation failed: %w", gerr)
	}
	// Confirm the proposed capabilities before writing anything.
	if cfg.Interactive {
		renderView(out, spec.BusinessViewOf(res.Spec))
		for {
			fmt.Fprintln(out, "Does this look right? [yes/no]")
			ans, err := readLine(rd, 16)
			if err != nil {
				return nil, fmt.Errorf("wizard: %w", err)
			}
			switch strings.ToLower(strings.TrimSpace(ans)) {
			case "yes", "y":
				goto confirmed
			case "no", "n":
				if rounds > MaxClarifyRounds {
					return nil, fmt.Errorf("wizard: clarification budget exhausted")
				}
				fmt.Fprintln(out, "What should change?")
				rev, err := readLine(rd, 4096)
				if err != nil {
					return nil, fmt.Errorf("wizard: %w", err)
				}
				intent += "\nRevision: " + rev
				rounds++
				res2, gerr := generate.Generate(ctx, cfg.Agent, generate.Request{
					Intent: intent, AppID: cfg.AppID, Owner: cfg.Owner,
					Model: cfg.Model, BuildID: fmt.Sprintf("%s-r%d", cfg.BuildID, rounds),
					WorkDir: cfg.WorkRoot,
				})
				if gerr != nil {
					return nil, fmt.Errorf("wizard: regeneration failed: %w", gerr)
				}
				res = res2
				renderView(out, spec.BusinessViewOf(res.Spec))
			default:
				fmt.Fprintln(out, "Please answer yes or no.")
			}
		}
	}
confirmed:
	dir, err := writeWorkspace(cfg.WorkRoot, cfg.AppID, intent, res.Spec)
	if err != nil {
		return nil, err
	}
	if cfg.Interactive {
		fmt.Fprintf(out, "Workspace ready at %s\n", dir)
		fmt.Fprintln(out, "Next: studio app validate "+cfg.AppID)
	}
	return &Outcome{Spec: res.Spec, Digest: res.Digest, Dir: dir, Rounds: rounds, PromptHash: res.PromptHash}, nil
}

// renderView presents business capabilities in plain language. It takes
// only a BusinessView, so primitive identifiers are unnameable here.
func renderView(out io.Writer, v spec.BusinessView) {
	fmt.Fprintln(out, "Your assistant has been designed.")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "It will:")
	for i, c := range v.Capabilities {
		fmt.Fprintf(out, "  %d. %s\n", i+1, spec.SanitizeLine(c.Title))
		if c.Description != "" {
			fmt.Fprintf(out, "     %s\n", spec.SanitizeText(c.Description))
		}
	}
}

func readLine(rd *bufio.Reader, max int) (string, error) {
	line, err := rd.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("input ended unexpectedly")
	}
	line = strings.TrimRight(line, "\r\n")
	if len(line) > max {
		return "", fmt.Errorf("input line exceeds %d bytes", max)
	}
	if strings.TrimSpace(line) == "" {
		return "", fmt.Errorf("empty answer is not useful; please describe the outcome")
	}
	return strings.TrimSpace(line), nil
}

func readMultiline(rd *bufio.Reader, max int) (string, error) {
	var lines []string
	total := 0
	for {
		line, err := rd.ReadString('\n')
		if err != nil && len(line) == 0 {
			if len(lines) == 0 {
				return "", fmt.Errorf("input ended unexpectedly")
			}
			break
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" {
			break
		}
		total += len(line) + 1
		if total > max {
			return "", fmt.Errorf("intent exceeds %d bytes", max)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("empty answer is not useful; please describe the outcome")
	}
	return strings.Join(lines, "\n"), nil
}

// writeWorkspace persists intent + validated spec. Fail-closed: the app
// id is a strict slug, the directory must not exist, files are 0600.
// CheckAppID validates a workspace name without touching disk.
func CheckAppID(appID string) error {
	if !rxAppDir.MatchString(appID) {
		return fmt.Errorf("wizard: app id %q is not a valid workspace name", appID)
	}
	return nil
}

// workspaceDir validates the app id and resolves the workspace path,
// refusing existing directories. The strict slug charset plus Clean
// keeps the result under root (no traversal possible).
func workspaceDir(root, appID string) (string, error) {
	if err := CheckAppID(appID); err != nil {
		return "", err
	}
	clean := filepath.Clean(root)
	dir := filepath.Join(clean, appID)
	if dir != clean && !strings.HasPrefix(dir, clean+string(filepath.Separator)) {
		return "", fmt.Errorf("wizard: workspace escapes root")
	}
	if _, err := os.Lstat(dir); err == nil {
		return "", fmt.Errorf("wizard: workspace %q already exists (delete it explicitly to start over)", dir)
	}
	return dir, nil
}

func writeWorkspace(root, appID, intent string, s *spec.MiniappSpec) (string, error) {
	dir, err := workspaceDir(root, appID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("wizard: create workspace: %w", err)
	}
	if err := approve.RecordOwner(dir); err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", fmt.Errorf("wizard: encode spec: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "intent.md"), []byte(intent+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("wizard: write intent: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), append(raw, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("wizard: write spec: %w", err)
	}
	return dir, nil
}

// Scaffold creates an empty workspace: directory plus an intent.md
// template. No agent runs; generation happens under `new`.
func Scaffold(root, appID string) (string, error) {
	dir, err := workspaceDir(root, appID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("wizard: create workspace: %w", err)
	}
	if err := approve.RecordOwner(dir); err != nil {
		return "", err
	}
	template := "# Intent: " + appID + "\n\nDescribe the outcome in plain English:\n\n- What repetitive task should the assistant do?\n- Which folders or services does it involve?\n- What must it never do without asking?\n"
	if err := os.WriteFile(filepath.Join(dir, "intent.md"), []byte(template), 0o600); err != nil {
		return "", fmt.Errorf("wizard: write intent template: %w", err)
	}
	return dir, nil
}

// NewLocalAgent builds a same-user builder agent for local wizard runs.
// Production privilege separation stays the gateway service's job.
// The supervisor identity is configured explicitly for the invoking
// operator (AllowSameUID is a documented single-user acknowledgment,
// not a bypassed check): Start refuses to run without it, and this
// constructor is the only way the CLI obtains a live agent. Live use
// is owner-gated; tests substitute fakes or script doubles.
func NewLocalAgent(stateDir string) (*gateway.OpenCodeAdapter, error) {
	bin, err := exec.LookPath(gateway.OpenCodeBinary)
	if err != nil {
		return nil, fmt.Errorf("wizard: opencode binary not on PATH (install OpenCode for live generation)")
	}
	sessions, err := gateway.NewSessionManager(stateDir + "/sessions")
	if err != nil {
		return nil, fmt.Errorf("wizard: sessions: %w", err)
	}
	sup := gateway.NewSupervisor()
	sup.Agent = localOperatorIdentity()
	// Same-UID local spawn: the operator's own PATH/HOME are already
	// the child's; copied by explicit name, never inherited wholesale.
	sup.BaseEnv = agentenv.BaseFromProcess()
	return &gateway.OpenCodeAdapter{
		Runner:   sup,
		Sessions: sessions,
		BinPath:  bin,
	}, nil
}

// localOperatorIdentity binds the supervisor to the invoking user.
// Same-UID spawns keep the caller's groups (setgroups is meaningless
// without a user change), so group resolution is best-effort with the
// primary gid as fallback; the inbox-gid check still passes because
// IOGID equals the primary gid by construction.
func localOperatorIdentity() gateway.AgentCredential {
	euid := uint32(os.Geteuid())
	egid := uint32(os.Getegid())
	groups := []uint32{egid}
	if u, err := user.Current(); err == nil {
		if ids, err := u.GroupIds(); err == nil {
			var parsed []uint32
			for _, gs := range ids {
				if n, err := strconv.Atoi(strings.TrimSpace(gs)); err == nil && n >= 0 {
					parsed = append(parsed, uint32(n))
				}
			}
			if len(parsed) > 0 {
				groups = parsed
			}
		}
	}
	return gateway.AgentCredential{
		UID: euid, GID: egid, Groups: groups, IOGID: egid,
		Set: true, AllowSameUID: true,
	}
}
