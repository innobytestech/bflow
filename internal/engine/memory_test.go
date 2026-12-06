package engine

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/memory"
	"innobytes.tech/bflow/internal/store"
)

func writeFragment(t *testing.T, v *env, rel, content string) {
	t.Helper()
	p := filepath.Join(v.e.Cfg.Root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// memoryTask lleva una tarea a documenting en el carril full y devuelve la ruta de su fragmento.
func memoryTask(t *testing.T) (*env, string, string) {
	t.Helper()
	return memoryTaskLane(t, flow.Full)
}

func memoryTaskLane(t *testing.T, lane flow.Lane) (*env, string, string) {
	t.Helper()
	v, id, _ := inQuality(t, "", []string{"internal/a.go"}, 100)
	if _, err := approve(v, id); err != nil {
		t.Fatal(err)
	}
	if phaseOf(t, v, id) != flow.Documenting {
		t.Fatal("debía quedar en documenting")
	}
	rec, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error {
		r.Flow.Lane = lane
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return v, id, flow.MemoryPath(id, rec.Flow.Slug)
}

func TestMemory_OrderByGitTime(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/A-1-nuevo/memory.md", "## Trampas\n- del nuevo\n")
	writeFragment(t, v, "specs/Z-9-viejo/memory.md", "## Trampas\n- del viejo\n")
	now := time.Now()
	v.e.Git = &fakeGit{times: map[string]time.Time{
		"specs/A-1-nuevo/memory.md": now,
		"specs/Z-9-viejo/memory.md": now.Add(-48 * time.Hour),
	}}
	text, lines, err := v.e.Memory(context.Background(), "")
	if err != nil || lines == 0 {
		t.Fatalf("memoria: %d %v", lines, err)
	}
	if a, z := strings.Index(text, "del nuevo (A-1)"), strings.Index(text, "del viejo (Z-9)"); a < 0 || z < 0 || a > z {
		t.Errorf("manda el último commit, no el nombre de la carpeta:\n%s", text)
	}
}

func TestMemory_UntrackedIsNewest(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/Z-9-commiteado/memory.md", "## Trampas\n- commiteada\n")
	writeFragment(t, v, "specs/A-1-sin-commit/memory.md", "## Trampas\n- sin commit\n")
	v.e.Git = &fakeGit{times: map[string]time.Time{"specs/Z-9-commiteado/memory.md": time.Now()}}
	text, _, err := v.e.Memory(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if u, c := strings.Index(text, "sin commit (A-1)"), strings.Index(text, "commiteada (Z-9)"); u < 0 || c < 0 || u > c {
		t.Errorf("lo que no está en git cuenta como lo más nuevo:\n%s", text)
	}
}

func TestMemory_InvalidSection(t *testing.T) {
	v := newEnv(t, "")
	_, _, err := v.e.Memory(context.Background(), "nada")
	if err == nil {
		t.Fatal("una sección inválida falla")
	}
	for _, s := range memory.Sections {
		if !strings.Contains(err.Error(), s.Key) {
			t.Errorf("el error lista las válidas, falta %q: %v", s.Key, err)
		}
	}
	text, _, err := v.e.Memory(context.Background(), "trampas")
	if err != nil || text != memory.Empty {
		t.Errorf("sección válida sin fragmentos: %q %v", text, err)
	}
}

func TestDocumenterDone_MemoryMissing(t *testing.T) {
	v, id, path := memoryTask(t)
	rj := rejection(t, docsDone(v, id), "memory_missing")
	if path == "" || !strings.Contains(rj.Reason, path) || !strings.Contains(rj.Reason, "## Mapa del repo") || !strings.Contains(rj.Reason, "## Decisiones") {
		t.Errorf("el motivo dice la ruta y la plantilla:\n%s", rj.Reason)
	}
	if phaseOf(t, v, id) != flow.Documenting {
		t.Error("no avanza")
	}
}

func TestDocumenterDone_HotfixExemptFromMemory(t *testing.T) {
	v, id, _ := memoryTaskLane(t, flow.Hotfix)
	if err := docsDone(v, id); err != nil {
		t.Fatalf("el hotfix no exige el fragmento: %v", err)
	}
	v, id, path := memoryTaskLane(t, flow.Hotfix)
	writeFragment(t, v, path, "## Mapa del repo\n- ok\n## Otra cosa\n- b\n")
	_ = rejection(t, docsDone(v, id), "memory_invalid")
}

func TestDocumenterDone_MemoryInvalid(t *testing.T) {
	v, id, path := memoryTask(t)
	writeFragment(t, v, path, "## Mapa del repo\n- ok\n## Otra cosa\n- b\n")
	rj := rejection(t, docsDone(v, id), "memory_invalid")
	if !strings.Contains(rj.Reason, "línea 3") {
		t.Errorf("lista cada problema con su línea:\n%s", rj.Reason)
	}
	if phaseOf(t, v, id) != flow.Documenting {
		t.Error("no avanza")
	}
}

func TestDocumenterDone_MemoryOK(t *testing.T) {
	for name, src := range map[string]string{
		"vacío":   "## Mapa del repo\n## Convenciones\n## Trampas\n## Decisiones\n",
		"parcial": "## Trampas\n- una trampa útil\n",
	} {
		t.Run(name, func(t *testing.T) {
			if p := memory.Validate([]byte(src)); p != nil {
				t.Fatalf("el fragmento de la prueba debe ser válido: %v", p)
			}
			v, id, path := memoryTask(t)
			writeFragment(t, v, path, src)
			if err := docsDone(v, id); err != nil {
				t.Fatalf("un fragmento válido deja pasar: %v", err)
			}
			if phaseOf(t, v, id) == flow.Documenting {
				t.Error("debía avanzar")
			}
		})
	}
}

func TestSpecFiles_IncludesMemory(t *testing.T) {
	v, id, path := memoryTask(t)
	rec, err := v.e.Store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if path == "" {
		t.Fatal("MemoryPath vacío")
	}
	if slices.Contains(v.e.specFiles(rec.Flow), path) {
		t.Errorf("sin fragmento en disco no se commitea: %v", v.e.specFiles(rec.Flow))
	}
	writeFragment(t, v, path, "## Trampas\n- x\n")
	if got := v.e.specFiles(rec.Flow); !slices.Contains(got, path) {
		t.Errorf("con fragmento se commitea %q: %v", path, got)
	}
}

func TestWalkthroughDisplay_ShowsMemory(t *testing.T) {
	v, id, path := memoryTask(t)
	writeFragment(t, v, path, "## Trampas\n- la gate lee el fragmento\n")
	ctx := context.Background()
	o := mustT(t)(v.e.Report(ctx, id, ReportOpts{Agent: "documenter", Verdict: flow.DoneV}))
	if o.Next.Gate == "questions" {
		o = mustT(t)(v.e.Approve(ctx, id, ApproveOpts{Note: "sí"}))
	}
	if o.Next.Gate != "walkthrough" {
		t.Fatalf("esperaba el gate walkthrough: %+v", o.Next)
	}
	if d := o.Next.Display; !strings.Contains(d, "**Memoria que deja la tarea:**\n") || !strings.Contains(d, "- la gate lee el fragmento") {
		t.Errorf("el display muestra el fragmento:\n%s", d)
	}
}

func TestScoutReport_LogsScoutMemory(t *testing.T) {
	linesOf := func(t *testing.T, v *env, id string) (float64, bool) {
		t.Helper()
		log, err := v.e.Store.Log(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, en := range log {
			if en.Event == "scout_memory" {
				n, _ := en.Data["lines"].(float64)
				if en.Agent != flow.ScoutAgent {
					t.Errorf("agente del evento: %q", en.Agent)
				}
				return n, true
			}
		}
		return 0, false
	}
	t.Run("con memoria", func(t *testing.T) {
		v, id := scoutTask(t)
		writeFragment(t, v, "specs/A-1-x/memory.md", "## Trampas\n- algo\n")
		mustT(t)(v.e.Report(context.Background(), id, scoutReport("- internal/a.go: algo\n")))
		if n, ok := linesOf(t, v, id); !ok || n < 2 {
			t.Errorf("scout_memory con las líneas de la memoria armada: %v %v", n, ok)
		}
	})
	t.Run("sin memoria", func(t *testing.T) {
		v, id := scoutTask(t)
		mustT(t)(v.e.Report(context.Background(), id, scoutReport("- internal/a.go: algo\n")))
		if n, ok := linesOf(t, v, id); !ok || n != 0 {
			t.Errorf("scout_memory con 0 líneas: %v %v", n, ok)
		}
	})
}

func TestMemory_DropsMissingPaths(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/A-1-x/memory.md", "## Trampas\n- vive en gone/old.go\n- sigue: here/ok.go\n")
	writeFragment(t, v, "here/ok.go", "package x\n")
	text, lines, err := v.e.Memory(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	head, tail, _ := strings.Cut(text, "</bflow-memory>")
	if strings.Contains(head, "gone/old.go") || !strings.Contains(head, "here/ok.go") || lines != 3 {
		t.Fatalf("%d %q", lines, text)
	}
	if !strings.Contains(tail, "Descartadas por rutas que ya no existen:\n- A-1: gone/old.go") {
		t.Fatalf("%q", tail)
	}
}

func TestMemory_AllDroppedShowsEmptyAndList(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/A-1-x/memory.md", "## Trampas\n- gone/old.go\n")
	text, lines, _ := v.e.Memory(context.Background(), "")
	if lines != 0 || !strings.HasPrefix(text, memory.Empty) || !strings.Contains(text, "- A-1: gone/old.go") {
		t.Fatalf("%q", text)
	}
}

func TestMemory_MarksPartialPaths(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/A-1-x/memory.md", "## Mapa del repo\n- here/ok.go y gone/old.go\n")
	writeFragment(t, v, "here/ok.go", "package x\n")
	text, _, _ := v.e.Memory(context.Background(), "")
	if !strings.Contains(text, "- here/ok.go y gone/old.go [no existe: gone/old.go] (A-1)") {
		t.Fatalf("%q", text)
	}
}

func TestMemory_DirectoryIsNotAFile(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/A-1-x/memory.md", "## Trampas\n- mira dir/sub.d/x.go\n")
	if err := os.MkdirAll(filepath.Join(v.e.Cfg.Root, "dir", "sub.d", "x.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	text, _, _ := v.e.Memory(context.Background(), "")
	if strings.HasPrefix(text, "<bflow-memory") || !strings.Contains(text, "- A-1: dir/sub.d/x.go") {
		t.Fatalf("%q", text)
	}
}

func TestMemory_DroppedRespectsSection(t *testing.T) {
	v := newEnv(t, "")
	writeFragment(t, v, "specs/A-1-x/memory.md", "## Mapa del repo\n- gone/a.go\n## Trampas\n- gone/b.go\n")
	text, _, _ := v.e.Memory(context.Background(), "trampas")
	if strings.Contains(text, "gone/a.go") || !strings.Contains(text, "gone/b.go") {
		t.Fatalf("%q", text)
	}
}
