// Live `studio app` verb: preflight (Prompt46). Application-aware
// dependency verification before expensive generation and development:
// model, connector, workspace, and runtime readiness as
// machine-readable rows. Additive contract: new verb, new doc type,
// no envelope changes.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/PithomLabs/miniapp-studio/control"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/models"
	"github.com/PithomLabs/miniapp-studio/preflight"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// PreflightDoc is the JSON read shape for `preflight`.
type PreflightDoc struct {
	App    string            `json:"app"`
	Ready  bool              `json:"ready"`
	Checks []preflight.Check `json:"checks"`
}

// newConnectorLister builds the live Connectors client when a Fly token
// is provisioned, else nil (connector checks report unverified, never
// fail). A nil client performs no live calls, so owner-gating is
// inherent: a token exists only if the owner provisioned it.
var newConnectorLister = func() preflight.ConnectorLister {
	path, err := secrets.StudioRegistry().Load("STUDIO_SPRITES_TOKEN_FILE", secrets.LoadOpts{})
	if err != nil || path == "" {
		return nil
	}
	raw, _, err := secrets.ReadSecureFile(path, secrets.MaxValueBytes)
	if err != nil {
		return nil
	}
	if strings.TrimSpace(string(raw)) == "" {
		return nil
	}
	return fly.NewConnectorClient(strings.TrimSpace(string(raw)), "")
}

func appPreflight(_ appVerb, args []string, out io.Writer) error {
	var appID, root, owner, model, dotenvPath, provider, connection, endpoints, scopes, target string
	var delegate bool
	var socketPath, tokenFile string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&owner, "owner", "", "tenant anchor")
		fs.StringVar(&model, "model", "", "model id (default: STUDIO_DEFAULT_MODEL or openrouter/free)")
		fs.StringVar(&dotenvPath, "dotenv", "", "dotenv file with config values")
		fs.StringVar(&provider, "provider", "", "required connector provider (empty: no connector needed)")
		fs.StringVar(&connection, "connection", "", "required connection id (empty: any match)")
		fs.StringVar(&endpoints, "endpoints", "", "required endpoint prefixes, comma-separated")
		fs.StringVar(&scopes, "scopes", "", "required provider scopes, comma-separated")
		fs.StringVar(&target, "target", "local", "runtime target: local|sprite|machine|hybrid")
		fs.BoolVar(&delegate, "delegate", false, "verify privileged checks via the control plane")
		fs.StringVar(&socketPath, "control-socket", "", "control socket (default "+DefaultControlSocket+")")
		fs.StringVar(&tokenFile, "operator-token-file", "", "delegation token file (default ~/.config/miniapp-studio/operator-token.txt)")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" {
		return failApp(out, format, "", AppErrUsage, "verb preflight: --app-id is required", NextFixUsage, AppExitUsage)
	}
	dotenv, err := loadDotenvOpt(dotenvPath)
	if err != nil {
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb preflight: %v", err), NextFixUsage, AppExitUsage)
	}
	req := preflight.Request{
		AppID: appID, Dir: root, Model: model, Owner: owner,
		Provider: provider, ConnectionID: connection,
		Endpoints: splitCSV(endpoints), Scopes: splitCSV(scopes),
		Target: target,
	}
	checks := preflight.Run(context.Background(), req, dotenv, preflight.Deps{
		Secrets:      secrets.StudioRegistry(),
		ResolveModel: models.Resolve,
		Connectors:   newConnectorLister(),
	})
	if delegate {
		checks = applyDelegatedChecks(checks, req, socketPath, tokenFile)
	}
	doc := PreflightDoc{App: appID, Ready: preflight.AllReady(checks), Checks: checks}
	if err := renderPreflight(out, format, doc); err != nil {
		return err
	}
	if !doc.Ready {
		return &silentExit{Code: AppExitError}
	}
	return &silentExit{Code: AppExitOK}
}

// applyDelegatedChecks replaces the privilege-requiring rows (connector
// section, model credentials) with control-plane verdicts. Transport or
// auth failures become honest unverified rows, never silent fallbacks
// and never local fabrications.
func applyDelegatedChecks(local []preflight.Check, req preflight.Request, socketPath, tokenFile string) []preflight.Check {
	if tokenFile == "" {
		tokenFile = DefaultOperatorTokenFile()
	}
	token, err := readOperatorToken(tokenFile)
	if err != nil {
		return appendDelegatedError(local, req.Provider, err.Error())
	}
	client := dialControl(socketPath)
	keep := local[:0]
	for _, c := range local {
		if c.Kind == "connector" || c.Dependency == "model.credentials" {
			continue
		}
		keep = append(keep, c)
	}
	out := keep
	if req.Provider != "" {
		var conn []preflight.Check
		if err := client.Call(control.OpConnectorCheck, token, control.ConnectorCheckPayload{
			Provider: req.Provider, ConnectionID: req.ConnectionID, Owner: req.Owner,
			Endpoints: req.Endpoints, Scopes: req.Scopes,
		}, &conn); err != nil {
			out = append(out, preflight.Check{
				Dependency: "connector:" + req.Provider + ".delegated", Kind: "connector",
				Status: preflight.StatusUnverified,
				Detail: fmt.Sprintf("control plane unreachable: %v", err),
				Remediation: "confirm the Studio service is running and the " +
					"operator token is current, then re-run preflight",
			})
		} else {
			out = append(out, conn...)
		}
	}
	var entries []control.ReadinessEntry
	if err := client.Call(control.OpReadiness, token, nil, &entries); err != nil {
		out = append(out, preflight.Check{
			Dependency: "model.credentials", Kind: "model",
			Status: preflight.StatusUnverified,
			Detail: fmt.Sprintf("control plane unreachable: %v", err),
			Remediation: "confirm the Studio service is running and the " +
				"operator token is current, then re-run preflight",
		})
		return out
	}
	out = append(out, readinessToCredentialRow(entries))
	return out
}

// appendDelegatedError marks every delegated row unverified when the
// delegation credential itself is unusable. Local rows stay as observed.
func appendDelegatedError(local []preflight.Check, provider, cause string) []preflight.Check {
	out := local[:0]
	for _, c := range local {
		if c.Kind == "connector" || c.Dependency == "model.credentials" {
			continue
		}
		out = append(out, c)
	}
	if provider != "" {
		out = append(out, preflight.Check{
			Dependency: "connector:" + provider + ".delegated", Kind: "connector",
			Status: preflight.StatusUnverified,
			Detail: "delegation unavailable: " + cause,
			Remediation: "provision the operator token file (owner: studio " +
				"config token-issue), then re-run preflight",
		})
	}
	out = append(out, preflight.Check{
		Dependency: "model.credentials", Kind: "model",
		Status: preflight.StatusUnverified,
		Detail: "delegation unavailable: " + cause,
		Remediation: "provision the operator token file (owner: studio " +
			"config token-issue), then re-run preflight",
	})
	return out
}

// readinessToCredentialRow maps the service's secret inventory to the
// model.credentials verdict. Only OPENROUTER_API_KEY matters to the
// CLI consumer today; anything else stays server-side knowledge.
func readinessToCredentialRow(entries []control.ReadinessEntry) preflight.Check {
	for _, e := range entries {
		if e.Name != "OPENROUTER_API_KEY" {
			continue
		}
		if e.Configured {
			return preflight.Check{
				Dependency: "model.credentials", Kind: "model",
				Status:      preflight.StatusReady,
				Detail:      fmt.Sprintf("credential provisioned service-side (via %s; value never shown)", e.Provenance),
				Remediation: "",
			}
		}
		problem := e.Problem
		if problem == "" {
			problem = "not configured"
		}
		return preflight.Check{
			Dependency: "model.credentials", Kind: "model",
			Status: preflight.StatusMissing,
			Detail: "service reports model credential " + problem,
			Remediation: "owner: provision OPENROUTER_API_KEY in service-owned " +
				"storage (provisioning runbook §B), then re-run preflight",
		}
	}
	return preflight.Check{
		Dependency: "model.credentials", Kind: "model",
		Status:      preflight.StatusUnverified,
		Detail:      "service inventory omits the model credential",
		Remediation: "owner: check service registry version, then re-run preflight",
	}
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func renderPreflight(out io.Writer, format string, doc PreflightDoc) error {
	if format == "json" {
		raw, _ := json.MarshalIndent(doc, "", "  ")
		fmt.Fprintln(out, string(raw))
		return nil
	}
	for _, c := range doc.Checks {
		fmt.Fprintf(out, "%-24s %s\n", c.Dependency, c.Status)
		fmt.Fprintf(out, "  detail: %s\n", c.Detail)
		if c.Remediation != "" {
			fmt.Fprintf(out, "  next: %s\n", c.Remediation)
		}
	}
	if doc.Ready {
		fmt.Fprintln(out, "preflight: ready")
	} else {
		fmt.Fprintln(out, "preflight: not ready (see rows above)")
	}
	return nil
}
