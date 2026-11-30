package share

import (
	"fmt"
	"regexp"
	"strings"
)

// Mark reemplaza lo que se tapa.
const Mark = "[REDACTED]"

// secretName es un nombre de variable o campo que termina en una palabra de
// secreto (DB_PASSWORD, apiKey, "token"). Que termine ahí deja fuera rutas y
// prosa: auth_service.go, secrets_test.go, "Tokens: 1.2M".
const secretName = `[A-Za-z0-9_.-]*(?:PASSWORD|PASSWD|PASSPHRASE|SECRET|TOKEN|API[_-]?KEY|ACCESS[_-]?KEY|PRIVATE[_-]?KEY|CLIENT[_-]?SECRET)`

type pattern struct {
	name string
	re   *regexp.Regexp
	// repl arma el reemplazo a partir de los grupos; nil tapa todo el match.
	repl func(m []string) string
}

var builtin = []pattern{
	{name: "llave privada", re: regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)},
	{name: "AWS", re: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{name: "GitHub", re: regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{40,})\b`)},
	{name: "API key sk-", re: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{name: "Slack", re: regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
	{name: "Google", re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
	{name: "Stripe/MP", re: regexp.MustCompile(`\b(?:sk|rk|pk)_(?:live|test)_[0-9A-Za-z]{16,}\b|\bAPP_USR-[0-9A-Za-z-]{20,}`)},
	{name: "JWT", re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
	// Credenciales en una URL: postgres://user:clave@host deja user y host.
	{name: "URL con clave", re: regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://[^:/\s@"'\\]+):([^@/\s"'\\]+)@`),
		repl: func(m []string) string { return m[1] + ":" + Mark + "@" }},
	{name: "Bearer", re: regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{12,}`),
		repl: func(m []string) string { return m[1] + " " + Mark }},
	// La carpeta de usuario trae el nombre de la cuenta: C:\Users\Ana López\… → ~\…
	// Solo al inicio de una ruta: internal/domain/users/ no es una carpeta de usuario.
	{name: "carpeta de usuario", re: regexp.MustCompile(`(?i)(^|[\s"'=(])(?:[a-z]:|/[a-z])?(?:\\\\|\\|/)+(?:users|home)(?:\\\\|\\|/)+[^\\/"'\n:*?<>|&;]+`),
		repl: func(m []string) string { return m[1] + "~" }},
	// NOMBRE=valor, "nombre": "valor", nombre: valor. El valor tiene que traer
	// una letra: un número suelto (token_budget: 500000) no es secreto.
	{name: "variable secreta", re: regexp.MustCompile(`(?i)\b(` + secretName + `)(\\?["']?\s*[:=]\s*)(\\?["']?)([^\s"'\\,;&]{6,})`),
		repl: func(m []string) string {
			if !strings.ContainsAny(strings.ToLower(m[4]), "abcdefghijklmnopqrstuvwxyz") || m[4] == Mark {
				return m[0]
			}
			return m[1] + m[2] + m[3] + Mark
		}},
	{name: "correo", re: regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)},
}

// Redactor tapa secretos y datos personales en el texto que sale.
type Redactor struct {
	patterns []pattern
}

// NewRedactor arma el redactor con los patrones de serie más los del repo
// (share.redact en bflow.yaml).
func NewRedactor(extra []string) (*Redactor, error) {
	r := &Redactor{patterns: append([]pattern(nil), builtin...)}
	for _, e := range extra {
		re, err := regexp.Compile(e)
		if err != nil {
			return nil, fmt.Errorf("share.redact %q: %w", e, err)
		}
		r.patterns = append(r.patterns, pattern{name: "share.redact", re: re})
	}
	return r, nil
}

// Redact devuelve b con lo sensible tapado y cuántos reemplazos hizo.
func (r *Redactor) Redact(b []byte) ([]byte, int) {
	s, n := string(b), 0
	for _, p := range r.patterns {
		s = p.re.ReplaceAllStringFunc(s, func(m string) string {
			out := Mark
			if p.repl != nil {
				out = p.repl(p.re.FindStringSubmatch(m))
			}
			if out != m {
				n++
			}
			return out
		})
	}
	return []byte(s), n
}
