package vulnwatch

import (
	"context"
	"sort"
	"time"

	"github.com/germebl/pqpam/pkg/status"
)

// PlaceholderClass ist die Klasse aller Befunde, solange keine Einstufung
// stattfindet (M0–M7). Die Einstufung nach security-policy.yaml folgt in M8.
const PlaceholderClass = "P2"

// SourceOSV kennzeichnet Befunde aus OSV querybatch (Name wie in security-policy.yaml `sources`).
const SourceOSV = "osv-querybatch"

// BuildReport fasst Abfrageergebnisse zum Abschnitt `vulnerabilities` zusammen.
// Doppelte Befunde (gleiche ID, Komponente, Version) erscheinen einmal; die
// Reihenfolge ist deterministisch.
func BuildReport(pkgs []Package, results [][]VulnRef, scannedAt time.Time) *status.Vulnerabilities {
	type key struct{ id, comp, ver string }
	seen := map[key]bool{}
	var findings []status.Finding
	for i, refs := range results {
		if i >= len(pkgs) {
			break
		}
		p := pkgs[i]
		comp := p.PURL
		if comp == "" {
			comp = p.Name
		}
		for _, r := range refs {
			k := key{r.ID, comp, p.Version}
			if seen[k] {
				continue
			}
			seen[k] = true
			findings = append(findings, status.Finding{
				ID:               r.ID,
				Component:        comp,
				InstalledVersion: installedVersion(p),
				Class:            PlaceholderClass,
				State:            "new",
				Sources:          []string{SourceOSV},
			})
		}
	}
	sort.Slice(findings, func(a, b int) bool {
		if findings[a].Component != findings[b].Component {
			return findings[a].Component < findings[b].Component
		}
		return findings[a].ID < findings[b].ID
	})
	return &status.Vulnerabilities{
		ScannedAt: scannedAt.UTC().Format(time.RFC3339),
		Findings:  findings,
	}
}

func installedVersion(p Package) string {
	if p.Version != "" {
		return p.Version
	}
	return "unbekannt"
}

// Scan fragt alle Pakete ab und liefert den Bericht.
func Scan(ctx context.Context, c *OSVClient, pkgs []Package, scannedAt time.Time) (*status.Vulnerabilities, error) {
	results, err := c.QueryBatch(ctx, pkgs)
	if err != nil {
		return nil, err
	}
	return BuildReport(pkgs, results, scannedAt), nil
}
