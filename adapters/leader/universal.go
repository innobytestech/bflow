package leader

import (
	_ "embed"
	"strings"
)

//go:embed universal_head.md
var universalHead []byte

//go:embed universal_tail.md
var universalTail []byte

// Universal es el protocolo del leader para una herramienta sin adaptador:
// el cuerpo común con preguntas en texto, el estado pedido con un comando (no
// con la inyección de la skill) y cómo lanzar agentes con bflow prompt.
func Universal() []byte {
	out, err := Render(universalHead, map[string]string{"ask_tool": "la herramienta de preguntas de tu entorno (o un mensaje con las opciones numeradas, si no hay)", "plan_mode": "el modo plan de tu herramienta, si lo tiene"})
	if err != nil {
		panic("adapters/leader: " + err.Error())
	}
	s := strings.Replace(string(out), "Estado: !`bflow status $ARGUMENTS --json`", "Estado: corre `bflow status --json` (con el ID si lo dieron).", 1)
	s = strings.Replace(s, "con el subagente `subagent` (todos en el mismo mensaje si `parallel`; si no existe, corre `bflow render`)", "como dice «Sin adaptador» abajo (todos a la vez si `parallel` y tu herramienta puede)", 1)
	s = strings.Replace(s, "avisa al humano que puede correr /clear (o abrir una sesión nueva) y que el hook de inicio le devuelve el estado", "avisa al humano que puede abrir una sesión nueva y que `bflow status --json` le devuelve el estado", 1)
	return []byte(s + string(universalTail))
}
