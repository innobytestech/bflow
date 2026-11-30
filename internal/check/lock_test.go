package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/testutil"
)

func fastLocks(t *testing.T, beat, stale, wait time.Duration) {
	t.Helper()
	ob, os_, ow := lockBeat, lockStale, lockWait
	lockBeat, lockStale, lockWait = beat, stale, wait
	t.Cleanup(func() { lockBeat, lockStale, lockWait = ob, os_, ow })
}

// Dos checks (de dos worktrees) sobre un paso exclusive nunca lo corren a la vez.
func TestExclusiveStepNeverOverlaps(t *testing.T) {
	fastLocks(t, 10*time.Millisecond, time.Second, 10*time.Second)
	dir := testutil.TempDir(t)
	var mu sync.Mutex
	running, maxRunning := 0, 0
	exec := func(ctx context.Context, _ string, _ []string, _ string) (string, int, error) {
		mu.Lock()
		running++
		maxRunning = max(maxRunning, running)
		mu.Unlock()
		time.Sleep(80 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
		return "ok", 0, nil
	}
	steps := []config.Step{{Name: "test db", Run: "go test ./...", Exclusive: true}}
	var wg sync.WaitGroup
	results := make([]Result, 2)
	for i := range results {
		r := runner(t, steps, &fakeExec{}, &fakeGit{sha: "a"})
		r.Exec, r.LockDir = exec, dir
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := r.Run(context.Background())
			if err != nil {
				t.Error(err)
			}
			results[i] = res
		}()
	}
	wg.Wait()
	if maxRunning != 1 {
		t.Fatalf("el paso exclusive corrió %d veces a la vez", maxRunning)
	}
	for i, res := range results {
		if res.Result != "PASS" {
			t.Errorf("check %d: %+v", i, res)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.lock")); len(left) != 0 {
		t.Errorf("quedó el candado: %v", left)
	}
}

// Sin Exclusive el paso no toca candados aunque otro worktree tenga uno.
func TestNonExclusiveIgnoresLock(t *testing.T) {
	fastLocks(t, 10*time.Millisecond, time.Hour, 50*time.Millisecond)
	dir := testutil.TempDir(t)
	if err := os.WriteFile(filepath.Join(dir, "check-test.lock"), []byte("pid 1"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := runner(t, []config.Step{{Name: "test", Run: "go test ./..."}}, &fakeExec{}, &fakeGit{sha: "a"})
	r.LockDir = dir
	if res, _ := r.Run(context.Background()); res.Result != "PASS" {
		t.Errorf("%+v", res)
	}

	r = runner(t, []config.Step{{Name: "test", Run: "go test ./...", Exclusive: true}}, &fakeExec{}, &fakeGit{sha: "a"})
	r.LockDir = dir
	res, _ := r.Run(context.Background())
	if res.Result != "FAIL" || !strings.Contains(res.Steps[0].Tail, "ocupado por otro worktree") {
		t.Errorf("exclusive con el candado tomado y fresco: %+v", res.Steps)
	}
}

// Quien tiene el candado lo mantiene fresco aunque el paso dure más que
// lockStale; al soltarlo, otro lo toma.
func TestExclusiveHeartbeat(t *testing.T) {
	fastLocks(t, 10*time.Millisecond, 60*time.Millisecond, time.Second)
	dir := testutil.TempDir(t)
	r := &Runner{LockDir: dir}
	release, _, err := r.exclusive(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond) // más de 3 veces lockStale
	path := filepath.Join(dir, "check-test.lock")
	if _, err := store.LockFile(path, 30*time.Millisecond, lockStale); !errors.Is(err, store.ErrLocked) {
		t.Fatalf("un candado con latido no se rompe por viejo: %v", err)
	}
	release()
	rel2, err := store.LockFile(path, 30*time.Millisecond, lockStale)
	if err != nil {
		t.Fatalf("soltado, otro lo toma: %v", err)
	}
	rel2()
}
