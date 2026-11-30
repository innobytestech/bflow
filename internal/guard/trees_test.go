package guard

import (
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

// Con varias tareas en worktrees, una acción que toca otro árbol se evalúa con
// la fase y las pruebas congeladas de ese árbol, no con las del actual.
func TestTreesProtectOtherWorktrees(t *testing.T) {
	c := ctx()
	c.Root = "C:/repos/app-a"
	other := Tree{Root: "C:/repos/app-b", Phase: flow.Implementing, Frozen: []string{"internal/a_test.go"}}
	main := Tree{Root: "C:/repos/app"}

	cases := []struct {
		name  string
		a     Action
		trees []Tree
		allow bool
		rule  string
	}{
		{"prueba congelada de otro worktree", Action{Tool: Edit, Path: "C:/repos/app-b/internal/a_test.go", Subagent: true}, []Tree{other}, false, "frozen_test"},
		{"sin el árbol en Trees no se sabe que está congelada", Action{Tool: Edit, Path: "C:/repos/app-b/internal/a_test.go", Subagent: true}, nil, true, ""},
		{"código de otro worktree", Action{Tool: Edit, Path: "C:/repos/app-b/internal/a.go", Subagent: true}, []Tree{other}, true, ""},
		{"sed sobre la congelada de otro worktree", Action{Tool: Bash, Command: "sed -i 's/a/b/' C:/repos/app-b/internal/a_test.go", Subagent: true}, []Tree{other}, false, "frozen_test"},
		{".bflow del árbol principal", Action{Tool: Write, Path: "C:/repos/app/.bflow/tasks/X-1/state.json", Subagent: true}, []Tree{main}, false, ""},
		{"prefijo parecido no es el árbol", Action{Tool: Edit, Path: "C:/repos/app-bb/internal/a_test.go", Subagent: true}, []Tree{other}, true, ""},
		{"el árbol actual se ignora en Trees", Action{Tool: Edit, Path: "C:/repos/app-a/internal/a_test.go", Subagent: true}, []Tree{{Root: "C:/repos/app-a", Phase: flow.Implementing, Frozen: []string{"internal/a_test.go"}}}, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cc := c
			cc.Trees = tc.trees
			d := Evaluate(tc.a, cc)
			if d.Allow != tc.allow || (tc.rule != "" && d.Rule != tc.rule) {
				t.Errorf("allow=%v rule=%q (%s), want allow=%v rule=%q", d.Allow, d.Rule, d.Reason, tc.allow, tc.rule)
			}
		})
	}
}
