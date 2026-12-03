package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/guard"
	"innobytes.tech/bflow/internal/review"
	"innobytes.tech/bflow/internal/store"
)

// docsReport es el reporte del documenter con las rutas de ## Docs sin cambio.
const docsReport = "reports/docs.md"

// diffBase es la rama contra la que se compara el trabajo de la tarea
// (remote/base), o "" si no hay.
func (e *Engine) diffBase() string {
	base := e.Cfg.VCS.BaseBranch
	if base != "" && e.Cfg.VCS.Remote != "" {
		base = e.Cfg.VCS.Remote + "/" + base
	}
	return base
}

// reviewMap lee el review-map de la tarea; ok es false si todavía no existe.
func (e *Engine) reviewMap(id string) (m review.Map, ok bool) {
	b, err := e.Store.ReadFile(id, artifacts["review-map"])
	if err != nil {
		return m, false
	}
	return review.ParseMap(string(b)), true
}

// qualityEntered es cuándo la tarea entró a quality por última vez; las
// lecturas anteriores son de otra ronda.
func (e *Engine) qualityEntered(id string) time.Time {
	log, err := e.Store.Log(id)
	if err != nil {
		return time.Time{}
	}
	for i := len(log) - 1; i >= 0; i-- {
		if log[i].To == flow.Quality && log[i].From != flow.Quality {
			return log[i].TS
		}
	}
	return time.Time{}
}

// reviewCoverage mide lo que leyó el reviewer desde la última entrada a quality
// contra el diff de la rama (R6). hasMap dice si el review-map existe. Si git
// falla o no hay base, la cobertura queda sin medir.
func (e *Engine) reviewCoverage(ctx context.Context, id string) (cov review.Coverage, m review.Map, hasMap bool) {
	m, hasMap = e.reviewMap(id)
	base := e.diffBase()
	if e.Git == nil {
		return cov, m, hasMap
	}
	diff, err := e.Git.DiffNames(ctx, base)
	if err != nil {
		return cov, m, hasMap
	}
	lines, err := e.Git.DiffLines(ctx, base)
	if err != nil {
		return cov, m, hasMap
	}
	for i := range diff {
		diff[i] = strings.ReplaceAll(diff[i], `\`, "/")
	}
	var reads []review.Read
	if b, err := e.Store.ReadFile(id, review.ReadsFile); err == nil {
		since := e.qualityEntered(id)
		for _, r := range review.ParseReads(strings.NewReader(string(b))) {
			if !r.TS.Before(since) {
				reads = append(reads, r)
			}
		}
	}
	isTest := func(p string) bool { return guard.MatchesTest(e.Cfg.Guard.TestPatterns, p) }
	binary, err := e.Git.DiffBinaries(ctx, base)
	if err != nil {
		binary = nil // R11: se mide sin exentar binarios
	}
	for i := range binary {
		binary[i] = strings.ReplaceAll(binary[i], `\`, "/")
	}
	return review.Measure(diff, lines, reads, m.Red, isTest, binary), m, hasMap
}

// isReviewer dice si el agente del reporte es el reviewer (con o sin prefijo).
func isReviewer(agent string) bool {
	return strings.TrimPrefix(agent, flow.SubagentPrefix) == "reviewer"
}

// reviewIncomplete arma el rechazo de APPROVED cuando falta cobertura o formato
// en el review-map (R7, R8); nil si no falta nada.
func reviewIncomplete(cov review.Coverage, m review.Map, hasMap bool, base string, requireAll bool) *flow.Rejection {
	if !hasMap {
		return nil
	}
	var blocks []string
	if cov.Measured && len(cov.RedMissing) > 0 {
		blocks = append(blocks, "El review-map marca como 🔴 archivos del diff que no abriste:\n- "+strings.Join(cov.RedMissing, "\n- ")+
			"\nÁbrelos (Read o `git diff -- <ruta>`) antes de aprobar.")
	}
	if cov.Measured && len(cov.PendingLogic) > 0 && !requireAll {
		blocks = append(blocks, "Archivos de código del diff que no abriste (lógica, no pruebas ni docs):\n- "+strings.Join(cov.PendingLogic, "\n- ")+
			"\nÁbrelos (Read o `git diff -- <ruta>`) antes de aprobar.")
	}
	// Sin requireAll, solo la lógica sin abrir bloquea (arriba); las pruebas y
	// docs sin abrir los lista el walkthrough en la cobertura del reviewer.
	if requireAll && cov.Measured && len(cov.Pending) > 0 {
		if base == "" {
			base = "<base>"
		}
		shown, more := cov.Pending, 0
		if len(shown) > 20 {
			shown, more = shown[:20], len(shown)-20
		}
		b := "Archivos del diff (código y pruebas) que no abriste:\n- " + strings.Join(shown, "\n- ")
		if more > 0 {
			b += fmt.Sprintf("\n- y %d más", more)
		}
		b += "\nÁbrelos con Read o `git diff " + base + "...HEAD -- <ruta>`"
		if cov.DiffLines < review.WholeDiffMax {
			b += "; con menos de 1,500 líneas basta un `git diff " + base + "...HEAD` completo"
		}
		blocks = append(blocks, b+".")
	}
	if len(m.RedNoPath) > 0 {
		blocks = append(blocks, "Estas viñetas 🔴 no empiezan con la ruta del archivo en backticks (`ruta`: razón):\n- "+strings.Join(m.RedNoPath, "\n- "))
	}
	if len(m.RedNoExits) > 0 {
		blocks = append(blocks, "Estas viñetas 🔴 no dicen qué caminos de salida revisaste (falta `caminos:` o está vacío/de relleno como `ninguno`); agrega debajo `- caminos: <archivo:línea y estado que deja>` o `- caminos: sin ramas nuevas`:\n- "+strings.Join(m.RedNoExits, "\n- "))
	}
	if len(m.QuestionTells) > 0 {
		blocks = append(blocks, "Estas opciones de `## Preguntas de producto` delatan cuál hace el código; reescríbelas neutras, sin marcas ni menciones al código:\n- "+strings.Join(m.QuestionTells, "\n- "))
	}
	var globs []string
	for _, d := range m.Docs {
		if strings.ContainsAny(d, "*|?[") {
			globs = append(globs, d)
		}
	}
	if len(globs) > 0 {
		blocks = append(blocks, "Estas rutas de `## Docs` son patrones; bflow no los expande. Lista cada archivo con su ruta literal:\n- "+strings.Join(globs, "\n- "))
	}
	if !m.HasDocs {
		blocks = append(blocks, "El review-map no tiene la sección `## Docs`: lista ahí, una por viñeta con la ruta en backticks, la documentación que este cambio debe tocar.")
	}
	if len(blocks) == 0 {
		return nil
	}
	return &flow.Rejection{Code: "review_incomplete",
		Reason: "la revisión está incompleta:\n" + strings.Join(blocks, "\n") + "\nCorrígelo y reporta APPROVED otra vez."}
}

// docsPending arma el rechazo del documenter cuando una ruta de ## Docs ni
// cambió en la rama ni consta en reports/docs.md (R15); nil si no aplica.
func (e *Engine) docsPending(ctx context.Context, id string) *flow.Rejection {
	m, ok := e.reviewMap(id)
	base := e.diffBase()
	if !ok || len(m.Docs) == 0 || e.Git == nil {
		return nil
	}
	diff, err := e.Git.DiffNames(ctx, base)
	if err != nil {
		return nil
	}
	for i := range diff {
		diff[i] = strings.ReplaceAll(diff[i], `\`, "/")
	}
	var report string
	if b, err := e.Store.ReadFile(id, docsReport); err == nil {
		report = string(b)
	}
	pending := review.DocsPending(m.Docs, diff, report)
	if len(pending) == 0 {
		return nil
	}
	return &flow.Rejection{Code: "docs_pending", Reason: "el review-map lista en `## Docs` rutas que no cambiaron en la rama ni constan en " + docsReport + ":\n- " +
		strings.Join(pending, "\n- ") + "\nActualízalas, o agrega a " + docsReport + " una línea por cada una: - `ruta`: sin cambio: <motivo>. Después reporta DONE otra vez."}
}

// coverageEntry es el evento review_coverage de una corrida del reviewer (R12).
func (e *Engine) coverageEntry(id string, cov review.Coverage, agent string, round int) store.Entry {
	data := map[string]any{}
	if b, err := json.Marshal(cov); err == nil {
		_ = json.Unmarshal(b, &data)
	}
	data["round"] = round
	return store.Entry{TS: e.now(), ID: id, Event: "review_coverage", By: e.User, Agent: strings.TrimPrefix(agent, flow.SubagentPrefix), Data: data}
}

// lastCoverage es la cobertura del último review_coverage de la tarea.
func (e *Engine) lastCoverage(id string) (review.Coverage, bool) {
	log, err := e.Store.Log(id)
	if err != nil {
		return review.Coverage{}, false
	}
	for i := len(log) - 1; i >= 0; i-- {
		if log[i].Event != "review_coverage" {
			continue
		}
		var c review.Coverage
		if b, err := json.Marshal(log[i].Data); err == nil && json.Unmarshal(b, &c) == nil {
			return c, true
		}
	}
	return review.Coverage{}, false
}

// changelogRequired rechaza el DONE del documenter cuando el diff toca
// flow.public_paths y el changelog para consumidores no cambió (ni en commits
// ni sin commitear), salvo exención humana (unblock --no-changelog).
func (e *Engine) changelogRequired(ctx context.Context, rec *store.Record) *flow.Rejection {
	cfg := e.flowCfg()
	base := e.diffBase()
	if len(cfg.PublicPaths) == 0 || e.Git == nil || base == "" {
		return nil
	}
	diff, err := e.Git.DiffNames(ctx, base)
	if err != nil {
		return nil
	}
	touched := review.PublicTouched(diff, cfg.PublicPaths)
	if len(touched) == 0 {
		return nil
	}
	cl := cfg.ChangelogPath(rec.Flow.ID, rec.Flow.Slug)
	for _, f := range diff {
		if strings.ReplaceAll(f, `\`, "/") == cl {
			return nil
		}
	}
	if dirty, err := e.Git.Dirty(ctx, []string{cl}); err == nil && len(dirty) > 0 {
		return nil
	}
	if e.changelogExempt(rec.Flow.ID) {
		return nil
	}
	return &flow.Rejection{Code: "changelog_required", Reason: "el diff toca salida pública (flow.public_paths) y el changelog para consumidores no cambió:\n- " +
		strings.Join(touched, "\n- ") + "\nEscribe " + cl + " con lo que cambia para quien usa el producto y reporta DONE otra vez. " +
		"Si no hace falta, reporta BLOCKED con el motivo; una persona puede eximirlo con `bflow unblock " + rec.Flow.ID + " --no-changelog --note \"<motivo>\"`."}
}

// changelogExempt: hay un unblock --no-changelog posterior a la última entrada
// a documenting (el propio unblock que regresa a la fase no cuenta como entrada).
func (e *Engine) changelogExempt(id string) bool {
	log, err := e.Store.Log(id)
	if err != nil {
		return false
	}
	entered := -1
	for i, en := range log {
		if en.To == flow.Documenting && en.Event != string(flow.EvUnblock) {
			entered = i
		}
	}
	for i := len(log) - 1; i > entered; i-- {
		if log[i].Event == string(flow.EvUnblock) && log[i].Data["no_changelog"] == true {
			return true
		}
	}
	return false
}

// NarrativeComments lista los comentarios agregados en el diff contra la base
// que narran la tarea. Devuelve nil si la regla está apagada, si no hay git o
// base, o si git falla (igual que changelogRequired).
func (e *Engine) NarrativeComments(ctx context.Context, id string) []string {
	cfg := e.flowCfg()
	base := e.diffBase()
	if !cfg.NarrativeComments || e.Git == nil || base == "" {
		return nil
	}
	added, err := e.Git.DiffAdded(ctx, base, e.Cfg.Check.CodePaths)
	if err != nil {
		return nil
	}
	found, err := review.NarrativeComments(added, id, cfg.CommentPatterns)
	if err != nil {
		return nil
	}
	return found
}

// narrativeRejection es el rechazo de DONE con hasta 20 hallazgos.
func narrativeRejection(found []string) *flow.Rejection {
	const max = 20
	shown := found
	if len(shown) > max {
		shown = shown[:max]
	}
	list := strings.Join(shown, "\n")
	if n := len(found) - len(shown); n > 0 {
		list += fmt.Sprintf("\ny %d más", n)
	}
	return &flow.Rejection{Code: "narrative_comment", Reason: "hay comentarios agregados que narran la tarea:\n" + list +
		"\nUn comentario explica el por qué que el código no deja ver; lo de la tarea, la spec o lo validado va en reports/impl.md. " +
		"Quítalo o reescríbelo, commitea y reporta DONE otra vez. Si el patrón no aplica a este repo, ajusta flow.comment_patterns o apaga flow.narrative_comments."}
}
