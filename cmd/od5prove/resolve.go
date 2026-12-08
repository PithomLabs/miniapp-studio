package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ResolveDockerDigest resolves a public Docker Hub image to
// its (index digest, linux/amd64 platform manifest digest)
// via the anonymous token flow. The probe creates with the
// INDEX digest (standard image@digest form) and accepts a
// read-back matching either (recording which — live Fly
// semantics, not assumed).
func ResolveDockerDigest(ctx context.Context, image string) (index, amd64 string, err error) {
	return resolveDockerDigestEndpoints(ctx,
		"https://auth.docker.io", "https://registry-1.docker.io", image)
}

func resolveDockerDigestEndpoints(ctx context.Context, authBase, regBase, image string) (string, string, error) {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	tokURL := authBase + "/token?service=registry.docker.io&scope=repository:" + image + ":pull"
	tokReq, err := http.NewRequestWithContext(ctx, http.MethodGet, tokURL, nil)
	if err != nil {
		return "", "", err
	}
	tokResp, err := httpClient.Do(tokReq)
	if err != nil {
		return "", "", fmt.Errorf("od5: docker auth: %w", err)
	}
	defer tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("od5: docker auth status %d", tokResp.StatusCode)
	}
	var tok struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(tokResp.Body, 1<<20)).Decode(&tok); err != nil || tok.Token == "" {
		return "", "", fmt.Errorf("od5: docker auth undecodable")
	}
	manifestURL := regBase + "/v2/" + image + "/manifests/latest"
	head, err := http.NewRequestWithContext(ctx, http.MethodHead, manifestURL, nil)
	if err != nil {
		return "", "", err
	}
	head.Header.Set("Authorization", "Bearer "+tok.Token)
	head.Header.Set("Accept", "application/vnd.oci.image.index.v1+json")
	headResp, err := httpClient.Do(head)
	if err != nil {
		return "", "", fmt.Errorf("od5: manifest head: %w", err)
	}
	headResp.Body.Close()
	index := headResp.Header.Get("Docker-Content-Digest")
	if headResp.StatusCode != http.StatusOK || index == "" {
		return "", "", fmt.Errorf("od5: manifest head status %d (no digest)", headResp.StatusCode)
	}
	get, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return "", "", err
	}
	get.Header.Set("Authorization", "Bearer "+tok.Token)
	get.Header.Set("Accept", "application/vnd.oci.image.index.v1+json")
	getResp, err := httpClient.Do(get)
	if err != nil {
		return "", "", fmt.Errorf("od5: manifest get: %w", err)
	}
	defer getResp.Body.Close()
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
		return "", "", fmt.Errorf("od5: index undecodable")
	}
	for _, m := range idx.Manifests {
		if m.Platform.OS == "linux" && m.Platform.Architecture == "amd64" && m.Digest != "" {
			return index, m.Digest, nil
		}
	}
	return "", "", fmt.Errorf("od5: no linux/amd64 manifest in index")
}
