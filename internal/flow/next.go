package flow

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"innobytes.tech/bflow/internal/output"
)

// SpecPath es la ruta del spec de una tarea, relativa a la raíz del repo.
func SpecPath(id, slug string) string {
	if slug == "" {
		return "specs/" + id + "/spec.md"
	}
	return "specs/" + id + "-" + slug + "/spec.md"
}

// MemoryPath es la ruta del fragmento de memoria de una tarea, en su carpeta de specs/.
func MemoryPath(id, slug string) string { return path.Dir(SpecPath(id, slug)) + "/memory.md" }

// TaskDir es la carpeta de trabajo (ignorada por git) de una tarea.
func TaskDir(id string) string { return ".bflow/tasks/" + id }

// AllowRe encuentra `freeze --allow <archivo>` en el texto de una decisión.
var AllowRe = regexp.MustCompile("freeze\\s+--allow\\s+[`'\"]?([^\\s`'\"]+)")

// safeAllowRe fija los caracteres de una ruta que puede terminar en un
// comando que una persona corre en su shell.
var safeAllowRe = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._/-]*$`)

// SafeAllowPath dice si f es una ruta relativa sin metacaracteres de shell ni "..".
func SafeAllowPath(f string) bool {
	return safeAllowRe.MatchString(f) && !strings.Contains(f, "..")
}

// AllowFiles son los archivos que el texto pide dejar cambiar con
// `freeze --allow`, con `/`, sin repetidos y en orden de aparición. Solo
// devuelve rutas seguras; AllowInvalid avisa de las que se descartaron.
func AllowFiles(text string) []string {
	var out []string
	for _, m := range AllowRe.FindAllStringSubmatch(text, -1) {
		f := strings.ReplaceAll(m[1], `\`, "/")
		if SafeAllowPath(f) && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// AllowInvalid dice si el texto pide liberar algo que no es una ruta segura.
func AllowInvalid(text string) bool {
	for _, m := range AllowRe.FindAllStringSubmatch(text, -1) {
		if !SafeAllowPath(strings.ReplaceAll(m[1], `\`, "/")) {
			return true
		}
	}
	return false
}

// NextFor dice qué debe hacer la sesión principal con la tarea en el estado s.
func NextFor(cfg Config, s State) output.Next {
	switch s.Phase {
	case Done:
		return output.Next{Action: output.ActionDone, Reason: "tarea cerrada"}
	case Dropped:
		return output.Next{Action: output.ActionDone, Reason: "tarea retirada"}
	case InReview:
		return output.Next{Action: output.ActionWait,
			Reason: "se espera el merge del PR; `bflow panel` cierra la tarea al detectarlo"}
	case Blocked:
		reason := ""
		if s.Block != nil {
			reason = s.Block.Reason
		}
		unblock := output.Option{ID: "unblock", Label: "Desbloquear y continuar", Command: cmd("unblock", s.ID)}
		if s.Block != nil && s.Block.Manual {
			unblock = output.Option{ID: "unblock", Label: "Desbloquear y continuar (con --note el agente ve el resultado)", NeedsNote: true, Command: cmd("unblock", s.ID, `--note "<resultado>"`)}
		}
		return output.Next{Action: output.ActionAsk, Gate: "blocked",
			Question: fmt.Sprintf("%s está bloqueada: %s. ¿Se resolvió?", s.ID, reason),
			Options: []output.Option{
				unblock,
				{ID: "keep", Label: "Sigue bloqueada"},
			}}
	case Backlog:
		return output.Next{Action: output.ActionAsk, Gate: string(GateLane),
			Question: fmt.Sprintf("¿En qué carril va %s?", s.ID),
			Options:  laneOptions(cfg, s.ID)}
	}
	if s.Scout == ScoutPending {
		return scoutNext(s)
	}
	if s.Gate != nil {
		return gateNext(cfg, s)
	}
	return spawnNext(cfg, s)
}

// PromptCmd es el comando que da a cualquier herramienta el oficio del agente
// con el encargo de la tarea id.
func PromptCmd(agent, id string) string { return "bflow prompt " + agent + " " + id }

func cmd(verb, id string, extra ...string) string {
	return strings.Join(append([]string{"bflow", verb, id}, extra...), " ")
}

var laneHelp = map[Lane]string{
	Full:     "Feature normal: discovery, spec, contrato T1, implementación, calidad, walkthrough.",
	Light:    "Feature pequeña (pocos archivos, sin migración, sin cambio de contrato ni permisos): spec breve, sin T1.",
	LanePlan: "Cambio claro sin spec: un plan aprobado con el humano y directo a implementar; la compuerta de calidad no se salta.",
	Hotfix:   "Defecto ya mergeado que no añade alcance: directo a implementar; la compuerta de calidad no se salta.",
}

// LaneOrder lista los carriles configurados: los de por defecto en su orden y
// después los propios, por nombre.
func LaneOrder(cfg Config) []Lane {
	var out []Lane
	for _, l := range []Lane{Full, Light, LanePlan, Hotfix} {
		if _, ok := cfg.Lanes[l]; ok {
			out = append(out, l)
		}
	}
	for _, name := range LaneNames(cfg) {
		if l := Lane(name); !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

func laneOptions(cfg Config, id string) []output.Option {
	var out []output.Option
	for _, l := range LaneOrder(cfg) {
		out = append(out, output.Option{ID: string(l), Label: string(l), Description: laneHelp[l],
			Command: cmd("start", id, "--lane", string(l))})
	}
	return out
}

// IntakeGate es la pregunta de entrada de una idea sin tarea; no es una Gate
// de la máquina de estados.
const IntakeGate = "intake"

// IntakeNext pregunta si la idea va a una tarea nueva o a una que ya existe.
func IntakeNext(cfg Config) output.Next {
	var lanes []string
	for _, o := range laneOptions(cfg, "") {
		lanes = append(lanes, o.ID)
	}
	desc := "Carriles: " + strings.Join(lanes, ", ")
	return output.Next{Action: output.ActionAsk, Gate: IntakeGate, Skill: "intake",
		Question: "¿Creamos una tarea nueva para la idea o usamos una que ya existe?",
		Options: []output.Option{
			{ID: "new", Label: "Crear tarea nueva", Description: desc,
				Command: `bflow new --lane <carril> --title "<título>" --file <idea.md>`},
			{ID: "existing", Label: "Usar una existente", Description: desc,
				Command: "bflow start <ID> --lane <carril>"},
		}}
}

func approveOpt(id string, g Gate, label string) output.Option {
	return output.Option{ID: "approve", Label: label, Command: cmd("approve", id, "--gate", string(g))}
}

func rejectOpt(id string, g Gate, optID, label string, to Phase) output.Option {
	extra := []string{"--gate", string(g)}
	if to != "" {
		extra = append(extra, "--to", string(to))
	}
	extra = append(extra, `--note "<motivo>"`)
	return output.Option{ID: optID, Label: label, NeedsNote: true, Command: cmd("reject", id, extra...)}
}

func gateNext(cfg Config, s State) output.Next {
	id, g := s.ID, s.Gate
	n := output.Next{Action: output.ActionAsk, Gate: string(g.Name)}
	switch g.Name {
	case GateDiscovery:
		n.Skill = "discovery"
		n.Question = "Conduce el discovery (alcance, datos clave, errores, restricciones; máx. 3 preguntas por tanda). Cuando no quede ambigüedad, ciérralo pasando el discovery completo por stdin."
		n.Options = []output.Option{{ID: "approve", Label: "Cerrar discovery",
			Command: cmd("approve", id, "--gate", "discovery", "--stdin")}}
	case GatePlan:
		n.Skill = "plan"
		n.Question = "Arma el plan con el humano (modo plan de tu herramienta o bflow-planner). Cuando lo apruebe, pásalo completo por stdin."
		n.Options = []output.Option{{ID: "approve", Label: "Aprobar el plan",
			Command: cmd("approve", id, "--gate", "plan", "--stdin")}}
	case GateSpec:
		n.Skill = "approve"
		n.Show = []string{cmd("show", id, "brief")}
		if cfg.UI {
			n.Show = append(n.Show, cmd("show", id, "spec", "--section", "ui-blueprint"))
		}
		n.Question = "¿Apruebas el spec?"
		n.Options = []output.Option{
			approveOpt(id, g.Name, "Aprobar"),
			rejectOpt(id, g.Name, "changes", "Pedir cambios puntuales", ""),
		}
	case GateSplit:
		n.Question = "El spec-author propone dividir la feature: " + g.Note
		n.Show = []string{cmd("show", id, "brief")}
		n.Options = []output.Option{
			approveOpt(id, g.Name, "Dividir: crear las hijas y retirar "+id),
			rejectOpt(id, g.Name, "keep", "Seguir como una sola feature", ""),
		}
	case GateContract:
		n.Show = []string{cmd("show", id, "contract")}
		n.Question = "¿Apruebas el contrato T1 (interfaces, firmas y nombres de pruebas)?"
		n.Options = []output.Option{
			approveOpt(id, g.Name, "Continuar"),
			rejectOpt(id, g.Name, "adjust", "Ajustar el contrato", ""),
		}
		if cfg.has(s.Lane, Spec) {
			n.Options = append(n.Options, rejectOpt(id, g.Name, "spec", "Volver a spec", Spec))
		}
	case GateDecision:
		n.Question = fmt.Sprintf("%s necesita una decisión: %s", g.Agent, g.Note)
		for i, o := range g.Options {
			opt := output.Option{ID: "opt" + strconv.Itoa(i+1), Label: o,
				Command: cmd("approve", id, "--gate", "decision", "--choice", strconv.Itoa(i+1))}
			if AllowInvalid(o) {
				opt.Description = "Aviso: la opción pide liberar una ruta inválida con freeze --allow; esto solo la aprueba, sin liberar nada."
			} else if files := AllowFiles(o); len(files) > 0 {
				opt.Command = AllowCommand(id, files, i+1)
				opt.Human = true
				opt.Description = "Lo corre una persona en su terminal, o en el chat con `! " + opt.Command + "`: libera las pruebas, aprueba esta opción y relanza al implementer."
			}
			n.Options = append(n.Options, opt)
		}
		n.Options = append(n.Options, output.Option{ID: "manual", Label: "La hace la sesión principal (lanzar otro agente o verificar a mano), no el agente", NeedsNote: true,
			Command: cmd("approve", id, "--gate", "decision", "--manual", `--note "<qué hacer>"`)})
		n.Options = append(n.Options, output.Option{ID: "other", Label: "Otra decisión", NeedsNote: true,
			Command: cmd("approve", id, "--gate", "decision", `--note "<decisión>"`)})
		for _, p := range decisionTargets(cfg, s.Lane, s.Phase) {
			label := "Rehacer el contrato (al aceptarlo se vuelven a congelar las pruebas)"
			if p == Spec {
				label = "Volver a spec"
			}
			if p == Plan {
				label = "Volver a plan"
			}
			n.Options = append(n.Options, rejectOpt(id, GateDecision, string(p), label, p))
		}
	case GatePause:
		n.Question = "La implementación terminó con el check en verde. ¿Lanzar la revisión de calidad?"
		n.Options = []output.Option{
			approveOpt(id, g.Name, "Lanzar revisión"),
			rejectOpt(id, g.Name, "fix", "Volver a implementar", ""),
		}
	case GateRounds:
		n.Question = fmt.Sprintf("La compuerta de calidad rechazó %d rondas. ¿Qué hacemos?", s.Round)
		n.Options = []output.Option{
			{ID: "split", Label: "Dividir la feature", Command: cmd("block", id, `--reason "dividir la feature"`)},
		}
		if cfg.has(s.Lane, Spec) {
			n.Options = append(n.Options, rejectOpt(id, g.Name, "spec", "Volver a spec", Spec))
		}
		if cfg.has(s.Lane, Plan) {
			n.Options = append(n.Options, rejectOpt(id, g.Name, "plan", "Volver a plan", Plan))
		}
		n.Options = append(n.Options, approveOpt(id, g.Name, "Una ronda más"))
	case GateRepro:
		n.Question = fmt.Sprintf("%s pide cerrar el hotfix sin prueba de reproducción: %s. ¿Lo aceptas?", g.Agent, g.Note)
		n.Options = []output.Option{
			approveOpt(id, g.Name, "Aceptar sin prueba"),
			rejectOpt(id, g.Name, "test", "Pedir la prueba de reproducción", ""),
		}
	case GateHandoff:
		n.Question = g.Agent + " dejó tareas que un agente no puede hacer:\n" + g.Note + "\nHazlas o decide qué pasa con ellas."
		n.Options = []output.Option{
			{ID: "done", Label: "Ya las hice", NeedsNote: true, Command: cmd("approve", id, "--gate", string(g.Name), `--note "<qué se hizo y cómo se verificó>"`)},
			{ID: "relaunch", Label: "Relanzar el implementer", NeedsNote: true, Command: cmd("reject", id, "--gate", string(g.Name), `--note "<qué falló>"`)},
		}
		if cfg.has(s.Lane, Quality) {
			n.Options = append(n.Options, output.Option{ID: "discard", Label: "Descartarlas", NeedsNote: true, Command: cmd("reject", id, "--gate", string(g.Name), `--to quality --note "<motivo>"`)})
		}
	case GateQuestions:
		n.Skill = "walkthrough"
		n.Show = []string{cmd("show", id, "questions")}
		n.Question = "Antes de ver el código: ¿qué esperas que haga el cambio en estos casos? Tus respuestas se comparan después con lo que hace el código."
		n.Options = []output.Option{
			{ID: "answer", Label: "Ya respondí", NeedsNote: true, Command: cmd("approve", id, "--gate", string(g.Name), `--note "<respuestas>"`)},
			approveOpt(id, g.Name, "Saltar las preguntas"),
		}
	case GateWalkthrough:
		n.Skill = "walkthrough"
		n.Show = []string{cmd("show", id, "review-map")}
		n.Question = "Recorre el diff contestando lo que esperas de cada cambio. ¿Apruebas el PR?"
		n.Options = []output.Option{
			approveOpt(id, g.Name, "Aprobar y abrir PR"),
			rejectOpt(id, g.Name, "fix", "No me convence (volver a implementar)", ""),
		}
		if cfg.has(s.Lane, Spec) {
			n.Options = append(n.Options, rejectOpt(id, g.Name, "spec", "Volver a spec", Spec))
		}
		if cfg.has(s.Lane, Plan) {
			n.Options = append(n.Options, rejectOpt(id, g.Name, "plan", "Volver a plan", Plan))
		}
	}
	return n
}

func scoutNext(s State) output.Next {
	args := map[string]string{"id": s.ID, "lane": string(s.Lane), "phase": string(s.Phase)}
	return output.Next{Action: output.ActionSpawn, Agents: []output.AgentCall{{
		Agent: ScoutAgent, Subagent: SubagentPrefix + ScoutAgent, Args: args,
		Report: cmd("report", s.ID, "--agent", ScoutAgent, "--verdict", joinVerdicts(ScoutVerdicts), "--stdin"),
		Prompt: PromptCmd(ScoutAgent, s.ID)}}}
}

func spawnNext(cfg Config, s State) output.Next {
	agents := cfg.Agents[s.Phase]
	var pending []string
	for _, a := range agents {
		if _, done := s.Reports[a]; !done {
			pending = append(pending, a)
		}
	}
	if len(pending) == 0 {
		return output.Next{Action: output.ActionDone, Reason: "sin trabajo pendiente en " + string(s.Phase)}
	}
	parallel := s.Phase == Quality
	if !parallel {
		pending = pending[:1]
	}
	n := output.Next{Action: output.ActionSpawn, Parallel: parallel && len(pending) > 1}
	for _, a := range pending {
		args := map[string]string{
			"id":    s.ID,
			"lane":  string(s.Lane),
			"phase": string(s.Phase),
		}
		if cfg.has(s.Lane, Spec) {
			args["spec"] = SpecPath(s.ID, s.Slug)
		}
		if cfg.has(s.Lane, Plan) {
			args["plan"] = PlanPath(s.ID, s.Slug)
		}
		if s.Round > 0 {
			args["round"] = strconv.Itoa(s.Round)
		}
		if s.Note != "" {
			args["note"] = s.Note
		}
		if s.Decision != "" {
			args["decision"] = s.Decision
		}
		if s.Phase == Documenting {
			args["changelog"] = cfg.ChangelogPath(s.ID, s.Slug)
			args["memory"] = MemoryPath(s.ID, s.Slug)
		}
		if s.Resume && !parallel {
			args["resume"] = "true"
		}
		n.Agents = append(n.Agents, output.AgentCall{Agent: a, Subagent: SubagentPrefix + a, Args: args,
			Report: cmd("report", s.ID, "--agent", a, "--verdict", joinVerdicts(Verdicts(s.Phase))),
			Prompt: PromptCmd(a, s.ID)})
	}
	return n
}

// Step es lo que viene después del paso actual, para el panel de una persona:
// una gate que decide ella, agentes que trabajan en una fase, o el merge.
type Step struct {
	Phase  Phase
	Gate   Gate     // decide la persona
	Agents []string // o trabajan estos agentes
	Merge  bool     // o se espera el merge del PR
}

// Upcoming dice qué viene después del paso actual si todo sale bien. Vacío
// si no hay un siguiente paso claro (terminada, bloqueada).
func Upcoming(cfg Config, s State) Step {
	enter := func(p Phase) Step {
		switch p {
		case Discovery:
			return Step{Phase: p, Gate: GateDiscovery}
		case Plan:
			return Step{Phase: p, Gate: GatePlan}
		case Paused:
			return Step{Phase: p, Gate: GatePause}
		case Walkthrough:
			return Step{Phase: p, Gate: GateQuestions}
		case InReview:
			return Step{Phase: p, Merge: true}
		case Done:
			return Step{Phase: p}
		}
		return Step{Phase: p, Agents: cfg.Agents[p]}
	}
	if s.Scout == ScoutPending {
		return enter(s.Phase)
	}
	if g := s.Gate; g != nil {
		switch g.Name {
		case GateDiscovery:
			return enter(cfg.after(s.Lane, Discovery))
		case GatePlan:
			return enter(cfg.after(s.Lane, Plan))
		case GateSpec:
			return enter(cfg.after(s.Lane, Spec))
		case GateContract:
			return enter(cfg.after(s.Lane, Contract))
		case GatePause:
			return enter(cfg.afterPause(s.Lane))
		case GateQuestions:
			return Step{Phase: Walkthrough, Gate: GateWalkthrough}
		case GateWalkthrough:
			return enter(cfg.after(s.Lane, Walkthrough))
		case GateSplit:
			return Step{}
		}
		agents := cfg.Agents[s.Phase] // decision, rounds: el agente retoma
		if g.Agent != "" {
			agents = []string{g.Agent}
		}
		return Step{Phase: s.Phase, Agents: agents}
	}
	switch s.Phase {
	case Spec:
		return Step{Phase: Spec, Gate: GateSpec}
	case Contract:
		if cfg.ContractGate {
			return Step{Phase: Contract, Gate: GateContract}
		}
		return enter(cfg.after(s.Lane, Contract))
	case InReview:
		return Step{Phase: Done}
	case Implementing:
		if s.PauseRequested {
			return enter(Paused)
		}
		return enter(cfg.after(s.Lane, Implementing))
	case Quality, Documenting:
		return enter(cfg.after(s.Lane, s.Phase))
	}
	return Step{}
}

// SuggestClear dice si, tras un approve que llevó la tarea a la fase to
// (vacío si no cambió), conviene descartar la conversación.
func SuggestClear(to Phase, n output.Next) bool {
	return to != "" && n.Action != output.ActionDone
}

// AllowCommand arma el comando con que una persona libera las pruebas
// congeladas de una opción; sin --choice si choice es 0.
func AllowCommand(id string, files []string, choice int) string {
	var b strings.Builder
	b.WriteString("bflow freeze " + id)
	for _, f := range files {
		b.WriteString(" --allow " + f)
	}
	if choice > 0 {
		b.WriteString(" --choice " + strconv.Itoa(choice))
	}
	return b.String()
}

// PlanPath es la ruta versionada del plan de la tarea.
func PlanPath(id, slug string) string { return path.Dir(SpecPath(id, slug)) + "/plan.md" }
