// Package bom liest die Bill of Materials (versions.yaml), validiert sie gegen
// schema/versions.schema.json und erzeugt daraus alle generierten Dateien
// (Compose, Helm-Values, Versions-Referenz der Doku, Kopie des Status-Schemas).
//
// Generierte Dateien werden nie von Hand geändert; `pqpamctl bom --check`
// vergleicht sie mit einer frischen Generierung (CLAUDE.md, Regel 5).
package bom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

// Pfade relativ zur Repository-Wurzel.
const (
	VersionsFile = "versions.yaml"
	SchemaFile   = "schema/versions.schema.json"
)

// Component ist ein Eintrag unter `components`, `canary` oder `tools`.
type Component struct {
	Name          string            `json:"name"`
	Version       string            `json:"version"`
	Image         string            `json:"image,omitempty"`
	Digest        string            `json:"digest,omitempty"`
	DigestPending string            `json:"digestPending,omitempty"`
	Supported     string            `json:"supported,omitempty"`
	Source        string            `json:"source,omitempty"`
	SHA256        string            `json:"sha256,omitempty"`
	BinarySHA256  string            `json:"binarySha256,omitempty"`
	Release       string            `json:"release,omitempty"`
	Artifact      string            `json:"artifact,omitempty"`
	Module        string            `json:"module,omitempty"`
	PyPI          string            `json:"pypi,omitempty"`
	NPM           string            `json:"npm,omitempty"`
	Build         map[string]string `json:"build,omitempty"`
	TestAlso      []string          `json:"testAlso,omitempty"`
}

// ImageRef liefert die Referenz für Compose/Helm: `image:version@digest`,
// ohne Digest (digestPending) nur `image:version`.
func (c Component) ImageRef() string {
	if c.Image == "" {
		return ""
	}
	ref := c.Image + ":" + c.Version
	if c.Digest != "" {
		ref += "@" + c.Digest
	}
	return ref
}

// BOM ist der geparste Inhalt von versions.yaml in Dateireihenfolge.
type BOM struct {
	Version    string
	Components []Component
	Canary     []Component
	Tools      []Component
}

// Component sucht eine Komponente nach Namen.
func (b *BOM) Component(name string) (Component, bool) {
	for _, c := range b.Components {
		if c.Name == name {
			return c, true
		}
	}
	return Component{}, false
}

// Tool sucht ein Werkzeug nach Namen.
func (b *BOM) Tool(name string) (Component, bool) {
	for _, c := range b.Tools {
		if c.Name == name {
			return c, true
		}
	}
	return Component{}, false
}

// Pending liefert alle Komponenten ohne Digest (mit Begründung).
func (b *BOM) Pending() []Component {
	var out []Component
	for _, c := range append(append([]Component{}, b.Components...), b.Canary...) {
		if c.DigestPending != "" {
			out = append(out, c)
		}
	}
	return out
}

// Load liest und validiert versions.yaml unterhalb von root.
func Load(root string) (*BOM, error) {
	data, err := os.ReadFile(filepath.Join(root, VersionsFile))
	if err != nil {
		return nil, err
	}
	schemaData, err := os.ReadFile(filepath.Join(root, SchemaFile))
	if err != nil {
		return nil, err
	}
	return Parse(data, schemaData)
}

// Parse validiert data (YAML) gegen schemaData (JSON Schema 2020-12) und parst es.
func Parse(data, schemaData []byte) (*BOM, error) {
	var generic any
	if err := yaml.Unmarshal(data, &generic); err != nil {
		return nil, fmt.Errorf("versions.yaml: %w", err)
	}
	if err := ValidateJSONSchema(schemaData, toJSONCompatible(generic)); err != nil {
		return nil, fmt.Errorf("versions.yaml verletzt %s: %w", SchemaFile, err)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("versions.yaml: Wurzel ist kein Mapping")
	}
	b := &BOM{}
	var err error
	top := doc.Content[0]
	for i := 0; i+1 < len(top.Content); i += 2 {
		key, val := top.Content[i].Value, top.Content[i+1]
		switch key {
		case "bom":
			b.Version = val.Value
		case "components":
			if b.Components, err = decodeOrdered(val); err != nil {
				return nil, err
			}
		case "canary":
			if b.Canary, err = decodeOrdered(val); err != nil {
				return nil, err
			}
		case "tools":
			if b.Tools, err = decodeOrdered(val); err != nil {
				return nil, err
			}
		}
	}
	return b, nil
}

func decodeOrdered(n *yaml.Node) ([]Component, error) {
	var out []Component
	for i := 0; i+1 < len(n.Content); i += 2 {
		var c Component
		if err := n.Content[i+1].Decode(&c); err != nil {
			return nil, fmt.Errorf("%s: %w", n.Content[i].Value, err)
		}
		c.Name = n.Content[i].Value
		out = append(out, c)
	}
	return out, nil
}

// UnmarshalYAML erlaubt die Feldnamen aus versions.yaml (camelCase) ohne yaml-Tags an jedem Feld.
func (c *Component) UnmarshalYAML(n *yaml.Node) error {
	var raw struct {
		Version       string            `yaml:"version"`
		Image         string            `yaml:"image"`
		Digest        string            `yaml:"digest"`
		DigestPending string            `yaml:"digestPending"`
		Supported     string            `yaml:"supported"`
		Source        string            `yaml:"source"`
		SHA256        string            `yaml:"sha256"`
		BinarySHA256  string            `yaml:"binarySha256"`
		Release       string            `yaml:"release"`
		Artifact      string            `yaml:"artifact"`
		Module        string            `yaml:"module"`
		PyPI          string            `yaml:"pypi"`
		NPM           string            `yaml:"npm"`
		Build         map[string]string `yaml:"build"`
		TestAlso      []string          `yaml:"testAlso"`
	}
	if err := n.Decode(&raw); err != nil {
		return err
	}
	*c = Component{
		Version: raw.Version, Image: raw.Image, Digest: raw.Digest, DigestPending: raw.DigestPending,
		Supported: raw.Supported, Source: raw.Source, SHA256: raw.SHA256, BinarySHA256: raw.BinarySHA256,
		Release: raw.Release, Artifact: raw.Artifact, Module: raw.Module, PyPI: raw.PyPI, NPM: raw.NPM,
		Build: raw.Build, TestAlso: raw.TestAlso,
	}
	return nil
}

// ValidateJSONSchema validiert ein JSON-kompatibles Dokument gegen ein JSON Schema.
func ValidateJSONSchema(schemaData []byte, doc any) error {
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaData))
	if err != nil {
		return fmt.Errorf("Schema nicht lesbar: %w", err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource("schema.json", schemaDoc); err != nil {
		return err
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		return err
	}
	// Über JSON normalisieren, damit Zahlen/Typen wie beim Lesen einer JSON-Datei vorliegen.
	raw, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	return sch.Validate(inst)
}

// toJSONCompatible wandelt YAML-Maps mit any-Schlüsseln in map[string]any um.
func toJSONCompatible(v any) any {
	switch t := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, val := range t {
			m[k] = toJSONCompatible(val)
		}
		return m
	case map[any]any:
		m := make(map[string]any, len(t))
		for k, val := range t {
			m[fmt.Sprint(k)] = toJSONCompatible(val)
		}
		return m
	case []any:
		for i := range t {
			t[i] = toJSONCompatible(t[i])
		}
		return t
	default:
		return v
	}
}

// sortedKeys ist eine kleine Hilfe für deterministische Ausgaben.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// joinBuild formatiert build-Angaben (z. B. "openssl 3.5.8").
func joinBuild(m map[string]string) string {
	var parts []string
	for _, k := range sortedKeys(m) {
		parts = append(parts, k+" "+m[k])
	}
	return strings.Join(parts, ", ")
}
