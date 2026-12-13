// Command release-watcher meldet neue Versionen für Komponenten ohne
// Container-Datasource (guacamole-server, nginx, OpenSSL, openbao-plugins).
// Gerüst aus M0: nur Bericht (Markdown auf stdout, optional JSON), keine PRs.
//
//	release-watcher [--root .] [--json report.json]
//
// Umgebungsvariable GITHUB_TOKEN (optional) wird als Bearer-Token gesendet.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/germebl/pqpam/internal/bom"
	"github.com/germebl/pqpam/internal/releasewatch"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "release-watcher:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("release-watcher", flag.ContinueOnError)
	root := fs.String("root", ".", "Repository-Wurzel")
	jsonOut := fs.String("json", "", "zusätzlich JSON-Bericht schreiben")
	api := fs.String("api", "https://api.github.com", "Basis-URL der GitHub-REST-API")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b, err := bom.Load(*root)
	if err != nil {
		return err
	}
	c := &releasewatch.Client{BaseURL: *api, Token: os.Getenv("GITHUB_TOKEN")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var results []releasewatch.Result
	failed := 0
	for _, s := range releasewatch.Sources {
		comp, ok := b.Component(s.Component)
		if !ok {
			return fmt.Errorf("Komponente %q fehlt in versions.yaml", s.Component)
		}
		tags, err := c.Tags(ctx, s.Repo, s.TagPrefix)
		var r releasewatch.Result
		if err != nil {
			failed++
			r = releasewatch.Result{Component: s.Component, Repo: s.Repo, Current: comp.Version, Docs: s.Docs, Error: err.Error()}
		} else {
			r = releasewatch.Evaluate(s, comp.Version, tags)
		}
		results = append(results, r)
	}
	fmt.Fprint(stdout, releasewatch.Markdown(results))
	if *jsonOut != "" {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(*jsonOut, append(data, '\n'), 0o644); err != nil {
			return err
		}
	}
	if failed == len(results) {
		return fmt.Errorf("keine Quelle erreichbar")
	}
	return nil
}
