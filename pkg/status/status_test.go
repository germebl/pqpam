package status

import (
	"strings"
	"testing"
)

func valid() *Document {
	return &Document{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-13T14:00:00Z",
		Source:        Source{Kind: "ci-main", Commit: strings.Repeat("a", 40), RunURL: "https://github.com/germebl/pqpam/actions/runs/1"},
		BOM:           BOM{Version: "2026.12.0", Components: []Component{{Name: "openbao", Version: "2.7.3"}}},
		TestStages:    []TestStage{{Stage: "L0", Result: "passed"}, {Stage: "L1", Result: "failed"}},
	}
}

func TestMarshalValid(t *testing.T) {
	if _, err := Marshal(valid()); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidDocumentsAreRejected(t *testing.T) {
	cases := map[string]func(*Document){
		"falscher kind":      func(d *Document) { d.Source.Kind = "manual" },
		"kurzer commit":      func(d *Document) { d.Source.Commit = "abc" },
		"Datum kein RFC3339": func(d *Document) { d.GeneratedAt = "13.12.2026" },
		"unbekannte Stufe":   func(d *Document) { d.TestStages[0].Stage = "L10" },
		"falsches Ergebnis":  func(d *Document) { d.TestStages[0].Result = "success" },
		"Klasse ungültig": func(d *Document) {
			d.Vulnerabilities = &Vulnerabilities{Findings: []Finding{{ID: "X", Component: "c", InstalledVersion: "1", Class: "P9", State: "new"}}}
		},
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			d := valid()
			mut(d)
			if _, err := Marshal(d); err == nil {
				t.Fatal("ungültiges Dokument akzeptiert")
			}
		})
	}
}

func TestValidateRejectsGarbage(t *testing.T) {
	if err := Validate([]byte("{")); err == nil {
		t.Fatal("kaputtes JSON akzeptiert")
	}
	if err := Validate([]byte(`{"schemaVersion":"2"}`)); err == nil {
		t.Fatal("falsche schemaVersion akzeptiert")
	}
}
