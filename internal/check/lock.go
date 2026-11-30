package check

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"innobytes.tech/bflow/internal/store"
)

// Un paso exclusive (las pruebas contra la BD de tests, que es una sola para
// todos los worktrees) toma un candado en .bflow/ del árbol principal. Quien lo
// tiene renueva la fecha del archivo cada lockBeat; un candado sin renovar en
// lockStale es de un proceso muerto y se rompe.
var (
	lockBeat  = 20 * time.Second
	lockStale = 2 * time.Minute
	lockWait  = 2 * time.Hour
)

var lockNameRe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// exclusive espera el candado del paso y devuelve con qué soltarlo y cuánto
// esperó. Sin LockDir (sin estado compartido) no hay candado.
func (r *Runner) exclusive(ctx context.Context, name string) (func(), time.Duration, error) {
	if r.LockDir == "" {
		return func() {}, 0, nil
	}
	if err := os.MkdirAll(r.LockDir, 0o755); err != nil {
		return nil, 0, err
	}
	path := filepath.Join(r.LockDir, "check-"+lockNameRe.ReplaceAllString(name, "_")+".lock")
	t0 := time.Now()
	var release func()
	for {
		var err error
		release, err = store.LockFile(path, lockBeat, lockStale)
		if err == nil {
			break
		}
		if err != store.ErrLocked {
			return nil, 0, err
		}
		if ctx.Err() != nil || time.Since(t0) > lockWait {
			return nil, time.Since(t0), fmt.Errorf("el paso %s sigue ocupado por otro worktree (%s); si no hay otro check corriendo, borra el candado", name, path)
		}
	}
	waited := time.Since(t0)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(lockBeat)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-tick.C:
				_ = os.Chtimes(path, now, now)
			}
		}
	}()
	return func() {
		close(stop)
		<-done
		release()
	}, waited, nil
}
