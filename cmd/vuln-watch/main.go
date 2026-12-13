// Command vuln-watch liest CycloneDX-SBOMs, fragt OSV querybatch ab und schreibt
// einen Bericht im Format von status/schema/status.schema.json (Abschnitt
// `vulnerabilities`, plus BOM und Quelle, damit das Dokument vollständig gegen
// das Schema validiert).
//
// Gerüst aus M0: keine Einstufung, keine Issues, keine Pull Requests.
//
// Öffentliche Läufe: vuln-watch gibt Befunde NIE auf stdout/stderr aus, sondern
// schreibt sie nur in --out. Im öffentlichen Repository wird diese Datei nicht als
// Artefakt veröffentlicht (SECURITY.md); der detaillierte Lauf findet im privaten
// Repository pqpam-central statt.
//
//	vuln-watch --sbom a.cdx.json [--sbom b.cdx.json] --commit <sha> --out report.json
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/germebl/pqpam/internal/bom"
	"github.com/germebl/pqpam/pkg/status"
	"github.com/germebl/pqpam/pkg/vulnwatch"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "vuln-watch:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("vuln-watch", flag.ContinueOnError)
	var sboms multi
	fs.Var(&sboms, "sbom", "CycloneDX-SBOM (JSON), mehrfach möglich")
	root := fs.String("root", ".", "Repository-Wurzel (für versions.yaml)")
	commit := fs.String("commit", "", "Commit-SHA des geprüften Stands (40 Hex-Zeichen)")
	kind := fs.String("kind", "nightly", "Quelle laut Schema: ci-main | ci-pr | release | nightly")
	out := fs.String("out", "vuln-report.json", "Zieldatei des Berichts")
	osvURL := fs.String("osv-url", vulnwatch.DefaultOSVBaseURL, "Basis-URL der OSV-API")
	timeout := fs.Duration("timeout", 5*time.Minute, "Gesamtzeitlimit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(sboms) == 0 {
		return errors.New("mindestens eine --sbom angeben")
	}
	b, err := bom.Load(*root)
	if err != nil {
		return err
	}
	var pkgs []vulnwatch.Package
	for _, p := range sboms {
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		ps, err := vulnwatch.ReadCycloneDX(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		pkgs = append(pkgs, ps...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	client := vulnwatch.NewOSVClient()
	client.BaseURL = *osvURL
	now := time.Now().UTC()
	v, err := vulnwatch.Scan(ctx, client, pkgs, now)
	if err != nil {
		return err
	}
	doc := &status.Document{
		SchemaVersion:   status.SchemaVersion,
		GeneratedAt:     now.Format(time.RFC3339),
		Source:          status.Source{Kind: *kind, Commit: *commit},
		BOM:             b.StatusBOM(),
		Vulnerabilities: v,
	}
	data, err := status.Marshal(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o600); err != nil {
		return err
	}
	// Bewusst ohne Anzahl oder IDs der Befunde (öffentliche Logs).
	fmt.Fprintf(stdout, "Bericht geschrieben und gegen das Schema validiert: %s (%d Pakete aus %d SBOM(s) geprüft)\n", *out, len(pkgs), len(sboms))
	return nil
}
