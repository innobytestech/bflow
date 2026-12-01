package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/store"
)

// MaxNudges son las veces que bflow hace seguir a un agente que terminó sin
// reportar. Después bloquea la tarea para que decida una persona.
const MaxNudges = 2

// Nudge decide qué pasa cuando un agente de bflow termina. Un fin de turno
// sin reporte no prueba que el trabajo terminó: si el agente trabaja en la
// fase actual y no reportó, devuelve la instrucción para que siga. Al agotar
// los intentos bloquea la tarea y devuelve "" para dejarlo terminar.
func (e *Engine) Nudge(ctx context.Context, agent string) (string, error) {
	id, err := e.Active(ctx)
	if err != nil {
		return "", nil // sin tarea en curso no hay a quién atribuirlo
	}
	fc := e.flowCfg()
	var (
		reason string
		block  bool
		n      int
	)
	_, err = e.Store.Update(id, func(rec *store.Record, exists bool) error {
		if !exists {
			return store.ErrNotFound
		}
		s := rec.Flow
		if agent == flow.ScoutAgent {
			if s.Scout != flow.ScoutPending || s.Phase == flow.Blocked {
				return nil
			}
		} else {
			if s.Gate != nil || !slices.Contains(fc.Agents[s.Phase], agent) {
				return nil
			}
			if _, reported := s.Reports[agent]; reported {
				return nil
			}
		}
		if rec.Nudges == nil {
			rec.Nudges = map[string]int{}
		}
		n = rec.Nudges[agent] + 1
		if n > MaxNudges {
			block = true
			return nil
		}
		rec.Nudges[agent] = n
		reason = e.nudgeReason(*rec, agent, n)
		return nil
	})
	if errors.Is(err, store.ErrNotFound) {
		return "", nil
	}
	if err != nil || (reason == "" && !block) {
		return "", err
	}
	_ = e.Store.Append(store.Entry{TS: e.now(), ID: id, Event: "nudge", Agent: agent, By: e.User, Data: map[string]any{"n": n}})
	if block {
		note := fmt.Sprintf("%s terminó %d veces sin reportar a bflow. Revisa su trabajo; para relanzarlo: bflow unblock %s", agent, n, id)
		_, err := e.Block(ctx, id, note)
		return "", err
	}
	return reason, nil
}

func (e *Engine) nudgeReason(rec store.Record, agent string, n int) string {
	s := rec.Flow
	if agent == flow.ScoutAgent {
		return fmt.Sprintf("Terminaste sin reportar a bflow (aviso %d de %d). Si ya acabaste, reporta con `bflow report %s --agent scout --verdict DONE --stdin` (contenido por stdin, 40 líneas como máximo). Si no, sigue con tu parte.\nTu respuesta final es solo la salida de `bflow report`.",
			n, MaxNudges, s.ID)
	}
	vs := flow.Verdicts(s.Phase)
	names := make([]string, len(vs))
	for i, v := range vs {
		names[i] = string(v)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Terminaste sin reportar a bflow (aviso %d de %d). Si ya acabaste, corre `bflow report %s --agent %s --verdict %s`.",
		n, MaxNudges, s.ID, agent, strings.Join(names, "|"))
	if s.Phase == flow.Implementing {
		if open := openTasks(e, rec); len(open) > 0 {
			b.WriteString(" Si no, sigue con lo pendiente en tasks:\n" + strings.Join(open, "\n"))
		}
	} else {
		b.WriteString(" Si no, sigue con tu parte.")
	}
	b.WriteString("\nTu respuesta final es solo la salida de `bflow report`.")
	return b.String()
}

// openTasks devuelve hasta 5 tareas abiertas sin la marca de handoff.
func openTasks(e *Engine, rec store.Record) []string {
	tasks, err := e.specSection(rec, "tasks")
	if err != nil {
		return nil
	}
	open, _ := classifyTasks(tasks)
	if len(open) > 5 {
		open = open[:5]
	}
	return open
}

// HandoffRe reconoce la marca de una tarea que el agente no puede hacer.
var HandoffRe = regexp.MustCompile(`(?i)\(requiere:\s*[^)\s][^)]*\)`)

// commentedLines marca las líneas que tocan un comentario HTML: ahí una tarea no cuenta.
func commentedLines(lines []string) []bool {
	hidden := make([]bool, len(lines))
	in := false
	for i, l := range lines {
		if in {
			hidden[i] = true
			if strings.Contains(l, "-->") {
				in = false
			}
			continue
		}
		if k := strings.Index(l, "<!--"); k >= 0 {
			hidden[i] = true
			in = !strings.Contains(l[k:], "-->")
		}
	}
	return hidden
}

// staleHandoff rechaza cerrar la gate si las tareas de la spec ya no son las que mostró al abrirse.
func staleHandoff(e *Engine, rec store.Record, g *flow.PendingGate) error {
	if strings.Join(handoffTasks(e, rec), "\n") == g.Note {
		return nil
	}
	return &flow.Rejection{Code: "handoff_stale", Reason: "las tareas con (requiere: ...) de la spec ya no son las que mostró la gate; pide un DONE nuevo del implementer para reabrirla"}
}

// classifyTasks separa las líneas "- [ ]" de Tasks: con la marca de handoff o sin ella.
func classifyTasks(tasks string) (open, handoff []string) {
	lines := strings.Split(strings.ReplaceAll(tasks, "\r\n", "\n"), "\n")
	hidden := commentedLines(lines)
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if hidden[i] || !strings.HasPrefix(t, "- [ ]") {
			continue
		}
		if HandoffRe.MatchString(t) {
			handoff = append(handoff, t)
		} else {
			open = append(open, t)
		}
	}
	return open, handoff
}

// handoffTasks devuelve todas las tareas abiertas con la marca de handoff.
func handoffTasks(e *Engine, rec store.Record) []string {
	tasks, err := e.specSection(rec, "tasks")
	if err != nil {
		return nil
	}
	_, h := classifyTasks(tasks)
	return h
}

// flipHandoff marca [x] las tareas con la marca dentro de Tasks y les agrega suffix.
func flipHandoff(spec, suffix string) (string, int) {
	lines := strings.Split(strings.ReplaceAll(spec, "\r\n", "\n"), "\n")
	in, n := false, 0
	hidden := commentedLines(lines)
	for i, l := range lines {
		if hidden[i] {
			continue
		}
		if strings.HasPrefix(l, "## ") {
			in = strings.EqualFold(strings.TrimSpace(l), "## Tasks")
			continue
		}
		t := strings.TrimSpace(l)
		if in && strings.HasPrefix(t, "- [ ]") && HandoffRe.MatchString(t) {
			lead := l[:strings.Index(l, "- [ ]")]
			lines[i] = lead + "- [x]" + strings.TrimRight(strings.TrimPrefix(t, "- [ ]"), " 	") + suffix
			n++
		}
	}
	return strings.Join(lines, "\n"), n
}

// markHandoff aplica flipHandoff al archivo de requisitos de rec.
func (e *Engine) markHandoff(rec store.Record, suffix string) (int, error) {
	path := e.specAbs(rec.Flow)
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	out, n := flipHandoff(string(raw), suffix)
	if n == 0 {
		return 0, nil
	}
	return n, store.WriteAtomic(path, []byte(out))
}
