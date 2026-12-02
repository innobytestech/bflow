package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
	"innobytes.tech/bflow/internal/vcs"
)

// sh corre git en dir y falla la prueba si no funciona.
func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture: un remoto bare con rama dev y un clon de trabajo.
func fixture(t *testing.T) (work, remote string) {
	t.Helper()
	root := testutil.TempDir(t)
	remote = filepath.Join(root, "remote.git")
	seed := filepath.Join(root, "seed")
	work = filepath.Join(root, "work")
	sh(t, root, "init", "--bare", "-b", "main", remote)
	sh(t, root, "init", "-b", "main", seed)
	write(t, seed, "internal/a.go", "package a\n")
	write(t, seed, "README.md", "hola\n")
	sh(t, seed, "add", ".")
	sh(t, seed, "commit", "-m", "inicio")
	sh(t, seed, "checkout", "-b", "dev")
	sh(t, seed, "remote", "add", "origin", remote)
	sh(t, seed, "push", "origin", "main", "dev")
	sh(t, root, "clone", remote, work)
	sh(t, work, "config", "user.name", "Ana Dev")
	sh(t, work, "config", "user.email", "a@a")
	return work, remote
}

func TestEnsureBranchCreatesFromBase(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	how, err := g.EnsureBranch(ctx, "feature/X-1-demo", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if how != "created" {
		t.Errorf("how=%s", how)
	}
	if br, _ := g.CurrentBranch(ctx); br != "feature/X-1-demo" {
		t.Errorf("rama actual %s", br)
	}
	if base := sh(t, work, "merge-base", "HEAD", "origin/dev"); base != sh(t, work, "rev-parse", "origin/dev") {
		t.Error("la rama debe salir de dev")
	}
}

func TestEnsureBranchResumesAndTracks(t *testing.T) {
	work, remote := fixture(t)
	g := New(work)
	ctx := context.Background()
	if _, err := g.EnsureBranch(ctx, "feature/X-1-demo", "dev"); err != nil {
		t.Fatal(err)
	}
	sh(t, work, "checkout", "dev")
	how, err := g.EnsureBranch(ctx, "feature/X-1-demo", "dev")
	if err != nil || how != "resumed" {
		t.Errorf("retomar: %s %v", how, err)
	}

	// Existe solo en el remoto (otro clon la empujó).
	other := filepath.Join(filepath.Dir(work), "other")
	sh(t, filepath.Dir(work), "clone", remote, other)
	sh(t, other, "checkout", "-b", "feature/X-2-otra", "origin/dev")
	sh(t, other, "push", "origin", "feature/X-2-otra")
	how, err = g.EnsureBranch(ctx, "feature/X-2-otra", "dev")
	if err != nil || how != "tracked" {
		t.Errorf("trackear: %s %v", how, err)
	}
}

func TestEnsureBranchWithoutRemote(t *testing.T) {
	dir := testutil.TempDir(t)
	sh(t, dir, "init", "-b", "main")
	write(t, dir, "a.txt", "x")
	sh(t, dir, "add", ".")
	sh(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "x")
	g := New(dir)
	how, err := g.EnsureBranch(context.Background(), "feature/L-1", "")
	if err != nil || how != "created" {
		t.Errorf("sin remoto ni base: %s %v", how, err)
	}
}

func TestDirtyOnlyInPaths(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	write(t, work, "README.md", "cambio fuera del código\n")
	d, err := g.Dirty(ctx, []string{"internal", "cmd"})
	if err != nil || len(d) != 0 {
		t.Errorf("cambios fuera de code_paths no cuentan: %v %v", d, err)
	}
	write(t, work, "internal/a.go", "package a // cambio\n")
	write(t, work, "internal/nuevo.go", "package a\n")
	d, _ = g.Dirty(ctx, []string{"internal", "cmd"})
	slices.Sort(d)
	if strings.Join(d, ",") != "internal/a.go,internal/nuevo.go" {
		t.Errorf("dirty: %v", d)
	}
}

func TestShaDiffAndPush(t *testing.T) {
	work, remote := fixture(t)
	g := New(work)
	ctx := context.Background()
	if _, err := g.EnsureBranch(ctx, "feature/X-1", "dev"); err != nil {
		t.Fatal(err)
	}
	sha, err := g.HeadSHA(ctx)
	if err != nil || len(sha) != 40 {
		t.Fatalf("sha %q %v", sha, err)
	}
	write(t, work, "internal/b.go", "package a\n")
	write(t, work, "docs/x.md", "x\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "b")
	changed, err := g.ChangedSince(ctx, sha, []string{"internal"})
	if err != nil || strings.Join(changed, ",") != "internal/b.go" {
		t.Errorf("changedSince: %v %v", changed, err)
	}
	names, err := g.DiffNames(ctx, "origin/dev")
	slices.Sort(names)
	if err != nil || strings.Join(names, ",") != "docs/x.md,internal/b.go" {
		t.Errorf("diffNames: %v %v", names, err)
	}
	if err := g.Push(ctx, "feature/X-1"); err != nil {
		t.Fatal(err)
	}
	if out := sh(t, remote, "branch", "--list", "feature/X-1"); !strings.Contains(out, "feature/X-1") {
		t.Errorf("push no llegó al remoto: %q", out)
	}
	url, err := g.RemoteURL(ctx)
	if err != nil || url == "" {
		t.Errorf("remote url: %q %v", url, err)
	}
	if u := g.UserName(ctx); u != "Ana Dev" {
		t.Errorf("usuario: %q", u)
	}
}

func TestProtectedPush(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	g.Protected = []string{"main", "master", "dev"}
	if err := g.Push(context.Background(), "dev"); err == nil {
		t.Error("bflow no empuja ramas protegidas")
	}
}

func TestParseRepo(t *testing.T) {
	cases := map[string]string{
		"https://github.com/acme/acme-api.git": "github.com acme/acme-api",
		"git@github.com:acme/acme-web.git":     "github.com acme/acme-web",
		"ssh://git@github.com/innobytes/bflow": "github.com innobytes/bflow",
		"https://gitea.acme.io/team/app":       "gitea.acme.io team/app",
	}
	for in, want := range cases {
		host, repo, ok := ParseRemote(in)
		if !ok || host+" "+repo != want {
			t.Errorf("ParseRemote(%q) = %q %q %v", in, host, repo, ok)
		}
	}
	if _, _, ok := ParseRemote("/tmp/remote.git"); ok {
		t.Error("una ruta local no es un host remoto")
	}
}

// Commit toma solo las rutas pedidas, aunque haya otras cosas en stage.
func TestCommitOnlyPaths(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	write(t, work, "specs/API-1-x/spec.md", "# spec\n")
	write(t, work, "internal/a.go", "package a // del implementer\n")
	sh(t, work, "add", "internal/a.go")

	done, err := g.Commit(ctx, []string{"specs/API-1-x/spec.md"}, "docs: API-1 spec")
	if err != nil || !done {
		t.Fatalf("commit: %v %v", done, err)
	}
	if files := sh(t, work, "show", "--name-only", "--format=%s", "HEAD"); files != "docs: API-1 spec\n\nspecs/API-1-x/spec.md" {
		t.Errorf("el commit trae otras cosas:\n%s", files)
	}
	if st := sh(t, work, "status", "--porcelain"); st != "M  internal/a.go" {
		t.Errorf("lo que estaba en stage sigue ahí: %q", st)
	}
	if done, err := g.Commit(ctx, []string{"specs/API-1-x/spec.md"}, "docs: otra vez"); done || err != nil {
		t.Errorf("sin cambios no hay commit: %v %v", done, err)
	}
}

// R6: DiffLines suma agregadas y borradas de base...HEAD; un binario cuenta 0.
func TestDiffLines(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	if _, err := g.EnsureBranch(ctx, "feature/X-2", "dev"); err != nil {
		t.Fatal(err)
	}
	if n, err := g.DiffLines(ctx, "origin/dev"); err != nil || n != 0 {
		t.Fatalf("sin cambios: %d %v", n, err)
	}
	write(t, work, "internal/b.go", "package a\nvar B = 1\n") // +2
	write(t, work, "README.md", "hola\nmás\n")                // +1
	sh(t, work, "rm", "internal/a.go")                        // -1
	write(t, work, "img.bin", "\x00\x01\x02\x00")             // binario: 0
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "cambios")
	n, err := g.DiffLines(ctx, "origin/dev")
	if err != nil || n != 4 {
		t.Errorf("DiffLines = %d, %v; quiero 4 (2 + 1 + 1, binario 0)", n, err)
	}
	if _, err := g.DiffLines(ctx, "origin/no-existe"); err == nil {
		t.Error("una base que no existe es un error")
	}
}

// R11: DiffBinaries lista solo los binarios del diff base...HEAD.
func TestDiffBinaries(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	if _, err := g.EnsureBranch(ctx, "feature/X-3", "dev"); err != nil {
		t.Fatal(err)
	}
	if got, err := g.DiffBinaries(ctx, "origin/dev"); err != nil || len(got) != 0 {
		t.Fatalf("sin cambios: %v %v", got, err)
	}
	write(t, work, "internal/b.go", "package a\nvar B = 1\n")
	write(t, work, "img/logo.png", "\x89PNG\x00\x01\x02\x00")
	write(t, work, "sin-extension", "\x00\x00\x01\x00")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "cambios")
	got, err := g.DiffBinaries(ctx, "origin/dev")
	slices.Sort(got)
	if err != nil || !slices.Equal(got, []string{"img/logo.png", "sin-extension"}) {
		t.Errorf("DiffBinaries = %v, %v; quiero los dos binarios y no el .go", got, err)
	}
	if _, err := g.DiffBinaries(ctx, "origin/no-existe"); err == nil {
		t.Error("una base que no existe es un error")
	}
}

func TestDiffKeptSkipsDeleted(t *testing.T) {
	work, _ := fixture(t)
	ctx := context.Background()
	g := &Git{Dir: work, Remote: "origin"}
	write(t, work, "internal/b.go", "package a\n")
	write(t, work, "README.md", "cambio\n")
	sh(t, work, "rm", "internal/a.go")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "x")
	got, err := g.DiffKept(ctx, "origin/dev", nil)
	slices.Sort(got)
	if err != nil || strings.Join(got, ",") != "README.md,internal/b.go" {
		t.Errorf("diffKept: %v %v", got, err)
	}
}

func TestDiffAdded(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	if _, err := g.EnsureBranch(ctx, "feature/X-4", "dev"); err != nil {
		t.Fatal(err)
	}
	write(t, work, "internal/b.go", "package a\nvar x = 1\nvar y = 2\nvar z = 3\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "uno")
	sh(t, work, "push", "origin", "HEAD:refs/heads/dev")
	sh(t, work, "fetch", "origin")

	// segundo commit: b.go con una línea nueva, una borrada y otra nueva al final; a.go con una línea; un binario
	write(t, work, "internal/b.go", "package a\n// T3: según R4\nvar x = 1\nvar z = 3\nvar w = 4\n")
	write(t, work, "internal/a.go", "package a\nvar A = 1\n")
	write(t, work, "img/logo.png", "\x89PNG\x00\x01\x02\x00")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "dos")

	got, err := g.DiffAdded(ctx, "origin/dev", []string{"internal", "img"})
	if err != nil {
		t.Fatal(err)
	}
	want := []vcs.AddedLine{
		{Path: "internal/a.go", Line: 2, Text: "var A = 1"},
		{Path: "internal/b.go", Line: 2, Text: "// T3: según R4"},
		{Path: "internal/b.go", Line: 5, Text: "var w = 4"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("DiffAdded = %v\nquiero %v", got, want)
	}
	if only, _ := g.DiffAdded(ctx, "origin/dev", []string{"internal/a.go"}); len(only) != 1 {
		t.Errorf("el filtro de rutas no aplicó: %v", only)
	}
	if _, err := g.DiffAdded(ctx, "origin/no-existe", nil); err == nil {
		t.Error("una base que no existe es un error")
	}
}

func TestDiffAddedPlusPlusLine(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	if _, err := g.EnsureBranch(ctx, "feature/X-5", "dev"); err != nil {
		t.Fatal(err)
	}
	sh(t, work, "push", "origin", "HEAD:refs/heads/dev")
	sh(t, work, "fetch", "origin")
	write(t, work, "internal/a.go", "package a\n++ x\nvar C = 1\n")
	write(t, work, "internal/b.go", "package b\nvar D = 2\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "uno")

	got, err := g.DiffAdded(ctx, "origin/dev", []string{"internal"})
	if err != nil {
		t.Fatal(err)
	}
	want := []vcs.AddedLine{
		{Path: "internal/a.go", Line: 2, Text: "++ x"},
		{Path: "internal/a.go", Line: 3, Text: "var C = 1"},
		{Path: "internal/b.go", Line: 1, Text: "package b"},
		{Path: "internal/b.go", Line: 2, Text: "var D = 2"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("DiffAdded = %v\nquiero %v", got, want)
	}
}

func TestCommits(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	sh(t, work, "checkout", "-b", "feature/X-1-demo", "origin/dev")
	write(t, work, "internal/a_test.go", "package a\n")
	write(t, work, "docs/nota.md", "x\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "prueba")
	first := sh(t, work, "rev-parse", "HEAD")
	write(t, work, "internal/a.go", "package a // fix\n")
	sh(t, work, "commit", "-am", "fix")
	second := sh(t, work, "rev-parse", "HEAD")

	sh(t, work, "checkout", "-b", "lateral", first)
	write(t, work, "lateral.txt", "l\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "lateral")
	lateral := sh(t, work, "rev-parse", "HEAD")
	sh(t, work, "checkout", "feature/X-1-demo")
	sh(t, work, "merge", "--no-ff", "-m", "merge", "lateral")
	merge := sh(t, work, "rev-parse", "HEAD")

	got, err := g.Commits(ctx, "origin/dev")
	if err != nil {
		t.Fatal(err)
	}
	// Los dos últimos pueden empatar en segundos: solo se fija que el ancestro va primero.
	if len(got) != 3 || got[0] != first || !slices.Contains(got, second) || !slices.Contains(got, lateral) {
		t.Errorf("del más viejo al más nuevo y sin merges: %v, want %v primero y luego %v y %v", got, first, second, lateral)
	}
	if slices.Contains(got, merge) {
		t.Error("un merge no es evidencia")
	}
	if none, err := g.Commits(ctx, "HEAD"); err != nil || len(none) != 0 {
		t.Errorf("rango vacío: %v %v", none, err)
	}
}

func TestCommitKeptAndMergeBase(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	fork := sh(t, work, "rev-parse", "origin/dev")
	sh(t, work, "checkout", "-b", "feature/X-2-demo", "origin/dev")
	write(t, work, "internal/a_test.go", "package a\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "agrega")
	added := sh(t, work, "rev-parse", "HEAD")
	sh(t, work, "rm", "internal/a_test.go")
	sh(t, work, "commit", "-m", "borra")
	removed := sh(t, work, "rev-parse", "HEAD")

	if got, err := g.CommitKept(ctx, added); err != nil || !slices.Equal(got, []string{"internal/a_test.go"}) {
		t.Errorf("CommitKept del que agrega: %v %v", got, err)
	}
	if got, err := g.CommitKept(ctx, removed); err != nil || len(got) != 0 {
		t.Errorf("CommitKept del que solo borra: %v %v", got, err)
	}
	if mb, err := g.MergeBase(ctx, "dev"); err != nil || mb != fork {
		t.Errorf("MergeBase con base: %q %v, want %q", mb, err, fork)
	}
	if _, err := g.MergeBase(ctx, "no-existe"); err == nil {
		t.Error("sin rama principal resoluble debe fallar")
	}
}

func TestWorktreeRemoveMissingDir(t *testing.T) {
	work, _ := fixture(t)
	g := &Git{Dir: work}
	wt := filepath.Join(filepath.Dir(work), "wt-gone")
	ctx := context.Background()
	if err := g.WorktreeAdd(ctx, wt, "HEAD"); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	if err := g.WorktreeRemove(ctx, wt); err != nil {
		t.Errorf("sin directorio basta la poda: %v", err)
	}
	if list := sh(t, work, "worktree", "list"); strings.Contains(list, "wt-gone") {
		t.Errorf("el worktree sigue listado:\n%s", list)
	}
}

// La rama nueva no sigue a la base: con upstream origin/dev, un "sync" del
// editor empujaría la feature directo a dev sin PR.
func TestEnsureBranchDoesNotTrackBase(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	if _, err := g.EnsureBranch(context.Background(), "feature/X-1-demo", "dev"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "feature/X-1-demo@{upstream}")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Errorf("la rama sigue a %s", strings.TrimSpace(string(out)))
	}
}

func TestEnsureWorktreeLifecycle(t *testing.T) {
	work, remote := fixture(t)
	g := New(work)
	ctx := context.Background()
	dir := filepath.Join(filepath.Dir(work), "work-x1")

	how, path, err := g.EnsureWorktree(ctx, dir, "feature/X-1-demo", "dev")
	if err != nil || how != "created" || path != dir {
		t.Fatalf("crear: %s %s %v", how, path, err)
	}
	if br := sh(t, dir, "rev-parse", "--abbrev-ref", "HEAD"); br != "feature/X-1-demo" {
		t.Errorf("rama del worktree %s", br)
	}
	if br := sh(t, work, "rev-parse", "--abbrev-ref", "HEAD"); br != "main" {
		t.Errorf("el árbol principal cambió a %s", br)
	}
	if sh(t, dir, "merge-base", "HEAD", "origin/dev") != sh(t, work, "rev-parse", "origin/dev") {
		t.Error("el worktree sale de dev")
	}

	// Ya existe: se retoma donde esté, aunque se pida en otra carpeta.
	how, path, err = g.EnsureWorktree(ctx, filepath.Join(filepath.Dir(work), "otra"), "feature/X-1-demo", "dev")
	// Misma carpeta en disco: en Windows git puede darla con el nombre largo y
	// TEMP con el corto 8.3 (RUNNER~1 en el CI).
	if err != nil || how != "resumed" || !sameFile(path, dir) {
		t.Errorf("retomar: %s %s %v", how, path, err)
	}

	// Rama solo en el remoto: el worktree la sigue.
	other := filepath.Join(filepath.Dir(work), "other")
	sh(t, filepath.Dir(work), "clone", remote, other)
	sh(t, other, "checkout", "-b", "feature/X-2-otra", "origin/dev")
	sh(t, other, "push", "origin", "feature/X-2-otra")
	dir2 := filepath.Join(filepath.Dir(work), "work-x2")
	if how, _, err := g.EnsureWorktree(ctx, dir2, "feature/X-2-otra", "dev"); err != nil || how != "tracked" {
		t.Errorf("trackear: %s %v", how, err)
	}

	if !g.Tracked(ctx, "README.md") || g.Tracked(ctx, "no-existe.md") {
		t.Error("Tracked")
	}

	// Con cambios sin commitear no se quita (sin --force); limpio, sí.
	write(t, dir, "internal/a.go", "package a // cambio\n")
	if err := g.RemoveWorktree(ctx, dir); err == nil {
		t.Fatal("quitó un worktree con cambios")
	}
	if _, err := os.Stat(filepath.Join(dir, "internal", "a.go")); err != nil {
		t.Fatalf("el cambio se perdió: %v", err)
	}
	sh(t, dir, "checkout", "--", "internal/a.go")
	if err := g.RemoveWorktree(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("el worktree sigue: %v", err)
	}
}

func TestFileTimes(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	commit := func(date, msg, file string) {
		t.Helper()
		sh(t, work, "add", file)
		cmd := exec.Command("git", "commit", "-m", msg)
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
			"GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("commit: %v\n%s", err, out)
		}
	}
	write(t, work, "specs/A-1-x/memory.md", "## Trampas\n- a\n")
	commit("2026-01-10T10:00:00Z", "a", "specs/A-1-x/memory.md")
	write(t, work, "specs/B-2-y/memory.md", "## Trampas\n- b\n")
	commit("2026-03-20T10:00:00Z", "b", "specs/B-2-y/memory.md")
	write(t, work, "specs/A-1-x/memory.md", "## Trampas\n- a2\n")
	commit("2026-05-05T10:00:00Z", "a otra vez", "specs/A-1-x/memory.md")
	write(t, work, "specs/C-3-z/memory.md", "## Trampas\n- sin commit\n")

	got, err := g.FileTimes(context.Background(), "specs/*/memory.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("solo los archivos con commit, con rutas con /: %v", got)
	}
	for path, want := range map[string]string{"specs/A-1-x/memory.md": "2026-05-05T10:00:00Z", "specs/B-2-y/memory.md": "2026-03-20T10:00:00Z"} {
		if gt := got[path]; gt.UTC().Format("2006-01-02T15:04:05Z") != want {
			t.Errorf("%s: %v, want %s (gana el último commit)", path, gt, want)
		}
	}
}

func sameFile(a, b string) bool {
	sa, errA := os.Stat(a)
	sb, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(sa, sb)
}

func TestDiffModified(t *testing.T) {
	work, _ := fixture(t)
	ctx := context.Background()
	g := &Git{Dir: work, Remote: "origin"}
	write(t, work, "gone.txt", "uno\ndos\ntres\n")
	write(t, work, "moved.txt", "alfa\nbeta\ngamma\ndelta\n")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "base")
	sh(t, work, "push", "origin", "HEAD:dev")

	write(t, work, "README.md", "cambio\n")
	write(t, work, "added.txt", "nuevo\n")
	sh(t, work, "rm", "gone.txt")
	sh(t, work, "mv", "moved.txt", "moved2.txt")
	sh(t, work, "add", ".")
	sh(t, work, "commit", "-m", "x")
	got, err := g.DiffModified(ctx, "origin/dev")
	if err != nil || !slices.Equal(got, []string{"README.md"}) {
		t.Errorf("DiffModified = %v, %v; quiero solo README.md (ni agregado, ni borrado, ni renombrado)", got, err)
	}
}

// WorktreeDirty ve los cambios del worktree que se le pide, no los del árbol
// desde donde corre: modificados y sin seguimiento cuentan; los ignorados, no.
func TestWorktreeDirty(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	ctx := context.Background()
	dir := filepath.Join(filepath.Dir(work), "work-dirty")
	if _, _, err := g.EnsureWorktree(ctx, dir, "feature/X-9-sucio", "dev"); err != nil {
		t.Fatal(err)
	}
	if files, err := g.WorktreeDirty(ctx, dir); err != nil || len(files) != 0 {
		t.Fatalf("limpio: %v %v", files, err)
	}

	common := sh(t, work, "rev-parse", "--path-format=absolute", "--git-common-dir")
	write(t, common, "info/exclude", "ignorado.log\n")
	write(t, dir, "internal/a.go", "package a // cambio\n")
	write(t, dir, "sub/nuevo.txt", "x\n")
	write(t, dir, "ignorado.log", "x\n")
	files, err := g.WorktreeDirty(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if want := []string{"internal/a.go", "sub/nuevo.txt"}; !slices.Equal(files, want) {
		t.Errorf("dirty = %v, quería %v", files, want)
	}
	if files, err := g.WorktreeDirty(ctx, work); err != nil || len(files) != 0 {
		t.Errorf("el árbol principal está limpio, no se mezcla con el worktree: %v %v", files, err)
	}
	if _, err := g.WorktreeDirty(ctx, filepath.Join(dir, "no-existe")); err == nil {
		t.Error("una carpeta que no existe es un error, no 'limpio'")
	}
}

// Una rama inexistente no deja la carpeta padre creada.
func TestRestoreWorktreeMissingBranchLeavesNoDir(t *testing.T) {
	work, _ := fixture(t)
	g := New(work)
	parent := filepath.Join(filepath.Dir(work), "huerfana")
	_, err := g.RestoreWorktree(context.Background(), filepath.Join(parent, "x1"), "feature/no-existe")
	if err == nil {
		t.Fatal("debe fallar si la rama no existe")
	}
	if _, statErr := os.Stat(parent); statErr == nil {
		t.Errorf("quedó la carpeta padre %s", parent)
	}
}
