package config

import (
	"strings"
	"testing"
)

func TestSharedProfileDoesNotLoosenGlobalProfile(t *testing.T) {
	t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
	t.Setenv("BFLOW_PROFILE", "")
	dir := writeRepoYAML(t, sharedBlock)
	if err := SaveProfile("acme", map[string]any{"tracker": map[string]any{"adapter": "plane", "url": "https://plane.local", "workspace": "otro"}}); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "tracker.project es obligatorio") {
		t.Fatalf("perfil global incompleto debe fallar aunque el repo traiga shared_profile: %v", err)
	}
}
