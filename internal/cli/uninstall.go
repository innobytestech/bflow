package cli

import (
	"errors"
	"flag"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/output"
)

func init() {
	Register(&Command{Name: "uninstall", Summary: "quita bflow del repo o de la máquina: uninstall --repo [--purge] | --machine [--yes] [--dry-run]",
		Setup: func(fs *flag.FlagSet) {
			for _, f := range []string{"repo", "machine", "purge", "yes"} {
				fs.Bool(f, false, "")
			}
		},
		Run: runUninstall})
}

// uninstallItem es una línea del plan: lo que uninstall quita o borra.
type uninstallItem struct {
	Kind   string `json:"kind"`   // file, dir, settings, block, githook, keyring, repos
	Target string `json:"target"` // ruta absoluta o clave del llavero
	Detail string `json:"detail,omitempty"`
	Err    string `json:"error,omitempty"`
}

func runUninstall(c *Ctx) output.Envelope {
	return output.Fail("not_implemented", errors.New("uninstall"))
}

func uninstallRepoPlan(c *Ctx, root string, purge bool) []uninstallItem { return nil }

// uninstallMachinePlan falla con unsafe_path si la config global es el home o la raíz de un volumen.
func uninstallMachinePlan(c *Ctx, home string) ([]uninstallItem, error) { return nil, nil }

// credentialKeys son las claves del llavero de los repos y perfiles dados, ordenadas y sin repetir.
func credentialKeys(cfgs []*config.Config) []string { return nil }

// applyUninstall ejecuta el plan, sigue tras un fallo y devuelve los ítems que fallaron (con Err).
func applyUninstall(c *Ctx, items []uninstallItem) []uninstallItem { return nil }
