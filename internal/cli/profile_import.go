package cli

import (
	"errors"
	"flag"

	"innobytes.tech/bflow/internal/output"
)

func init() {
	Register(&Command{Name: "profile import", Summary: "importa un perfil desde un archivo (bflow.yaml con shared_profile o YAML del perfil): profile import <archivo> [--name n] [--force]",
		Setup: func(fs *flag.FlagSet) {
			fs.String("name", "", "nombre del perfil (obligatorio si el archivo no es un bflow.yaml)")
			fs.Bool("force", false, "reemplaza un perfil que ya existe con otros valores")
		},
		Run: runProfileImport})
}

func runProfileImport(c *Ctx) output.Envelope {
	return output.Fail("not_implemented", errors.New("profile import"))
}
