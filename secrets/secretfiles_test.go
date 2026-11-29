package secrets

import (
	"strings"
	"testing"
)

func TestValidateSecretFiles(t *testing.T) {
	if err := ValidateSecretFiles(StudioRegistry()); err != nil {
		t.Fatalf("canonical inventory invalid: %v", err)
	}
	got := map[string]string{}
	for _, sf := range SecretFiles() {
		got[sf.Var] = sf.Target
	}
	if got["STUDIO_SPRITES_TOKEN_FILE"] != "fly-token" {
		t.Fatalf("table = %v, want sprites entry", got)
	}
}

func TestValidateSecretFilesRejectsUnknown(t *testing.T) {
	reg, err := NewRegistry([]Variable{
		{Name: "STUDIO_SPRITES_TOKEN_FILE", Scope: ScopeDeployment, Sensitivity: SensitivityConfig,
			Rotation: "rotating", Environments: []string{"dev"}},
		{Name: "X_TOKEN_FILE", Scope: ScopeDeployment, Sensitivity: SensitivityConfig,
			Rotation: "static", Environments: []string{"dev"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateSecretFiles(reg); err == nil ||
		!strings.Contains(err.Error(), "unclassified") {
		t.Fatalf("err = %v, want unclassified refusal", err)
	}
}
