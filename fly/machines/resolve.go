package machines

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DigestSetResolver maps an intent digest (often an image INDEX
// digest) to the set of digests the live API may echo back for
// the same image. Live Fly create resolves an index to the
// platform manifest digest (verified by OD-5, 2026-12-13), so a
// strict equality check on the index digest conflicts on every
// healthy create. The returned set MUST always contain the
// intent digest itself; callers enforce that invariant.
type DigestSetResolver func(ctx context.Context, imageURI, intentDigest string) []string

// ResolveDigestSet is the production resolver: fetch the OCI
// index manifest named by intentDigest and return
// {intent, linux/amd64 platform digest}. Best-effort by
// contract: ANY failure (parse, auth, network, no amd64 entry)
// returns {intent} alone — strict legacy behavior, never a
// widened acceptance on insufficient evidence.
func ResolveDigestSet(ctx context.Context, imageURI, intentDigest string) []string {
	set := []string{intentDigest}
	platform, err := resolvePlatformDigest(ctx, imageURI, intentDigest)
	if err != nil || platform == "" || platform == intentDigest {
		return set
	}
	return append(set, platform)
}

func resolvePlatformDigest(ctx context.Context, imageURI, intentDigest string) (string, error) {
	host, repo, err := splitImageRef(imageURI)
	if err != nil {
		return "", err
	}
	authBase, regBase, service := registryEndpoints(host)
	return resolvePlatformDigestEndpoints(ctx, authBase, regBase, service, repo, intentDigest)
}

// splitImageRef parses [host/]repo[@digest] into registry host
// and repository path (docker.io official images get library/).
func splitImageRef(imageURI string) (host, repo string, err error) {
	ref := imageURI
	if i := strings.Index(ref, "@"); i >= 0 {
		ref = ref[:i]
	}
	parts := strings.Split(ref, "/")
	if len(parts) > 1 && strings.ContainsAny(parts[0], ".") {
		host, repo = parts[0], strings.Join(parts[1:], "/")
	} else {
		host = "registry-1.docker.io"
		repo = ref
		if len(parts) == 1 {
			repo = "library/" + ref
		}
	}
	if repo == "" {
		return "", "", fmt.Errorf("machines: empty repository in %q", imageURI)
	}
	return host, repo, nil
}

func registryEndpoints(host string) (authBase, regBase, service string) {
	switch host {
	case "registry-1.docker.io", "docker.io":
		return "https://auth.docker.io", "https://registry-1.docker.io", "registry.docker.io"
	default:
		return "https://" + host, "https://" + host, host
	}
}

func resolvePlatformDigestEndpoints(ctx context.Context, authBase, regBase, service, repo, digest string) (string, error) {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	tokURL := authBase + "/token?service=" + service + "&scope=repository:" + repo + ":pull"
	tokReq, err := http.NewRequestWithContext(ctx, http.MethodGet, tokURL, nil)
	if err != nil {
		return "", err
	}
	tokResp, err := httpClient.Do(tokReq)
	if err != nil {
		return "", fmt.Errorf("machines: registry auth: %w", err)
	}
	defer tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("machines: registry auth status %d", tokResp.StatusCode)
	}
	var tok struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(tokResp.Body, 1<<20)).Decode(&tok); err != nil || tok.Token == "" {
		return "", fmt.Errorf("machines: registry auth undecodable")
	}
	get, err := http.NewRequestWithContext(ctx, http.MethodGet, regBase+"/v2/"+repo+"/manifests/"+digest, nil)
	if err != nil {
		return "", err
	}
	get.Header.Set("Authorization", "Bearer "+tok.Token)
	get.Header.Set("Accept", "application/vnd.oci.image.index.v1+json")
	getResp, err := httpClient.Do(get)
	if err != nil {
		return "", fmt.Errorf("machines: manifest get: %w", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("machines: manifest status %d", getResp.StatusCode)
	}
	var idx struct {
		Manifests []struct {
			Digest   string `json:"digest"`
			Platform struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	if err := json.NewDecoder(io.LimitReader(getResp.Body, 1<<20)).Decode(&idx); err != nil {
		return "", fmt.Errorf("machines: index undecodable")
	}
	for _, m := range idx.Manifests {
		if m.Platform.OS == "linux" && m.Platform.Architecture == "amd64" && m.Digest != "" {
			return m.Digest, nil
		}
	}
	return "", fmt.Errorf("machines: no linux/amd64 manifest in index")
}
