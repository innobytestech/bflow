package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"innobytes.tech/bflow/adapters/leader"
	"innobytes.tech/bflow/internal/agents"
	"innobytes.tech/bflow/internal/output"
)

func init() {
	Register(&Command{Name: "prompt", Summary: "instrucciones para cualquier herramienta, sin adaptador: prompt leader | prompt <agente> [ID]",
		Run: runPrompt})
}

// runPrompt imprime en texto plano lo que un adaptador instala como skill o
// subagente, para usar bflow desde una herramienta que no tiene adaptador.
func runPrompt(c *Ctx) output.Envelope {
	if len(c.Args) == 0 {
		return output.Fail("usage", errors.New("uso: bflow prompt leader | bflow prompt <agente> [ID]"))
	}
	role := strings.ToLower(c.Args[0])
	if role == "leader" || role == "lider" || role == "líder" {
		text := string(leader.Universal())
		env := output.OK("prompt", map[string]any{"role": "leader", "prompt": text}, nil)
		env.Text = text
		return env
	}
	e, err := engineFor(c)
	if err != nil {
		return output.Fail("config", err)
	}
	specs, err := agents.Build(e.Cfg.Flow.Core(), e.Cfg.Agents, e.Cfg.Root)
	if err != nil {
		return fail(err)
	}
	i := slices.IndexFunc(specs, func(s agents.Spec) bool { return s.Name == role || s.Subagent == role })
	if i < 0 {
		var names []string
		for _, s := range specs {
			names = append(names, s.Name)
		}
		return output.Fail("unknown_agent", fmt.Errorf("no hay agente %q en este flujo (hay: leader, %s)", role, strings.Join(names, ", ")))
	}
	spec := specs[i]
	data := map[string]any{"role": spec.Name}
	var head strings.Builder
	if len(c.Args) > 1 && looksLikeID.MatchString(c.Args[1]) {
		id := strings.ToUpper(c.Args[1])
		data["id"] = id
		v, err := e.Status(context.Background(), id)
		if err != nil {
			return fail(err)
		}
		k := slices.IndexFunc(v.Next.Agents, func(a output.AgentCall) bool { return a.Agent == spec.Name })
		if k < 0 {
			// Sin encargo no hay report que correr: hacer el rol a ciegas
			// reportaría en una fase que no le toca.
			env := output.Fail("not_expected", fmt.Errorf("bflow no espera a %s en %s ahora (fase %s); sigue el next de bflow status %s", spec.Name, id, v.Phase, id))
			env.Data["phase"] = v.Phase
			return env
		}
		call := v.Next.Agents[k]
		data["args"], data["report"] = call.Args, call.Report
		head.WriteString("# Tu encargo\n\nEres el agente `" + spec.Name + "` de bflow. Argumentos:\n\n")
		keys := make([]string, 0, len(call.Args))
		for k := range call.Args {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			fmt.Fprintf(&head, "- `%s`: %s\n", k, call.Args[k])
		}
		fmt.Fprintf(&head, "\nAl terminar, corre `%s` (con el veredicto que corresponda) y tu respuesta final es su salida.\n\n", call.Report)
	}
	text := head.String() + spec.Body
	data["prompt"] = text
	env := output.OK("prompt", data, nil)
	env.Text = text
	return env
}
