package intake

import (
	"strings"
	"testing"
)

func testFiles() []ManifestFile {
	return []ManifestFile{
		{BoxID: "b2", Version: "v1", Name: "b.md", Digest: "dd2", Size: 20, MediaType: "text/markdown", RetrievedAt: "2026-12-02T00:00:00Z"},
		{BoxID: "b1", Version: "v3", Name: "a.md", Digest: "dd1", Size: 10, MediaType: "text/markdown", RetrievedAt: "2026-12-02T00:00:01Z"},
	}
}

func TestAssembleManifestGolden(t *testing.T) {
	raw, digest, err := AssembleManifest("tn", "c1", "f1", testFiles(),
		Grouping{Rule: "single-scan", Inputs: []string{"scan"}},
		[]PolicyRef{{ID: "p", Version: "1", Digest: "pp"}},
		map[string]string{"repo": "r"})
	if err != nil {
		t.Fatal(err)
	}
	// Golden: any canonical-encoding drift breaks this hash. New fields
	// are a migration-grade decision — update deliberately, never to
	// chase a red test.
	const want = "996d8a96a37940425a91d5f84079f9484370bd4fc18e5f896234b0d0222ca879"
	if digest != want {
		t.Fatalf("golden digest = %s, want %s", digest, want)
	}
	if err := VerifyManifest(raw, digest); err != nil {
		t.Fatalf("self-verify: %v", err)
	}
	if !strings.Contains(string(raw), `"entries_hash":"`) {
		t.Fatal("manifest lacks entries_hash component")
	}
	// Determinism: reversed input order yields identical bytes+digest.
	rev := []ManifestFile{testFiles()[1], testFiles()[0]}
	raw2, digest2, err := AssembleManifest("tn", "c1", "f1", rev,
		Grouping{Rule: "single-scan", Inputs: []string{"scan"}},
		[]PolicyRef{{ID: "p", Version: "1", Digest: "pp"}},
		map[string]string{"repo": "r"})
	if err != nil {
		t.Fatal(err)
	}
	if digest != digest2 || string(raw) != string(raw2) {
		t.Fatal("manifest not order-deterministic")
	}
	t.Logf("golden digest: %s", digest)
}

func TestManifestDigestCoversEveryField(t *testing.T) {
	base := func() ([]ManifestFile, Grouping, []PolicyRef, map[string]string) {
		return testFiles(),
			Grouping{Rule: "single-scan", Inputs: []string{"scan"}},
			[]PolicyRef{{ID: "p", Version: "1", Digest: "pp"}},
			map[string]string{"repo": "r"}
	}
	f, g, p, c := base()
	_, want, err := AssembleManifest("tn", "c1", "f1", f, g, p, c)
	if err != nil {
		t.Fatal(err)
	}
	mutate := map[string]func(){
		"tenant":      func() { f, g, p, c = base(); _ = f },
		"connection":  func() { f, g, p, c = base(); _ = f },
		"folder":      func() { f, g, p, c = base(); _ = f },
		"file-id":     func() { f, g, p, c = base(); f[0].BoxID = "XX" },
		"name":        func() { f, g, p, c = base(); f[0].Name = "zz.md" },
		"size":        func() { f, g, p, c = base(); f[0].Size = 999 },
		"media":       func() { f, g, p, c = base(); f[0].MediaType = "application/octet-stream" },
		"version":     func() { f, g, p, c = base(); f[0].Version = "v9" },
		"file-digest": func() { f, g, p, c = base(); f[0].Digest = "zz" },
		"grouping":    func() { f, g, p, c = base(); g.Rule = "other" },
		"policy":      func() { f, g, p, c = base(); p[0].Version = "2" },
		"context":     func() { f, g, p, c = base(); c["repo"] = "other" },
	}
	digests := map[string]string{}
	for name, m := range mutate {
		m()
		tn, conn, folder := "tn", "c1", "f1"
		switch name {
		case "tenant":
			tn = "other-tn"
		case "connection":
			conn = "other-conn"
		case "folder":
			folder = "other-folder"
		}
		_, d, err := AssembleManifest(tn, conn, folder, f, g, p, c)
		if err != nil {
			t.Fatal(err)
		}
		digests[name] = d
		if d == want {
			t.Fatalf("mutation %q left digest unchanged", name)
		}
	}
}

func TestVerifyManifestRefusesTamper(t *testing.T) {
	raw, digest, err := AssembleManifest("tn", "c1", "f1", testFiles(), Grouping{Rule: "r"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append([]byte(nil), raw...)
	tampered[len(tampered)-10] ^= 0xff
	if err := VerifyManifest(tampered, digest); err == nil {
		t.Fatal("tampered manifest verified")
	}
	if err := VerifyManifest(raw, "00"); err == nil {
		t.Fatal("malformed digest accepted")
	}
	if _, _, err := AssembleManifest("", "c", "f", testFiles(), Grouping{}, nil, nil); err == nil {
		t.Fatal("empty tenant accepted")
	}
	if _, _, err := AssembleManifest("t", "c", "f", nil, Grouping{}, nil, nil); err == nil {
		t.Fatal("empty files accepted")
	}
}

func decide(t *testing.T, files []ManifestFile, conventions []Convention) GroupDecision {
	t.Helper()
	d, err := DecideGrouping(files, conventions)
	if err != nil {
		t.Fatalf("decide: %v", err)
	}
	return d
}

func TestDecideGrouping(t *testing.T) {
	flat := []ManifestFile{{BoxID: "1", Name: "a.md"}, {BoxID: "2", Name: "b.md"}}
	d := decide(t, flat, nil)
	if d.Ambiguous || len(d.Groups) != 1 {
		t.Fatalf("flat scan: %+v", d)
	}
	split := []ManifestFile{{BoxID: "1", Name: "web/a.md"}, {BoxID: "2", Name: "api/b.md"}}
	d = decide(t, split, nil)
	if !d.Ambiguous || len(d.Groups) != 0 {
		t.Fatalf("root split without conventions should be ambiguous: %+v", d)
	}
	d = decide(t, split, []Convention{{Task: "web", Subpath: "web/"}, {Task: "api", Subpath: "api/"}})
	if d.Ambiguous || len(d.Groups) != 2 {
		t.Fatalf("convention split: %+v", d)
	}
	d = decide(t, []ManifestFile{{BoxID: "1", Name: "x.md"}}, []Convention{{Task: "t", Subpath: "other/"}})
	if !d.Ambiguous {
		t.Fatalf("unmatched file should be ambiguous: %+v", d)
	}
	if d := decide(t, nil, nil); !d.Ambiguous {
		t.Fatal("empty input not ambiguous")
	}
}

func TestValidateConventions(t *testing.T) {
	flat := []ManifestFile{{BoxID: "1", Name: "a.md"}}
	// Empty subpath was a silent catch-all (P3-7): now refused.
	if _, err := DecideGrouping(flat, []Convention{{Task: "t"}}); err == nil {
		t.Fatal("empty subpath accepted (catch-all by typo)")
	}
	if _, err := DecideGrouping(flat, []Convention{{Subpath: "a/"}}); err == nil {
		t.Fatal("empty task accepted")
	}
	if err := ValidateConventions(nil); err != nil {
		t.Fatalf("nil conventions refused: %v", err)
	}
}

func TestMediaType(t *testing.T) {
	if MediaType("a.MD") != "text/markdown" || MediaType("x.bin") != "application/octet-stream" {
		t.Fatal("media mapping wrong")
	}
}
