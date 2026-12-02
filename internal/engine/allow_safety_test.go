package engine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/store"
)

func TestAllowKeepsGrantWhenApproveFails(t *testing.T) {
	v := newEnv(t, "")
	id := v.task(t, "Demo")
	toPendingDecision(t, v, id, []string{"internal/a_test.go"}, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")
	ctx := context.Background()
	// Entre dar el permiso y el approve otra sesión cierra la gate: el approve falla.
	closed := false
	base := v.e.Now
	v.e.Now = func() time.Time {
		if !closed {
			closed = true
			if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Flow.Gate = nil; return nil }); err != nil {
				t.Error(err)
			}
		}
		return base()
	}

	_, err := v.e.Allow(ctx, id, AllowOpts{Files: []string{"internal/a_test.go"}, Choice: 1})
	if err == nil {
		t.Fatal("el approve debía fallar")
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
