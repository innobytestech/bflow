package cli

import (
	"path/filepath"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/testutil"
)

func TestNotifyViewsSlowSenderBoundedAndUnlocked(t *testing.T) {
	dir := testutil.TempDir(t)
	release := make(chan struct{})
	defer close(release)
	slow := func(string, string) error { <-release; return nil }
	views := []engine.View{contractView("A-1"), contractView("A-2"), contractView("A-3")}
	start := time.Now()
	got := notifyViews(dir, views, 30*time.Minute, t0, slow)
	if el := time.Since(start); el > 8*time.Second {
		t.Errorf("tardó %v con tres tareas y sender lento", el)
	}
	if len(got) != 0 {
		t.Errorf("los avisos que vencen no cuentan como enviados: %v", got)
	}
	unlock, err := store.LockFile(filepath.Join(dir, "cache", "notified.json.lock"), 200*time.Millisecond, time.Minute)
	if err != nil {
		t.Fatalf("el lock quedó tomado: %v", err)
	}
	unlock()
}

func TestNotifyViewsSendsWithoutLock(t *testing.T) {
	dir := testutil.TempDir(t)
	var lockErr error
	send := func(string, string) error {
		u, err := store.LockFile(filepath.Join(dir, "cache", "notified.json.lock"), 100*time.Millisecond, time.Minute)
		if err != nil {
			lockErr = err
			return nil
		}
		u()
		return nil
	}
	notifyViews(dir, []engine.View{contractView("A-1")}, 30*time.Minute, t0, send)
	if lockErr != nil {
		t.Errorf("se mandó con el lock tomado: %v", lockErr)
	}
}

func TestNotifyThrottle(t *testing.T) {
	var th notifyThrottle
	release := make(chan struct{})
	ran := make(chan struct{}, 4)
	run := func() { ran <- struct{}{}; <-release }
	if !th.fire(t0, run) {
		t.Fatal("la primera vez corre")
	}
	<-ran
	if th.fire(t0.Add(watchNotifyEvery+time.Second), run) {
		t.Error("no corre mientras hay uno en curso")
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for th.busy.Load() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if th.fire(t0.Add(watchNotifyEvery-time.Second), run) {
		t.Error("antes de 30 s no corre")
	}
	if !th.fire(t0.Add(watchNotifyEvery+time.Second), func() {}) {
		t.Error("pasados 30 s y libre, corre")
	}
}
