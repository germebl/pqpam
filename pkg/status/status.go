// Package status enthält die Typen und die Validierung für status.json,
// den Vertrag zwischen dem öffentlichen Repository pqpam und der privaten
// Entwicklungszentrale (status/schema/status.schema.json, schemaVersion "1").
//
// Stabile API: Typen und Funktionen dieses Pakets ändern sich nur
// abwärtskompatibel; ein inkompatibles Schema bekommt eine neue
// schemaVersion und ein ADR (CLAUDE.md, Regel 6).
package status

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// SchemaJSON ist das eingebettete Schema. Die Datei status.schema.json in
// diesem Verzeichnis wird von `pqpamctl bom` aus status/schema/ kopiert.
//
//go:embed status.schema.json
var SchemaJSON []byte

// SchemaVersion ist die von diesem Paket geschriebene Schema-Version.
const SchemaVersion = "1"

// Document ist ein vollständiges status.json.
type Document struct {
	SchemaVersion   string           `json:"schemaVersion"`
	GeneratedAt     string           `json:"generatedAt"`
	Source          Source           `json:"source"`
	BOM             BOM              `json:"bom"`
	Milestone       *Milestone       `json:"milestone,omitempty"`
	TestStages      []TestStage      `json:"testStages,omitempty"`
	PQC             []PQCMeasurement `json:"pqc,omitempty"`
	Compatibility   []Compatibility  `json:"compatibility,omitempty"`
	Vulnerabilities *Vulnerabilities `json:"vulnerabilities,omitempty"`
}

// Source beschreibt, welcher Lauf das Dokument erzeugt hat.
type Source struct {
	Kind    string `json:"kind"` // ci-main | ci-pr | release | nightly
	Commit  string `json:"commit"`
	Ref     string `json:"ref,omitempty"`
	RunURL  string `json:"runUrl,omitempty"`
	Release string `json:"release,omitempty"`
}

// BOM ist die Kurzform von versions.yaml.
type BOM struct {
	Version    string      `json:"version"`
	Components []Component `json:"components"`
}

// Component ist eine BOM-Komponente.
type Component struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Image   string `json:"image,omitempty"`
	Digest  string `json:"digest,omitempty"`
	PURL    string `json:"purl,omitempty"`
	CPE     string `json:"cpe,omitempty"`
}

// Milestone enthält den Stand der Abnahmekriterien.
type Milestone struct {
	Current            string                `json:"current,omitempty"`
	AcceptanceCriteria []AcceptanceCriterion `json:"acceptanceCriteria,omitempty"`
}

// AcceptanceCriterion ist ein Abnahmekriterium.
type AcceptanceCriterion struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	State string `json:"state"` // open | passed | failed
}

// TestStage ist das Ergebnis einer Teststufe L0–L9.
type TestStage struct {
	Stage           string   `json:"stage"`
	Result          string   `json:"result"` // passed | failed | skipped | not-run
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	Details         string   `json:"details,omitempty"`
}

// PQCMeasurement ist ein gemessenes Schlüsselaustauschverfahren je Strecke.
type PQCMeasurement struct {
	Path       string `json:"path"`
	Protocol   string `json:"protocol"`
	Negotiated string `json:"negotiated"`
	PQ         bool   `json:"pq"`
	Signature  string `json:"signature,omitempty"`
}

// Compatibility ist eine getestete Kombination.
type Compatibility struct {
	Component string `json:"component"`
	Version   string `json:"version"`
	Platform  string `json:"platform"`
	Stage     string `json:"stage"`
	Result    string `json:"result"`
}

// Vulnerabilities ist der Abschnitt für Schwachstellenbefunde.
type Vulnerabilities struct {
	ScannedAt string    `json:"scannedAt,omitempty"`
	Counts    *Counts   `json:"counts,omitempty"`
	Findings  []Finding `json:"findings,omitempty"`
}

// Counts zählt Befunde je Klasse.
type Counts struct {
	P0            int `json:"P0"`
	P1            int `json:"P1"`
	P2            int `json:"P2"`
	P3            int `json:"P3"`
	WaitingForFix int `json:"waitingForFix"`
}

// Finding ist ein einzelner Befund.
type Finding struct {
	ID               string   `json:"id"`
	Component        string   `json:"component"`
	InstalledVersion string   `json:"installedVersion"`
	FixedVersion     string   `json:"fixedVersion,omitempty"`
	Class            string   `json:"class"` // P0..P3
	State            string   `json:"state"`
	KEV              *bool    `json:"kev,omitempty"`
	EPSS             *float64 `json:"epss,omitempty"`
	CVSS             *float64 `json:"cvss,omitempty"`
	DueAt            string   `json:"dueAt,omitempty"`
	Sources          []string `json:"sources,omitempty"`
}

// Validate prüft ein JSON-Dokument gegen das eingebettete Schema
// (JSON Schema 2020-12 inklusive Formatprüfung date-time/uri).
func Validate(data []byte) error {
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(SchemaJSON))
	if err != nil {
		return fmt.Errorf("status: Schema nicht lesbar: %w", err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource("status.schema.json", schemaDoc); err != nil {
		return err
	}
	sch, err := c.Compile("status.schema.json")
	if err != nil {
		return err
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("status: kein gültiges JSON: %w", err)
	}
	if err := sch.Validate(inst); err != nil {
		return fmt.Errorf("status: verletzt status.schema.json: %w", err)
	}
	return nil
}

// Marshal serialisiert und validiert ein Dokument.
func Marshal(d *Document) ([]byte, error) {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if err := Validate(data); err != nil {
		return nil, err
	}
	return data, nil
}
