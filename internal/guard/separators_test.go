package guard

import "testing"

// Separadores mezclados (C:\a vs C:/a) son el mismo directorio.
func TestGuardMixedSeparators(t *testing.T) {
	if !sameDir(`C:\a\b`, "C:/a/b") {
		t.Error("sameDir debe unificar barras")
	}
	if !touches(Action{Path: `C:\a\wt\x.go`}, "C:/a/wt") || !touches(Action{Command: "cat C:/a/wt/x.go"}, `C:\a\wt`) {
		t.Error("touches debe unificar barras")
	}
	c := ctx()
	c.Root, c.StateRoot = `C:\repo\app-x1`, "C:/repo/app"
	d := Evaluate(Action{Tool: Write, Path: `C:\repo\app-x1\.bflow\tasks\X-1\contract.md`, Subagent: true}, c)
	if d.Allow || d.Rule != "bflow_in_worktree" {
		t.Errorf("allow=%v rule=%q", d.Allow, d.Rule)
	}
}
