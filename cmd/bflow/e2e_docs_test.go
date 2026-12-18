package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("falta %s: %v", rel, err)
	}
	return string(b)
}

// section devuelve el texto de un "## título" hasta el siguiente "## ".
func section(doc, title string) string {
	_, rest, ok := strings.Cut(doc, "\n## "+title)
	if !ok {
		return ""
	}
	if i := strings.Index(rest[1:], "\n## "); i >= 0 {
		rest = rest[:i+1]
	}
	return rest
}

func TestGettingStartedDocs(t *testing.T) {
	langs := []struct {
		guide, readme, installation, commands, configuration, handbook string
		first, joining, quick, uninstallSection                        string
		ownLink                                                        string
	}{
		{"docs/es/inicio.md", "README.es.md", "docs/es/instalacion.md", "docs/es/comandos.md", "docs/es/configuracion.md", "docs/es/guia.md",
			"Soy el primero en el repo", "Me sumo a un repo con bflow", "Inicio rápido", "Desinstalar", "inicio.md"},
		{"docs/en/getting-started.md", "README.md", "docs/en/installation.md", "docs/en/commands.md", "docs/en/configuration.md", "docs/en/guide.md",
			"I'm the first in the repo", "I'm joining a repo that uses bflow", "Quick start", "Uninstalling", "getting-started.md"},
	}
	for _, l := range langs {
		g := readDoc(t, l.guide)
		for _, h := range []string{l.first, l.joining} {
			if !strings.Contains(g, "## "+h) {
				t.Errorf("%s: falta la ruta %q", l.guide, h)
			}
		}
		for _, want := range []string{"bflow setup", "bflow doctor", "/bflow", "bflow profile use", "--share", "- [ ]"} {
			if !strings.Contains(g, want) {
				t.Errorf("%s: debe mencionar %q", l.guide, want)
			}
		}
		if !strings.Contains(g, "sin cambios en archivos versionados") {
			t.Errorf("%s: la ruta de quien se suma muestra la salida real de setup", l.guide)
		}
		if strings.Count(g, "```") < 8 {
			t.Errorf("%s: cada ruta lleva sus comandos y la salida esperada en bloques de código", l.guide)
		}

		if rd := readDoc(t, l.readme); !strings.Contains(section(rd, l.quick), l.ownLink) {
			t.Errorf("%s: Inicio rápido enlaza a %s", l.readme, l.ownLink)
		}
		if s := section(readDoc(t, l.installation), l.uninstallSection); !strings.Contains(s, "bflow uninstall --repo") || !strings.Contains(s, "bflow uninstall --machine") {
			t.Errorf("%s: la sección %q documenta bflow uninstall:\n%s", l.installation, l.uninstallSection, s)
		}
		cmds := readDoc(t, l.commands)
		for _, want := range []string{"uninstall", "profile import", "profile use", "--share", "--purge"} {
			if !strings.Contains(cmds, want) {
				t.Errorf("%s: debe documentar %q", l.commands, want)
			}
		}
		if !strings.Contains(readDoc(t, l.configuration), "shared_profile") {
			t.Errorf("%s: documenta shared_profile", l.configuration)
		}
		if !strings.Contains(readDoc(t, l.handbook), l.ownLink) {
			t.Errorf("%s: enlaza a la guía de inicio", l.handbook)
		}
	}
}
