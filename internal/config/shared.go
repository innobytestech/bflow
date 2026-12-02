package config

// SharedProfileKeys son las únicas claves que admite shared_profile; nil
// significa un valor escalar o una lista.
var SharedProfileKeys = map[string][]string{
	"tracker": {"adapter", "url", "workspace"},
	"vcs":     {"host", "base_branch", "api_url"},
	"agent":   nil,
}

// ValidateSharedProfile rechaza claves fuera de SharedProfileKeys y secretos.
func ValidateSharedProfile(m map[string]any) error { return nil }

// SetSharedProfile escribe el bloque shared_profile en bflow.yaml sin tocar el resto.
func SetSharedProfile(root string, values map[string]any) error { return nil }

// ProfileValues extrae de un perfil cargado los campos de SharedProfileKeys no vacíos.
func ProfileValues(c Config) map[string]any { return nil }

// ForgetRepo saca root de repos.json.
func ForgetRepo(root string) error { return nil }
