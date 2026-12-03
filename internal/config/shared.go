package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// SharedProfileKeys son las únicas claves que admite shared_profile; nil
// significa un valor escalar o una lista.
var SharedProfileKeys = map[string][]string{
	"tracker": {"adapter", "url", "workspace"},
	"vcs":     {"host", "base_branch", "api_url"},
	"agent":   nil,
}

// ValidateSharedProfile rechaza claves fuera de SharedProfileKeys y secretos.
func ValidateSharedProfile(m map[string]any) error {
	if err := findSecrets(m, "shared_profile"); err != nil {
		return err
	}
	for _, k := range sortedKeys(m) {
		sub, known := SharedProfileKeys[k]
		if !known {
			return fmt.Errorf("shared_profile.%s no se admite (solo %s)", k, strings.Join(sortedKeys(SharedProfileKeys), ", "))
		}
		if sub == nil {
			continue
		}
		child, ok := m[k].(map[string]any)
		if !ok {
			if m[k] == nil {
				continue
			}
			return fmt.Errorf("shared_profile.%s debe ser un mapa", k)
		}
		for _, ck := range sortedKeys(child) {
			if !slices.Contains(sub, ck) {
				return fmt.Errorf("shared_profile.%s.%s no se admite (solo %s)", k, ck, strings.Join(sub, ", "))
			}
		}
	}
	return nil
}

// SetSharedProfile escribe el bloque shared_profile en bflow.yaml sin tocar el resto.
func SetSharedProfile(root string, values map[string]any) error {
	if err := ValidateSharedProfile(values); err != nil {
		return err
	}
	path := filepath.Join(root, RepoFile)
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var doc yaml.Node
	if len(b) > 0 {
		if err := yaml.Unmarshal(b, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if len(doc.Content) == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		return fmt.Errorf("%s no es un mapa", path)
	}
	var val yaml.Node
	if err := val.Encode(values); err != nil {
		return err
	}
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "shared_profile" {
			top.Content[i+1] = &val
			return writeNode(path, &doc)
		}
	}
	top.Content = append(top.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: "shared_profile"}, &val)
	return writeNode(path, &doc)
}

// ProfileValues extrae de un perfil cargado los campos de SharedProfileKeys no vacíos.
func ProfileValues(c Config) map[string]any {
	out := map[string]any{}
	put := func(group, key, v string) {
		if v == "" {
			return
		}
		g, _ := out[group].(map[string]any)
		if g == nil {
			g = map[string]any{}
			out[group] = g
		}
		g[key] = v
	}
	put("tracker", "adapter", c.Tracker.Adapter)
	put("tracker", "url", c.Tracker.URL)
	put("tracker", "workspace", c.Tracker.Workspace)
	put("vcs", "host", c.VCS.Host)
	put("vcs", "base_branch", c.VCS.BaseBranch)
	put("vcs", "api_url", c.VCS.APIURL)
	if len(c.Agent) > 0 {
		out["agent"] = []string(c.Agent)
	}
	return out
}

// ForgetRepo saca root de repos.json.
func ForgetRepo(root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	repos := readRepos()
	keep := slices.DeleteFunc(slices.Clone(repos), func(r string) bool { return samePath(r, abs) })
	if len(keep) == len(repos) {
		return nil
	}
	return writeRepos(keep)
}
