package engine

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

func TestAllowKeepsGrantWhenApproveFails(t *testing.T) {
	v := newEnv(t, "")
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")
	ctx := context.Background()
	state, err := v.e.Store.Path(id, "state.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(state, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(state, 0o644) })

	_, err = v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}, Choice: 1})
	if err == nil {
		t.Skip("no se pudo forzar el fallo del approve")
	}
	if !strings.Contains(frozenState(t, v, id), allowed) {
		t.Errorf("el permiso se conserva aunque falle el approve: %s", frozenState(t, v, id))
	}
	if allowEvents(t, v, id) != 1 {
		t.Errorf("el evento freeze_allow coincide con el permiso")
	}
}

func TestAllowWithoutFilesRejected(t *testing.T) {
	v := newEnv(t, "")
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")
	if _, err := v.e.Allow(context.Background(), id, AllowOpts{Choice: 1}); !errors.Is(err, ErrAllowNoFiles) {
		t.Errorf("sin archivos: %v", err)
	}
}

func TestDecisionOptionWithUnfrozenFileHasNoFreezeCommand(t *testing.T) {
	v := newEnv(t, "")
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Aprobar `bflow freeze --allow internal/otra_test.go`", "B")
	rec, _ := v.e.Store.Load(id)
	n := v.e.withDisplay(context.Background(), rec, flow.NextFor(v.e.flowCfg(), rec.Flow))
	o := n.Options[0]
	if o.Human || strings.Contains(o.Command, "freeze") || o.Description == "" {
		t.Errorf("opción con archivo no congelado: %+v", o)
	}
}
