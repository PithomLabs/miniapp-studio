package admit

import (
	"strings"
	"testing"
)

func testCapability(id string) AgentCapability {
	return AgentCapability{
		ID: id, Kind: CapKindMiniappOperation, Version: "1", APIVersion: "v3",
		Class: AgentClassA, Effect: EffectWrite, Approval: ApprovalNone,
		AuthScope: "leads:write", Idempotency: IdempotencyKeyed,
		Revision: RevisionExpected, Readback: ReadbackRecorded, Source: "sdk/registration",
		InputSchema: map[string]any{"type": "object", "required": []any{"name"}},
	}
}

func TestAgentContractDigestStableAcrossOrdering(t *testing.T) {
	a := testCapability("op.b")
	b := testCapability("op.a")
	b.Effect = EffectRead
	b.Approval = ApprovalNone
	b.Idempotency = IdempotencyNone
	b.Revision = RevisionNone
	b.Readback = ReadbackNone

	c1, err := BuildAgentContract([]AgentCapability{a, b}, []AgentSkill{{Name: "s2", Version: "1"}, {Name: "s1", Version: "1"}}, []AgentValidator{{Name: "v-admission", Version: "1.0.0"}})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	c2, err := BuildAgentContract([]AgentCapability{b, a}, []AgentSkill{{Name: "s1", Version: "1"}, {Name: "s2", Version: "1"}}, []AgentValidator{{Name: "v-admission", Version: "1.0.0"}})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if c1.Digest() != c2.Digest() {
		t.Fatalf("digest depends on input ordering: %s != %s", c1.Digest(), c2.Digest())
	}
	if c1.Digest() == "" {
		t.Fatal("empty digest")
	}
	if c1.Version != AdmitVersion {
		t.Fatalf("contract version %q, want %q", c1.Version, AdmitVersion)
	}
}

func TestAgentContractValidateRejects(t *testing.T) {
	cases := map[string]func(*AgentContract){
		"missing version":   func(c *AgentContract) { c.Version = "" },
		"bad serialization": func(c *AgentContract) { c.Serialization = "xml/v9" },
		"duplicate id":      func(c *AgentContract) { c.Capabilities = append(c.Capabilities, c.Capabilities[0]) },
		"unknown kind":      func(c *AgentContract) { c.Capabilities[0].Kind = "magic" },
		"unknown class":     func(c *AgentContract) { c.Capabilities[0].Class = "E" },
		"unknown effect":    func(c *AgentContract) { c.Capabilities[0].Effect = "maybe" },
		"read with approval": func(c *AgentContract) {
			c.Capabilities[0].Effect = EffectRead
			c.Capabilities[0].Approval = ApprovalRequired
		},
		"missing source":    func(c *AgentContract) { c.Capabilities[0].Source = "" },
		"missing skill ver": func(c *AgentContract) { c.Skills[0].Version = "" },
		"unpinned version":  func(c *AgentContract) { c.Version = "9.9.9" },
		"bad api version":   func(c *AgentContract) { c.Capabilities[0].APIVersion = "v2" },
		"missing class":     func(c *AgentContract) { c.Capabilities[0].Class = "" },
		"duplicate skill":   func(c *AgentContract) { c.Skills = append(c.Skills, c.Skills[0]) },
		"duplicate validator": func(c *AgentContract) {
			c.Validators = []AgentValidator{{Name: "v", Version: "1"}, {Name: "v", Version: "1"}}
		},
		"approval without revision": func(c *AgentContract) {
			c.Capabilities[0].Approval = ApprovalRequired
			c.Capabilities[0].Revision = RevisionNone
		},
		"consequential without revision": func(c *AgentContract) {
			c.Capabilities[0].Effect = EffectConsequential
			c.Capabilities[0].Revision = RevisionNone
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := BuildAgentContract([]AgentCapability{testCapability("op.a")}, []AgentSkill{{Name: "s", Version: "1"}}, nil)
			if err != nil {
				t.Fatalf("setup: %v", err)
			}
			mutate(&c)
			if err := c.Validate(); err == nil {
				t.Fatal("Validate accepted an invalid contract")
			}
		})
	}
}

func TestCompareAgentContracts(t *testing.T) {
	base := testCapability("op.a")
	other := testCapability("op.b")
	old, err := BuildAgentContract([]AgentCapability{base, other}, []AgentSkill{{Name: "s", Version: "1"}}, []AgentValidator{{Name: "v", Version: "1"}})
	if err != nil {
		t.Fatalf("build old: %v", err)
	}

	changed := base
	changed.Effect = EffectConsequential
	changed.Approval = ApprovalFlow
	changed.InputSchema = map[string]any{"type": "object", "required": []any{"email"}}
	added := testCapability("op.c")
	newer, err := BuildAgentContract([]AgentCapability{changed, added}, []AgentSkill{{Name: "s", Version: "2"}}, []AgentValidator{{Name: "v2", Version: "1"}})
	if err != nil {
		t.Fatalf("build new: %v", err)
	}
	changes := CompareAgentContracts(old, newer)
	got := map[string]string{}
	for _, c := range changes {
		key := c.Capability + "/" + c.Field
		if c.Capability == "" {
			key = c.Field
		}
		got[key] = c.Severity
	}
	wants := map[string]string{
		"op.a/effect":       "breaking",
		"op.a/approval":     "breaking",
		"op.a/input_schema": "breaking",
		"op.b/id":           "breaking",
		"op.c/id":           "additive",
		"skill:s":           "breaking",
		"validator:v":       "breaking",
		"validator:v2":      "additive",
	}
	for k, want := range wants {
		if got[k] != want {
			t.Errorf("%s: severity %q, want %q (all: %v)", k, got[k], want, got)
		}
	}
}

func TestCompareAgentContractsApprovalRelaxationIsSecurityBreaking(t *testing.T) {
	oldCap := testCapability("op.a")
	oldCap.Approval = ApprovalRequired
	newCap := oldCap
	newCap.Approval = ApprovalNone
	old, _ := BuildAgentContract([]AgentCapability{oldCap}, nil, nil)
	newer, _ := BuildAgentContract([]AgentCapability{newCap}, nil, nil)
	changes := CompareAgentContracts(old, newer)
	if len(changes) != 1 || changes[0].Severity != "breaking" || !strings.Contains(changes[0].Message, "SECURITY") {
		t.Fatalf("relaxed approval not flagged as security-breaking: %+v", changes)
	}
}

func TestAgentContractRejectsGhostReferences(t *testing.T) {
	base := testCapability("op.a")
	validators := []AgentValidator{{Name: "v", Version: "1"}}
	if _, err := BuildAgentContract([]AgentCapability{base},
		[]AgentSkill{{Name: "s", Version: "1", Capabilities: []string{"ghost.cap"}}}, validators); err == nil {
		t.Fatal("ghost capability reference accepted")
	}
	if _, err := BuildAgentContract([]AgentCapability{base},
		[]AgentSkill{{Name: "s", Version: "1", Validators: []string{"ghost-validator"}}}, validators); err == nil {
		t.Fatal("ghost validator reference accepted")
	}
	if _, err := BuildAgentContract([]AgentCapability{base},
		[]AgentSkill{{Name: "s", Version: "1", Capabilities: []string{"op.a"}, Validators: []string{"v"}}}, validators); err != nil {
		t.Fatalf("valid references rejected: %v", err)
	}
}

func TestCapabilityDigestAttestsContent(t *testing.T) {
	a := DerivedContract{Serialization: SerializationVersion}
	b := DerivedContract{Serialization: SerializationVersion,
		Capabilities: []DerivedCapability{{Name: "cap.a", Kind: "read_only"}}}
	if a.CapabilityDigest() == b.CapabilityDigest() {
		t.Fatal("capability addition did not change the digest")
	}
	b2 := DerivedContract{Serialization: SerializationVersion,
		Capabilities: []DerivedCapability{{Name: "cap.a", Kind: "mutating_effect"}}}
	if b.CapabilityDigest() == b2.CapabilityDigest() {
		t.Fatal("capability content change did not change the digest")
	}
	declared := &DeclaredContract{Operations: []DerivedOp{}, Signals: []DerivedSignal{},
		Capabilities: b.Capabilities, Fingerprint: b.Fingerprint()}
	found := false
	for _, f := range CompareContract(declared, b) {
		if strings.Contains(f.Message, "capability_digest") {
			found = true
		}
	}
	if !found {
		t.Fatal("a capable declaration without capability_digest was silently accepted")
	}
}

func TestAgentContractSharingDestinations(t *testing.T) {
	op := testCapability("miniapp.op.a")
	prov := testCapability("provider.cap.a")
	prov.Kind = CapKindProviderCapability
	prov.Class = ""
	prov.Sharing = []string{"miniapp.op.a"}
	if _, err := BuildAgentContract([]AgentCapability{op, prov}, nil, nil); err != nil {
		t.Fatalf("valid operation destination rejected: %v", err)
	}
	for _, bad := range []string{"miniapp.ghost", "provider.cap.a"} {
		p := prov
		p.Sharing = []string{bad}
		if _, err := BuildAgentContract([]AgentCapability{op, p}, nil, nil); err == nil {
			t.Fatalf("destination %q accepted (must name an emitted operation)", bad)
		}
	}
}

func TestProjectionCoveredByContractDigest(t *testing.T) {
	c := testCapability("provider.cap")
	c.Kind = CapKindProviderCapability
	c.Class = ""
	base, err := BuildAgentContract([]AgentCapability{c}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Projection = []string{"a"}
	changed, err := BuildAgentContract([]AgentCapability{c}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if base.Digest() == changed.Digest() {
		t.Fatal("projection metadata is not covered by the contract digest")
	}
}
