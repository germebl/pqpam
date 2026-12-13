// Package workflowcheck prüft GitHub-Actions-Workflows auf die Regeln aus CLAUDE.md:
//   - keine selbst gehosteten Runner (`runs-on` nur GitHub-gehostete Labels),
//   - jede Action per vollständigem Commit-SHA gepinnt,
//   - minimale `permissions:` pro Job (jeder Job deklariert sie ausdrücklich),
//   - Workflows mit Repository-Secrets laufen nicht auf `pull_request`/`pull_request_target`.
//
// Syntax laut https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
// (runs-on, jobs.<id>.permissions, jobs.<id>.steps[*].uses, jobs.<id>.uses).
package workflowcheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Finding ist ein Regelverstoß.
type Finding struct {
	File string
	Job  string
	Msg  string
}

func (f Finding) String() string {
	if f.Job == "" {
		return f.File + ": " + f.Msg
	}
	return f.File + " [" + f.Job + "]: " + f.Msg
}

var (
	shaPinned   = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._/-]+@[0-9a-f]{40}$`)
	dockerPin   = regexp.MustCompile(`^docker://[^@]+@sha256:[0-9a-f]{64}$`)
	secretUse   = regexp.MustCompile(`secrets\.([A-Za-z_][A-Za-z0-9_]*)`)
	selfHosted  = "self-hosted"
	prTriggers  = []string{"pull_request", "pull_request_target"}
	allowedHost = regexp.MustCompile(`^(ubuntu|windows|macos)-[a-z0-9.-]+$`)
)

// CheckDir prüft alle *.yml/*.yaml in dir.
func CheckDir(dir string) ([]Finding, error) {
	var files []string
	for _, pat := range []string{"*.yml", "*.yaml"} {
		m, err := filepath.Glob(filepath.Join(dir, pat))
		if err != nil {
			return nil, err
		}
		files = append(files, m...)
	}
	sort.Strings(files)
	var out []Finding
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		fs, err := Check(filepath.Base(f), data)
		if err != nil {
			return nil, err
		}
		out = append(out, fs...)
	}
	return out, nil
}

type workflow struct {
	On   yaml.Node      `yaml:"on"`
	Jobs map[string]job `yaml:"jobs"`
}

type job struct {
	RunsOn      yaml.Node `yaml:"runs-on"`
	Permissions yaml.Node `yaml:"permissions"`
	Uses        string    `yaml:"uses"`
	Steps       []struct {
		Uses string `yaml:"uses"`
	} `yaml:"steps"`
}

// Check prüft einen einzelnen Workflow.
func Check(name string, data []byte) ([]Finding, error) {
	var wf workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var out []Finding
	add := func(j, msg string, a ...any) { out = append(out, Finding{name, j, fmt.Sprintf(msg, a...)}) }

	if len(wf.Jobs) == 0 {
		add("", "keine Jobs gefunden")
	}
	ids := make([]string, 0, len(wf.Jobs))
	for id := range wf.Jobs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		j := wf.Jobs[id]
		if j.Permissions.Kind == 0 {
			add(id, "keine job-spezifischen `permissions:` gesetzt")
		}
		if j.Uses != "" {
			if !strings.HasPrefix(j.Uses, "./") && !shaPinned.MatchString(j.Uses) {
				add(id, "wiederverwendbarer Workflow %q ist nicht per Commit-SHA gepinnt", j.Uses)
			}
		} else {
			for _, label := range runsOnLabels(&j.RunsOn) {
				switch {
				case strings.EqualFold(label, selfHosted):
					add(id, "nutzt selbst gehosteten Runner")
				case strings.Contains(label, "${{"):
					// Matrix-Ausdruck: Werte werden über die Matrix geprüft.
				case !allowedHost.MatchString(label):
					add(id, "runs-on %q ist kein GitHub-gehostetes Label", label)
				}
			}
			if j.RunsOn.Kind == yaml.MappingNode {
				add(id, "runs-on mit group/labels (Runner-Gruppe) ist nicht erlaubt")
			}
		}
		for _, s := range j.Steps {
			if s.Uses == "" || strings.HasPrefix(s.Uses, "./") {
				continue
			}
			if !shaPinned.MatchString(s.Uses) && !dockerPin.MatchString(s.Uses) {
				add(id, "Action %q ist nicht per Commit-SHA gepinnt", s.Uses)
			}
		}
	}
	// Matrix-Werte mit self-hosted erkennen (einfacher Textscan, konservativ).
	if strings.Contains(string(data), selfHosted) {
		add("", "Text %q kommt im Workflow vor", selfHosted)
	}
	// Secrets (außer GITHUB_TOKEN) nicht auf pull_request-Ereignissen.
	if usesRepoSecrets(data) {
		for _, t := range triggers(&wf.On) {
			for _, pr := range prTriggers {
				if t == pr {
					add("", "nutzt Repository-Secrets und wird durch %s ausgelöst", pr)
				}
			}
		}
	}
	return out, nil
}

func runsOnLabels(n *yaml.Node) []string {
	switch n.Kind {
	case yaml.ScalarNode:
		return []string{n.Value}
	case yaml.SequenceNode:
		var out []string
		for _, c := range n.Content {
			out = append(out, c.Value)
		}
		return out
	case yaml.MappingNode:
		var out []string
		for i := 0; i+1 < len(n.Content); i += 2 {
			out = append(out, runsOnLabels(n.Content[i+1])...)
		}
		return out
	}
	return nil
}

func triggers(n *yaml.Node) []string {
	switch n.Kind {
	case yaml.ScalarNode:
		return []string{n.Value}
	case yaml.SequenceNode:
		var out []string
		for _, c := range n.Content {
			out = append(out, c.Value)
		}
		return out
	case yaml.MappingNode:
		var out []string
		for i := 0; i < len(n.Content); i += 2 {
			out = append(out, n.Content[i].Value)
		}
		return out
	}
	return nil
}

func usesRepoSecrets(data []byte) bool {
	for _, m := range secretUse.FindAllStringSubmatch(string(data), -1) {
		if m[1] != "GITHUB_TOKEN" {
			return true
		}
	}
	return false
}
