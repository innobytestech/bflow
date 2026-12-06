package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
	"innobytes.tech/bflow/internal/config"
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

// profileFromValues pasa por YAML los valores de un perfil para compararlos
// con los de uno ya guardado.
func profileFromValues(values map[string]any) (config.Config, error) {
	var cfg config.Config
	b, err := yaml.Marshal(values)
	if err != nil {
		return cfg, err
	}
	err = yaml.Unmarshal(b, &cfg)
	return cfg, err
}

func runProfileImport(c *Ctx) output.Envelope {
	if len(c.Args) != 1 {
		return output.Fail("usage", errors.New("uso: bflow profile import <archivo> [--name <nombre>] [--force]"))
	}
	arg := c.Args[0]
	if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
		return output.Fail("usage", errors.New("import por URL no está soportado: baja el archivo y pásalo como ruta"))
	}
	path := arg
	if !filepath.IsAbs(path) {
		path = filepath.Join(c.Dir, path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return output.Fail("usage", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return output.Fail("invalid", fmt.Errorf("%s: %w", arg, err))
	}
	name := str(c.Flags, "name")
	values := doc
	if sp, ok := doc["shared_profile"]; ok {
		values, _ = sp.(map[string]any)
		if name == "" {
			name, _ = doc["profile"].(string)
		}
		if values == nil {
			return output.Fail("usage", fmt.Errorf("%s tiene shared_profile vacío", arg))
		}
	}
	if name == "" {
		return output.Fail("usage", errors.New("falta el nombre del perfil: agrega --name <nombre> (el archivo no es un bflow.yaml con profile y shared_profile)"))
	}
	if err := config.ValidateSharedProfile(values); err != nil {
		return output.Fail("invalid", err)
	}
	ps, err := config.LoadProfiles()
	if err != nil {
		return output.Fail("config", err)
	}
	cur, exists := ps[name]
	force := str(c.Flags, "force") == "true"
	if exists && !force {
		neu, err := profileFromValues(values)
		if err != nil {
			return output.Fail("invalid", err)
		}
		if !reflect.DeepEqual(config.ProfileValues(cur), config.ProfileValues(neu)) {
			return output.Fail("profile_exists", fmt.Errorf("el perfil %s ya existe con otros valores; usa --force para reemplazarlo", name))
		}
	}
	save := config.SaveProfile
	if exists && force {
		save = config.ReplaceProfile
	}
	if err := save(name, values); err != nil {
		return output.Fail("profile", err)
	}
	env := output.OK("profile_saved", map[string]any{"name": name, "path": config.GlobalPath()}, nil)
	env.Text = fmt.Sprintf("perfil %s importado en %s", name, config.GlobalPath())
	return env
}
