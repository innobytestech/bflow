package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/store"
)

// toPendingDecision deja la tarea en implementing con una gate pendiente,
// las pruebas dadas congeladas y las opciones dadas.
func toPendingDecision(t *testing.T, v *env, id string, frozen []string, options ...string) {
	t.Helper()
	toDecision(t, v, id)
	root := v.e.Cfg.Root
	for _, f := range frozen {
		p := filepath.Join(root, filepath.FromSlash(f))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.e.writeFrozen(id, frozen); err != nil {
		t.Fatal(err)
	}
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error {
		r.Flow.Gate.Options = options
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func frozenState(t *testing.T, v *env, id string) string {
	t.Helper()
	b, err := v.e.Store.ReadFile(id, FrozenFile)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func allowEvents(t *testing.T, v *env, id string) int {
	t.Helper()
	es, err := v.e.Store.Log(id)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, en := range es {
		if en.Event == "freeze_allow" {
			n++
		}
	}
	return n
}

func TestAllowApprovesDecisionAndSpawns(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")

	o, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}, Choice: 1})
	if err != nil {
		t.Fatal(err)
	}
	if o.Next.Action != "spawn" || len(o.Next.Agents) == 0 || o.Next.Agents[0].Agent != "implementer" {
		t.Errorf("next: %+v", o.Next)
	}
	rec, _ := v.e.Store.Load(id)
	if rec.Flow.Gate != nil {
		t.Errorf("la gate decision se aprueba: %+v", rec.Flow.Gate)
	}
	if got := v.e.Frozen(id); len(got) != 0 {
		t.Errorf("la prueba queda liberada: %v", got)
	}
	// El permiso se gasta solo con un DONE aceptado, no al aprobar.
	if !strings.Contains(frozenState(t, v, id), `"allow"`) {
		t.Errorf("sigue marcada allow: %s", frozenState(t, v, id))
	}
	if allowEvents(t, v, id) != 1 {
		t.Errorf("un evento freeze_allow por archivo")
	}
}

func TestAllowSeveralFilesOneCommand(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	files := []string{"internal/a_test.go", "internal/b_test.go"}
	toPendingDecision(t, v, id, files, "Aprobar `bflow freeze --allow internal/a_test.go` y `bflow freeze --allow internal/b_test.go`", "B")

	o, err := v.e.Allow(ctx, id, AllowOpts{Files: files})
	if err != nil {
		t.Fatal(err)
	}
	if o.Next.Action != "spawn" {
		t.Errorf("next: %+v", o.Next)
	}
	if got := v.e.Frozen(id); len(got) != 0 {
		t.Errorf("ambas liberadas: %v", got)
	}
	if allowEvents(t, v, id) != 2 {
		t.Errorf("dos eventos freeze_allow")
	}
}

func TestAllowSubsetHoldsRest(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	files := []string{"internal/a_test.go", "internal/b_test.go"}
	toPendingDecision(t, v, id, files, "Aprobar `bflow freeze --allow internal/a_test.go` y `bflow freeze --allow internal/b_test.go`", "B")

	o, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}, Choice: 1})
	if err != nil {
		t.Fatal(err)
	}
	if o.Next.Action != "ask" || o.Next.Gate != "freeze_allow" || !strings.Contains(o.Next.Question, "internal/b_test.go") || strings.Contains(o.Next.Question, "internal/a_test.go") {
		t.Errorf("retiene solo lo que falta: %+v", o.Next)
	}
}

func TestAllowInfersChoice(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "A sin comando", "Aprobar `bflow freeze --allow internal/a_test.go`")

	if _, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}}); err != nil {
		t.Fatal(err)
	}
	d, err := v.e.Store.ReadFile(id, "decisions.md")
	if err != nil || !strings.Contains(string(d), "Aprobar `bflow freeze --allow internal/a_test.go`") {
		t.Errorf("decisions.md debe registrar la opción 2: %q %v", d, err)
	}
}

func TestAllowRejectsNotInOption(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	files := []string{"internal/a_test.go", "internal/b_test.go"}
	toPendingDecision(t, v, id, files, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")
	before := frozenState(t, v, id)

	for _, o := range []AllowOpts{
		{Files: []string{"internal/b_test.go"}, Choice: 1}, // la opción no lo lista
		{Files: []string{"internal/b_test.go"}},            // ninguna opción lo lista
		{Files: []string{"internal/a_test.go"}, Choice: 2}, // la opción 2 no lista nada
	} {
		if _, err := v.e.Allow(ctx, id, o); !errors.Is(err, ErrAllowNotInOption) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	if frozenState(t, v, id) != before {
		t.Errorf("frozen-tests.json no cambia")
	}
	rec, _ := v.e.Store.Load(id)
	if rec.Flow.Gate == nil || rec.Flow.Gate.Name != flow.GateDecision {
		t.Errorf("la gate sigue pendiente: %+v", rec.Flow.Gate)
	}
}

func TestAllowRejectsAmbiguous(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Uno `bflow freeze --allow internal/a_test.go`", "Dos `bflow freeze --allow internal/a_test.go`")
	before := frozenState(t, v, id)

	if _, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}}); !errors.Is(err, ErrAllowAmbiguous) {
		t.Errorf("sin --choice: %v", err)
	}
	if frozenState(t, v, id) != before {
		t.Errorf("frozen-tests.json no cambia")
	}
	if _, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}, Choice: 2}); err != nil {
		t.Errorf("con --choice se resuelve: %v", err)
	}
}

func TestAllowRejectsNotFrozenNoChange(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Aprobar `bflow freeze --allow internal/a_test.go` y `bflow freeze --allow internal/otra_test.go`", "B")
	before := frozenState(t, v, id)

	_, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go", "internal/otra_test.go"}, Choice: 1})
	if !errors.Is(err, ErrNotFrozen) {
		t.Fatalf("err: %v", err)
	}
	if frozenState(t, v, id) != before {
		t.Errorf("atómico: ni a_test.go queda liberada")
	}
	if allowEvents(t, v, id) != 0 {
		t.Errorf("sin eventos")
	}
	rec, _ := v.e.Store.Load(id)
	if rec.Flow.Gate == nil {
		t.Errorf("la gate sigue pendiente")
	}
}

func TestAllowWithoutDecisionOnlyGrants(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	toAllowDecision(t, v, id, "Aprobar `bflow freeze --allow internal/a_test.go`") // gate freeze_allow retenida

	o, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}})
	if err != nil {
		t.Fatal(err)
	}
	if o.Next.Action != "spawn" {
		t.Errorf("tras dar el permiso se relanza: %+v", o.Next)
	}
	if got := v.e.Frozen(id); len(got) != 0 {
		t.Errorf("liberada: %v", got)
	}
	d, _ := v.e.Store.ReadFile(id, "decisions.md")
	if n := strings.Count(string(d), "freeze --allow"); n != 1 {
		t.Errorf("no se vuelve a aprobar la decisión: %d líneas", n)
	}
}

func TestAllowChoiceWithoutDecision(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	toAllowDecision(t, v, id, "Aprobar `bflow freeze --allow internal/a_test.go`")
	before := frozenState(t, v, id)

	if _, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}, Choice: 1}); !errors.Is(err, ErrChoiceWithoutDecision) {
		t.Fatalf("err: %v", err)
	}
	if frozenState(t, v, id) != before {
		t.Errorf("no cambia nada")
	}
}

func TestHoldForAllowShowsCommand(t *testing.T) {
	n := (&Engine{}).holdForAllow("GH-9", []string{"internal/a_test.go", "internal/b_test.go"})
	cmd := "bflow freeze GH-9 --allow internal/a_test.go --allow internal/b_test.go"
	if n.Gate != "freeze_allow" || !strings.Contains(n.Question, cmd) || !strings.Contains(n.Question, "! ") {
		t.Errorf("la pregunta trae el comando exacto y la vía !: %q", n.Question)
	}
	if len(n.Options) != 2 || n.Options[0].ID != "freeze" || !n.Options[0].Human || n.Options[0].Command != cmd || n.Options[1].ID != "block" {
		t.Errorf("opciones: %+v", n.Options)
	}
	for _, o := range n.Options {
		if strings.Contains(o.Label, "Ya lo corrí") {
			t.Errorf("sin 'Ya lo corrí': %+v", o)
		}
	}
}
