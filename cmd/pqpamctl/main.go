// Command pqpamctl ist die CLI von pqpam. In M0 enthält sie nur die
// Werkzeuge der Pipeline:
//
//	pqpamctl bom [--check]            generiert (bzw. prüft) alle Dateien aus versions.yaml
//	pqpamctl bom validate             validiert versions.yaml gegen schema/versions.schema.json
//	pqpamctl bom tool <name> [feld]   gibt Version (oder Feld) eines Pipeline-Werkzeugs aus
//	pqpamctl bom image <komponente>   gibt die Image-Referenz (image:version@digest) aus
//	pqpamctl bom images               listet Image-Referenzen der Komponenten (und Canary)
//	pqpamctl bom image-names          listet die Namen aller Einträge mit Image
//	pqpamctl status [...]             schreibt status.json und validiert es gegen das Schema
//	pqpamctl ci check-workflows       prüft .github/workflows (SHA-Pins, Runner, permissions)
//
// Benutzerbefehle (login, ssh, db connect, kube login, init) folgen ab M2.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/germebl/pqpam/internal/bom"
	"github.com/germebl/pqpam/internal/ci/workflowcheck"
	"github.com/germebl/pqpam/pkg/status"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pqpamctl:", err)
		os.Exit(1)
	}
}

const usage = `Verwendung: pqpamctl <bom|status|ci> ...  (siehe go doc ./cmd/pqpamctl)`

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "bom":
		return runBOM(args[1:], stdout, stderr)
	case "status":
		return runStatus(args[1:], stdout)
	case "ci":
		return runCI(args[1:], stdout)
	case "-h", "--help", "help":
		fmt.Fprintln(stdout, usage)
		return nil
	}
	return fmt.Errorf("unbekannter Befehl %q\n%s", args[0], usage)
}

func runBOM(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("bom", flag.ContinueOnError)
	root := fs.String("root", ".", "Repository-Wurzel")
	check := fs.Bool("check", false, "nur prüfen; Fehler, wenn generierte Dateien abweichen")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b, err := bom.Load(*root)
	if err != nil {
		return err
	}
	for _, p := range b.Pending() {
		fmt.Fprintf(stderr, "WARNUNG: %s ohne Digest (%s)\n", p.Name, p.DigestPending)
	}
	rest := fs.Args()
	if len(rest) > 0 {
		switch rest[0] {
		case "validate":
			fmt.Fprintln(stdout, "versions.yaml ist gültig")
			return nil
		case "tool":
			return printTool(b, rest[1:], stdout)
		case "image":
			if len(rest) != 2 {
				return errors.New("bom image <komponente>")
			}
			c, ok := b.Component(rest[1])
			if !ok || c.Image == "" {
				return fmt.Errorf("Komponente %q ohne Image", rest[1])
			}
			fmt.Fprintln(stdout, c.ImageRef())
			return nil
		case "images", "image-names":
			for _, c := range append(append([]bom.Component{}, b.Components...), b.Canary...) {
				if c.Image == "" {
					continue
				}
				if rest[0] == "image-names" {
					fmt.Fprintln(stdout, c.Name)
				} else {
					fmt.Fprintln(stdout, c.ImageRef())
				}
			}
			return nil
		default:
			return fmt.Errorf("bom: unbekannter Unterbefehl %q", rest[0])
		}
	}
	if *check {
		drifts, err := bom.Check(*root, b)
		if err != nil {
			return err
		}
		if len(drifts) > 0 {
			for _, d := range drifts {
				fmt.Fprintln(stderr, "ABWEICHUNG:", d)
			}
			return fmt.Errorf("%d generierte Datei(en) weichen ab – `pqpamctl bom` ausführen und Ergebnis committen", len(drifts))
		}
		fmt.Fprintln(stdout, "generierte Dateien stimmen mit versions.yaml überein")
		return nil
	}
	files, err := bom.Generate(*root, b)
	if err != nil {
		return err
	}
	if err := bom.Write(*root, files); err != nil {
		return err
	}
	for _, t := range bom.Targets {
		fmt.Fprintln(stdout, "geschrieben:", t.Output)
	}
	return nil
}

func printTool(b *bom.BOM, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("bom tool <name> [version|module|pypi|npm|release|sha256]")
	}
	t, ok := b.Tool(args[0])
	if !ok {
		return fmt.Errorf("Werkzeug %q fehlt in versions.yaml", args[0])
	}
	field := "version"
	if len(args) > 1 {
		field = args[1]
	}
	v := map[string]string{"version": t.Version, "module": t.Module, "pypi": t.PyPI, "npm": t.NPM, "release": t.Release, "sha256": t.SHA256}[field]
	if v == "" {
		return fmt.Errorf("Werkzeug %q hat kein Feld %q", args[0], field)
	}
	fmt.Fprintln(stdout, v)
	return nil
}

type stageFlags []status.TestStage

func (s *stageFlags) String() string { return fmt.Sprint(*s) }
func (s *stageFlags) Set(v string) error {
	stage, result, ok := strings.Cut(v, "=")
	if !ok {
		return fmt.Errorf("erwartet Lx=<passed|failed|skipped|not-run>, bekommen %q", v)
	}
	*s = append(*s, status.TestStage{Stage: stage, Result: normalizeResult(result)})
	return nil
}

// normalizeResult übersetzt GitHub-Actions-Ergebnisse (needs.<job>.result:
// success, failure, cancelled, skipped) in die Werte des Status-Schemas.
func normalizeResult(r string) string {
	switch r {
	case "success":
		return "passed"
	case "failure", "cancelled":
		return "failed"
	case "":
		return "not-run"
	}
	return r
}

func runStatus(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	root := fs.String("root", ".", "Repository-Wurzel")
	kind := fs.String("kind", "ci-pr", "ci-main | ci-pr | release | nightly")
	commit := fs.String("commit", "", "Commit-SHA (40 Hex-Zeichen)")
	ref := fs.String("ref", "", "Git-Ref")
	runURL := fs.String("run-url", "", "URL des CI-Laufs")
	release := fs.String("release", "", "Release-Name")
	milestone := fs.String("milestone", "", "aktueller Meilenstein, z. B. M0")
	out := fs.String("out", "status.json", "Zieldatei (- für stdout)")
	var stages stageFlags
	fs.Var(&stages, "stage", "Teststufe, z. B. L0=passed (mehrfach)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b, err := bom.Load(*root)
	if err != nil {
		return err
	}
	doc := &status.Document{
		SchemaVersion: status.SchemaVersion,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Source:        status.Source{Kind: *kind, Commit: *commit, Ref: *ref, RunURL: *runURL, Release: *release},
		BOM:           b.StatusBOM(),
		TestStages:    stages,
	}
	if *milestone != "" {
		doc.Milestone = &status.Milestone{Current: *milestone}
	}
	data, err := status.Marshal(doc)
	if err != nil {
		return err
	}
	if *out == "-" {
		_, err = stdout.Write(data)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "status.json geschrieben und gegen das Schema validiert:", *out)
	return nil
}

func runCI(args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "check-workflows" {
		return errors.New("ci check-workflows [--dir .github/workflows]")
	}
	fs := flag.NewFlagSet("check-workflows", flag.ContinueOnError)
	dir := fs.String("dir", ".github/workflows", "Verzeichnis der Workflows")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	findings, err := workflowcheck.CheckDir(*dir)
	if err != nil {
		return err
	}
	for _, f := range findings {
		fmt.Fprintln(stdout, "VERSTOSS:", f)
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d Verstöße gegen die Workflow-Regeln", len(findings))
	}
	fmt.Fprintln(stdout, "Workflows: nur GitHub-gehostete Runner, alle Actions per SHA gepinnt, permissions je Job gesetzt")
	return nil
}
