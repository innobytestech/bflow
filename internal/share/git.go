package share

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// RefPrefix es el espacio de refs propio de bflow en el remoto. No son ramas:
// no aparecen en la lista de ramas, no disparan CI ni se clonan por defecto.
const RefPrefix = "refs/bflow/"

// teamRefs es donde se guardan localmente las refs de los demás al traerlas,
// aparte de la propia para no pisarla.
const teamRefs = "refs/bflow-team/"

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slug convierte el nombre de la persona en el último tramo de su ref:
// "Ana López" → "ana-lopez". Nunca usa el correo.
func Slug(name string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	s := slugRe.ReplaceAllString(r.Replace(strings.ToLower(strings.TrimSpace(name))), "-")
	return strings.Trim(s, "-")
}

// Git corre git en un repo.
type Git struct {
	Dir    string
	Remote string
}

func (g Git) run(ctx context.Context, stdin io.Reader, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = g.Dir
	cmd.Stdin = stdin
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// Publish deja files en un commit de RefPrefix+slug encima del anterior y lo
// empuja al remoto. Devuelve el commit. Sin remoto, solo crea la ref local.
func (g Git) Publish(ctx context.Context, slug string, files []File, msg string) (string, error) {
	if slug == "" {
		return "", errors.New("no se sabe quién publica: configura git user.name o BFLOW_USER")
	}
	ref := RefPrefix + slug
	if _, err := g.run(ctx, nil, nil, "check-ref-format", ref); err != nil {
		return "", fmt.Errorf("nombre de ref inválido %q", ref)
	}
	if g.Remote != "" {
		// La base es lo que ya está en el remoto, para que el push avance sin forzar.
		_, _ = g.run(ctx, nil, nil, "fetch", "--quiet", g.Remote, "+"+ref+":"+ref)
	}
	parent, _ := g.run(ctx, nil, nil, "rev-parse", "--verify", "--quiet", ref+"^{commit}")

	tmp, err := os.MkdirTemp("", "bflow-share-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	var paths strings.Builder
	for i, f := range files {
		p := filepath.Join(tmp, strconv.Itoa(i))
		if err := os.WriteFile(p, f.Data, 0o644); err != nil {
			return "", err
		}
		paths.WriteString(p + "\n")
	}
	var shas []string
	if len(files) > 0 {
		out, err := g.run(ctx, strings.NewReader(paths.String()), nil, "hash-object", "-w", "--stdin-paths")
		if err != nil {
			return "", err
		}
		shas = strings.Fields(out)
		if len(shas) != len(files) {
			return "", fmt.Errorf("git hash-object devolvió %d objetos para %d archivos", len(shas), len(files))
		}
	}
	// Un índice temporal arma el árbol sin tocar el índice ni el árbol de trabajo.
	index := []string{"GIT_INDEX_FILE=" + filepath.Join(tmp, "index")}
	var info strings.Builder
	for i, f := range files {
		fmt.Fprintf(&info, "100644 %s\t%s\n", shas[i], f.Path)
	}
	if _, err := g.run(ctx, strings.NewReader(info.String()), index, "update-index", "--add", "--index-info"); err != nil {
		return "", err
	}
	tree, err := g.run(ctx, nil, index, "write-tree")
	if err != nil {
		return "", err
	}
	if parent != "" {
		if old, err := g.run(ctx, nil, nil, "rev-parse", parent+"^{tree}"); err == nil && old == tree {
			return parent, g.push(ctx, ref) // nada cambió
		}
	}
	args := []string{"commit-tree", tree, "-m", msg}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	commit, err := g.run(ctx, nil, nil, args...)
	if err != nil {
		return "", err
	}
	if _, err := g.run(ctx, nil, nil, "update-ref", ref, commit); err != nil {
		return "", err
	}
	return commit, g.push(ctx, ref)
}

func (g Git) push(ctx context.Context, ref string) error {
	if g.Remote == "" {
		return nil
	}
	_, err := g.run(ctx, nil, nil, "push", "--quiet", "--no-verify", g.Remote, ref+":"+ref)
	return err
}

// Pull trae las refs de todo el equipo y materializa cada una en
// dest/<slug>/, salvo la propia. Devuelve los slugs traídos.
func (g Git) Pull(ctx context.Context, me, dest string) ([]string, error) {
	if g.Remote == "" {
		return nil, errors.New("sin remoto no hay de dónde traer el estado del equipo")
	}
	if _, err := g.run(ctx, nil, nil, "fetch", "--quiet", "--prune", g.Remote, "+"+RefPrefix+"*:"+teamRefs+"*"); err != nil {
		return nil, err
	}
	out, err := g.run(ctx, nil, nil, "for-each-ref", "--format=%(refname)", teamRefs)
	if err != nil {
		return nil, err
	}
	var got []string
	for _, ref := range strings.Fields(out) {
		slug := strings.TrimPrefix(ref, teamRefs)
		if slug == me || strings.ContainsAny(slug, `/\.`) {
			continue
		}
		dir := filepath.Join(dest, slug)
		if err := os.RemoveAll(dir); err != nil {
			return got, err
		}
		if err := g.materialize(ctx, ref, dir); err != nil {
			return got, fmt.Errorf("%s: %w", slug, err)
		}
		got = append(got, slug)
	}
	return got, nil
}

// materialize escribe el árbol de ref en dir con un solo git cat-file.
func (g Git) materialize(ctx context.Context, ref, dir string) error {
	out, err := g.run(ctx, nil, nil, "ls-tree", "-r", "-z", ref)
	if err != nil {
		return err
	}
	type blob struct{ sha, path string }
	var blobs []blob
	for _, e := range strings.Split(out, "\x00") {
		meta, p, ok := strings.Cut(e, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 3 || f[1] != "blob" {
			continue
		}
		clean := filepath.Clean(filepath.FromSlash(p))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			continue // una ruta que sale de dir no se escribe
		}
		blobs = append(blobs, blob{f[2], clean})
	}
	if len(blobs) == 0 {
		return os.MkdirAll(dir, 0o755)
	}
	var in strings.Builder
	for _, b := range blobs {
		in.WriteString(b.sha + "\n")
	}
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch")
	cmd.Dir = g.Dir
	cmd.Stdin = strings.NewReader(in.String())
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git cat-file: %w", err)
	}
	r := bufio.NewReader(bytes.NewReader(raw))
	for _, b := range blobs {
		head, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		f := strings.Fields(head)
		if len(f) != 3 {
			return fmt.Errorf("git cat-file: cabecera inesperada %q", head)
		}
		n, err := strconv.Atoi(f[2])
		if err != nil {
			return err
		}
		data := make([]byte, n)
		if _, err := io.ReadFull(r, data); err != nil {
			return err
		}
		if _, err := r.ReadByte(); err != nil { // el \n que separa objetos
			return err
		}
		p := filepath.Join(dir, b.path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
