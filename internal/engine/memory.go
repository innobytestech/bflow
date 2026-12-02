package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/memory"
	"innobytes.tech/bflow/internal/store"
)

const memoryGlob = "specs/*/memory.md"

func (e *Engine) abs(rel string) string {
	return filepath.Join(e.Cfg.Root, filepath.FromSlash(rel))
}

func (e *Engine) fileExists(rel string) bool {
	_, err := os.Stat(e.abs(rel))
	return err == nil
}

// regularFile cuenta solo un archivo regular dentro del repo.
func (e *Engine) regularFile(rel string) bool {
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	fi, err := os.Stat(e.abs(rel))
	return err == nil && fi.Mode().IsRegular()
}

// Memory arma la memoria del repo con los fragmentos specs/*/memory.md. section
// "" son todas; si no es una clave válida falla listando las válidas. Las
// viñetas cuyas rutas ya no existen se descartan y se listan después del
// envoltorio; las que tienen algunas rutas inexistentes se marcan.
func (e *Engine) Memory(ctx context.Context, section string) (text string, lines int, err error) {
	if section != "" {
		ok := false
		keys := make([]string, 0, len(memory.Sections))
		for _, s := range memory.Sections {
			keys = append(keys, s.Key)
			ok = ok || s.Key == section
		}
		if !ok {
			return "", 0, &flow.Rejection{Code: "not_found", Reason: fmt.Sprintf("la sección %q no existe; las válidas son: %s", section, strings.Join(keys, ", "))}
		}
	}
	matches, _ := filepath.Glob(e.abs(memoryGlob))
	var times map[string]time.Time
	if e.Git != nil {
		times, _ = e.Git.FileTimes(ctx, memoryGlob)
	}
	type item struct {
		rel  string
		time time.Time
		ok   bool
	}
	items := make([]item, 0, len(matches))
	for _, m := range matches {
		r, err := filepath.Rel(e.Cfg.Root, m)
		if err != nil {
			continue
		}
		rel := filepath.ToSlash(r)
		t, ok := times[rel]
		items = append(items, item{rel, t, ok})
	}
	// Lo que no está en git cuenta como lo más nuevo; el empate se rompe por
	// nombre de carpeta descendente.
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.ok != b.ok {
			return !a.ok
		}
		if a.ok && !a.time.Equal(b.time) {
			return a.time.After(b.time)
		}
		return a.rel > b.rel
	})
	var frags []memory.Fragment
	for _, it := range items {
		b, err := os.ReadFile(e.abs(it.rel))
		if err != nil {
			continue
		}
		id := memory.IDFromDir(filepath.Base(filepath.Dir(it.rel)))
		if id == "" {
			continue
		}
		frags = append(frags, memory.Parse(id, b))
	}
	frags, dropped := memory.Prune(frags, e.regularFile)
	text, lines = memory.Assemble(frags, section, memory.MaxLines)
	if d := memory.DroppedText(dropped, section, memory.MaxLines-lines); d != "" {
		text = strings.TrimRight(text, "\n") + "\n\n" + d
	}
	return text, lines, nil
}

// memoryInvalid rechaza el DONE del documenter si el fragmento de memoria falta
// o no cumple el formato; el hotfix no la exige (si existe, se valida). Lee el disco: `uncommitted` ya exige que esté commiteado.
func (e *Engine) memoryInvalid(rec *store.Record) *flow.Rejection {
	mp := flow.MemoryPath(rec.Flow.ID, rec.Flow.Slug)
	b, err := os.ReadFile(e.abs(mp))
	if err != nil && rec.Flow.Lane == flow.Hotfix {
		return nil
	}
	if err != nil {
		var tpl []string
		for _, s := range memory.Sections {
			tpl = append(tpl, "## "+s.Title)
		}
		return &flow.Rejection{Code: "memory_missing", Reason: "falta el fragmento de memoria de la tarea. Escribe " + mp + ", commitéalo y reporta DONE otra vez, con estas secciones (puedes dejarlas vacías):\n" +
			strings.Join(tpl, "\n- ...\n") + "\n- ..."}
	}
	if probs := memory.Validate(b); len(probs) > 0 {
		return &flow.Rejection{Code: "memory_invalid", Reason: mp + " no cumple el formato:\n- " + strings.Join(probs, "\n- ") + "\nCorrígelo y reporta DONE otra vez."}
	}
	return nil
}
