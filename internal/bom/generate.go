package bom

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// GeneratedHeader steht (als Kommentar der jeweiligen Sprache) in jeder generierten Datei.
const GeneratedHeader = "GENERIERT von `pqpamctl bom` aus versions.yaml – nicht von Hand ändern."

// Target beschreibt eine generierte Datei.
type Target struct {
	Output   string // Pfad relativ zur Repository-Wurzel
	Template string // Vorlage relativ zur Wurzel ("" = Kopie von CopyFrom)
	CopyFrom string // Quelle für 1:1-Kopien
}

// Targets ist die vollständige Liste der generierten Dateien.
var Targets = []Target{
	{Output: "deploy/compose/compose.yaml", Template: "templates/compose.yaml.tmpl"},
	{Output: "deploy/helm/pqpam/Chart.yaml", Template: "templates/Chart.yaml.tmpl"},
	{Output: "deploy/helm/pqpam/values.versions.yaml", Template: "templates/values.versions.yaml.tmpl"},
	{Output: "docs/site/reference/versions.md", Template: "templates/versions.md.tmpl"},
	// pkg/status bettet das Status-Schema per go:embed ein; embed kann keine Elternverzeichnisse lesen.
	{Output: "pkg/status/status.schema.json", CopyFrom: "status/schema/status.schema.json"},
}

// Generate erzeugt alle Zieldateien im Speicher.
func Generate(root string, b *BOM) (map[string][]byte, error) {
	out := make(map[string][]byte, len(Targets))
	for _, t := range Targets {
		if t.CopyFrom != "" {
			data, err := os.ReadFile(filepath.Join(root, t.CopyFrom))
			if err != nil {
				return nil, err
			}
			out[t.Output] = data
			continue
		}
		tplData, err := os.ReadFile(filepath.Join(root, t.Template))
		if err != nil {
			return nil, err
		}
		tpl, err := template.New(filepath.Base(t.Template)).Funcs(funcs(b)).Option("missingkey=error").Parse(string(tplData))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t.Template, err)
		}
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, b); err != nil {
			return nil, fmt.Errorf("%s: %w", t.Template, err)
		}
		out[t.Output] = buf.Bytes()
	}
	return out, nil
}

func funcs(b *BOM) template.FuncMap {
	return template.FuncMap{
		"header": func(prefix string) string { return prefix + " " + GeneratedHeader },
		"component": func(name string) (Component, error) {
			c, ok := b.Component(name)
			if !ok {
				return Component{}, fmt.Errorf("Komponente %q fehlt in versions.yaml", name)
			}
			return c, nil
		},
		"build": joinBuild,
		"join":  strings.Join,
		"code": func(s string) string {
			if s == "" {
				return "–"
			}
			return "`" + s + "`"
		},
	}
}

// Write schreibt alle generierten Dateien.
func Write(root string, files map[string][]byte) error {
	for _, p := range sortedPaths(files) {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Drift ist eine Abweichung zwischen Repository und frischer Generierung.
type Drift struct {
	Path   string
	Reason string
}

func (d Drift) String() string { return d.Path + ": " + d.Reason }

// Check vergleicht die generierten Dateien im Repository mit einer frischen Generierung
// und prüft, dass go.mod die Go-Version der BOM als toolchain-Direktive trägt.
func Check(root string, b *BOM) ([]Drift, error) {
	files, err := Generate(root, b)
	if err != nil {
		return nil, err
	}
	var drifts []Drift
	for _, p := range sortedPaths(files) {
		have, err := os.ReadFile(filepath.Join(root, p))
		switch {
		case os.IsNotExist(err):
			drifts = append(drifts, Drift{p, "fehlt (pqpamctl bom ausführen)"})
		case err != nil:
			return nil, err
		case !bytes.Equal(have, files[p]):
			drifts = append(drifts, Drift{p, "weicht von der Generierung aus versions.yaml ab (Handänderung?)"})
		}
	}
	d, err := checkGoMod(root, b)
	if err != nil {
		return nil, err
	}
	return append(drifts, d...), nil
}

// checkGoMod prüft die toolchain-Direktive (https://go.dev/doc/toolchain#config).
func checkGoMod(root string, b *BOM) ([]Drift, error) {
	goc, ok := b.Component("go")
	if !ok {
		return []Drift{{"versions.yaml", "Komponente go fehlt"}}, nil
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	want := "toolchain go" + goc.Version
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == want {
			return nil, nil
		}
	}
	return []Drift{{"go.mod", fmt.Sprintf("erwartet %q (Go-Version aus versions.yaml)", want)}}, nil
}

func sortedPaths(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
