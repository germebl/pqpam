// Package releasewatch erkennt neue Versionen von BOM-Komponenten ohne
// Container-Datasource (für Renovate unsichtbar): guacamole-server, nginx,
// OpenSSL und openbao-plugins. Quelle sind die Git-Tags der offiziellen
// GitHub-Repositories.
//
// GitHub REST "List matching references":
// GET /repos/{owner}/{repo}/git/matching-refs/tags/{prefix}
// https://docs.github.com/rest/git/refs#list-matching-references
// (OpenAPI: https://github.com/github/rest-api-description, operationId git/list-matching-refs;
// der Endpunkt ist nicht paginiert und liefert ein Array von {ref, ...}).
package releasewatch

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Source beschreibt, wo neue Versionen einer Komponente erscheinen.
type Source struct {
	Component string         // Name in versions.yaml
	Repo      string         // owner/repo auf GitHub
	TagPrefix string         // Präfix für matching-refs (ohne "tags/")
	Pattern   *regexp.Regexp // erste Gruppe = Version X.Y.Z; Vorabversionen passen nicht
	Docs      string         // offizielle Release-Seite
}

// Sources sind die überwachten Komponenten. Tag-Formate am 13.12.2026 per
// `git ls-remote --tags` geprüft (siehe docs/specs/M0.md).
var Sources = []Source{
	{"guacamole", "apache/guacamole-server", "", regexp.MustCompile(`^(\d+\.\d+\.\d+)$`), "https://guacamole.apache.org/releases/"},
	{"nginx", "nginx/nginx", "release-", regexp.MustCompile(`^release-(\d+\.\d+\.\d+)$`), "https://nginx.org/en/CHANGES"},
	{"openssl", "openssl/openssl", "openssl-", regexp.MustCompile(`^openssl-(\d+\.\d+\.\d+)$`), "https://github.com/openssl/openssl/releases"},
	{"openbao-plugin-secrets-ldap", "openbao/openbao-plugins", "secrets-ldap-v", regexp.MustCompile(`^secrets-ldap-v(\d+\.\d+\.\d+)$`), "https://github.com/openbao/openbao-plugins/releases"},
	{"openbao-plugin-auth-ldap", "openbao/openbao-plugins", "auth-ldap-v", regexp.MustCompile(`^auth-ldap-v(\d+\.\d+\.\d+)$`), "https://github.com/openbao/openbao-plugins/releases"},
}

// Client liest Tags über die GitHub-REST-API.
type Client struct {
	BaseURL string // Standard https://api.github.com
	Token   string // optional (GITHUB_TOKEN); erhöht das Rate-Limit
	HTTP    *http.Client
}

// APIVersion laut https://docs.github.com/rest/about-the-rest-api/api-versions
// (Header X-GitHub-Api-Version; Version in der OpenAPI-Beschreibung enthalten).
const APIVersion = "2022-11-28"

// Tags liefert alle Tag-Namen eines Repositorys mit dem Präfix.
func (c *Client) Tags(ctx context.Context, repo, prefix string) ([]string, error) {
	base := c.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	// Ohne Präfix "tags" statt "tags/" anfragen: ein abschließender Schrägstrich wird nicht akzeptiert;
	// laut Doku liefert der Endpunkt alle Refs, die mit :ref beginnen.
	ref := "tags"
	if prefix != "" {
		ref += "/" + prefix
	}
	url := strings.TrimRight(base, "/") + "/repos/" + repo + "/git/matching-refs/" + ref
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", APIVersion)
	req.Header.Set("User-Agent", "pqpam-release-watcher")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return nil, fmt.Errorf("%s: GitHub antwortete %s: %s", repo, res.Status, strings.TrimSpace(string(msg)))
	}
	var refs []struct {
		Ref string `json:"ref"`
	}
	if err := json.NewDecoder(res.Body).Decode(&refs); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, strings.TrimPrefix(r.Ref, "refs/tags/"))
	}
	return out, nil
}

// Result ist die Bewertung einer Komponente.
type Result struct {
	Component  string `json:"component"`
	Repo       string `json:"repo"`
	Current    string `json:"current"`
	LatestLine string `json:"latestInLine"` // neueste Version mit gleichem Major.Minor
	Latest     string `json:"latest"`       // neueste Version insgesamt
	UpdateType string `json:"updateType"`   // none | patch | minor | major
	Docs       string `json:"docs"`
	Error      string `json:"error,omitempty"`
}

// Evaluate wählt aus Tag-Namen die relevanten Versionen.
func Evaluate(s Source, current string, tags []string) Result {
	r := Result{Component: s.Component, Repo: s.Repo, Current: current, Docs: s.Docs, LatestLine: current, Latest: current, UpdateType: "none"}
	cur, ok := parse(current)
	if !ok {
		r.Error = "aktuelle Version " + current + " ist nicht X.Y.Z"
		return r
	}
	best, bestLine := cur, cur
	for _, t := range tags {
		m := s.Pattern.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		v, ok := parse(m[1])
		if !ok {
			continue
		}
		if less(best, v) {
			best = v
		}
		if v[0] == cur[0] && v[1] == cur[1] && less(bestLine, v) {
			bestLine = v
		}
	}
	r.Latest, r.LatestLine = format(best), format(bestLine)
	switch {
	case best[0] > cur[0]:
		r.UpdateType = "major"
	case best[1] > cur[1]:
		r.UpdateType = "minor"
	case best[2] > cur[2]:
		r.UpdateType = "patch"
	}
	return r
}

type version [3]int

func parse(s string) (version, bool) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return version{}, false
	}
	var v version
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return version{}, false
		}
		v[i] = n
	}
	return v, true
}

func less(a, b version) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func format(v version) string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// Markdown formatiert die Ergebnisse als Tabelle.
func Markdown(results []Result) string {
	var b strings.Builder
	b.WriteString("# release-watcher\n\n| Komponente | BOM | neueste in Linie | neueste | Update | Quelle |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, r := range results {
		upd := r.UpdateType
		if r.Error != "" {
			upd = "Fehler: " + r.Error
		} else if r.LatestLine != r.Current && r.UpdateType != "patch" {
			upd += " (Patch in Linie verfügbar)"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | [%s](%s) |\n", r.Component, r.Current, r.LatestLine, r.Latest, upd, r.Repo, r.Docs)
	}
	return b.String()
}
