package engine

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/metrics"
	"innobytes.tech/bflow/internal/output"
)

const (
	turnHuman = "human"
	turnAgent = "agent"
)

// waitingFor dice de quién es el turno de la tarea, qué espera y desde cuándo.
func waitingFor(v View) (turn, waiting string, since time.Time) {
	var phaseSince time.Time
	if v.Since != nil {
		phaseSince = *v.Since
	}
	switch {
	case v.Gate != "":
		return turnHuman, "gate " + v.Gate, v.GateSince
	case v.Blocked != "":
		return turnHuman, "desbloquear", phaseSince
	case v.Phase == flow.InReview:
		if v.PR != nil && v.PR.Number > 0 {
			return turnHuman, fmt.Sprintf("merge del PR #%d", v.PR.Number), phaseSince
		}
		return turnHuman, "merge", phaseSince
	case v.Phase == flow.Paused:
		return turnHuman, "reanudar", phaseSince
	case v.Next.Action == output.ActionSpawn:
		names := make([]string, len(v.Next.Agents))
		for i, a := range v.Next.Agents {
			names[i] = a.Agent
		}
		return turnAgent, "agentes: " + strings.Join(names, ", "), phaseSince
	}
	why := v.Next.Reason
	if why == "" {
		why = v.Next.Action
	}
	if r := []rune(why); len(r) > 40 {
		why = string(r[:40])
	}
	return turnAgent, why, phaseSince
}

// OpenCount cuenta las tareas que no están en done ni dropped.
func (e *Engine) OpenCount() int {
	recs, err := e.Store.List()
	if err != nil {
		return 0
	}
	n := 0
	for _, r := range recs {
		if r.Flow.Phase != flow.Done && r.Flow.Phase != flow.Dropped {
			n++
		}
	}
	return n
}

// SessionsPaint pinta las celdas de la tabla; nil o campos nil dejan texto plano.
type SessionsPaint struct {
	ID   func(id string) string
	Turn func(human bool, text string) string
}

// SessionsTable arma la tabla de tareas en curso; las columnas se alinean por
// el ancho del texto sin color.
func SessionsTable(views []View, now time.Time, p SessionsPaint) string {
	rows := make([][]string, 0, len(views)+1)
	rows = append(rows, []string{"ID", "CARRIL", "FASE", "TURNO", "ESPERA", "DESDE", "WORKTREE"})
	for _, v := range views {
		turn := "AGENTE"
		if v.Turn == turnHuman {
			turn = "TÚ"
		}
		since := "-"
		if v.WaitingSince != nil {
			since = metrics.Duration(max(now.Sub(*v.WaitingSince), 0))
		}
		wt := "-"
		if v.Worktree != "" {
			wt = baseName(v.Worktree)
		}
		rows = append(rows, []string{v.ID, string(v.Lane), string(v.Phase), turn, v.Waiting, since, wt})
	}
	width := make([]int, 7)
	for _, r := range rows {
		for i, c := range r {
			width[i] = max(width[i], utf8.RuneCountInString(c))
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "bflow: %d tareas en curso\n", len(views))
	for ri, r := range rows {
		for i, c := range r {
			shown := c
			if ri > 0 {
				switch {
				case i == 0 && p.ID != nil:
					shown = p.ID(c)
				case i == 3 && p.Turn != nil:
					shown = p.Turn(c == "TÚ", c)
				}
			}
			b.WriteString(shown)
			if i < len(r)-1 {
				b.WriteString(strings.Repeat(" ", width[i]-utf8.RuneCountInString(c)+2))
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// baseName es el último tramo de una ruta con / o \.
func baseName(p string) string {
	p = strings.TrimRight(p, `/\`)
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// SessionsNext es el next de `bflow status` sin ID con 2+ tareas en curso:
// pregunta con cuál sigue la persona.
func SessionsNext(views []View, now time.Time) output.Next {
	sorted := slices.Clone(views)
	slices.SortStableFunc(sorted, func(a, b View) int {
		if ah, bh := a.Turn == turnHuman, b.Turn == turnHuman; ah != bh {
			if ah {
				return -1
			}
			return 1
		}
		switch {
		case a.WaitingSince == nil && b.WaitingSince == nil:
			return 0
		case a.WaitingSince == nil:
			return 1
		case b.WaitingSince == nil:
			return -1
		}
		return a.WaitingSince.Compare(*b.WaitingSince)
	})
	n := output.Next{Action: output.ActionAsk, Skill: "sessions", Question: "¿Con qué tarea sigues?",
		Display: strings.TrimRight(SessionsTable(views, now, SessionsPaint{}), "\n")}
	for _, v := range sorted[:min(len(sorted), 4)] {
		n.Options = append(n.Options, output.Option{ID: v.ID, Label: v.ID + " · " + v.Waiting, Command: "bflow status " + v.ID})
	}
	return n
}
