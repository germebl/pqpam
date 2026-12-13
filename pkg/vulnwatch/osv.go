package vulnwatch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultOSVBaseURL ist der öffentliche OSV-Endpunkt.
// POST /v1/querybatch: https://google.github.io/osv.dev/post-v1-querybatch/
// (Quelltext der Doku: https://github.com/google/osv.dev/blob/master/docs/api/post-v1-querybatch.md).
const DefaultOSVBaseURL = "https://api.osv.dev"

// DefaultBatchSize begrenzt die Anfragen pro querybatch-Aufruf. OSV dokumentiert
// keine feste Obergrenze für die Zahl der Queries (nicht verifiziert – im Pilot testen);
// 500 ist ein konservativer Wert.
const DefaultBatchSize = 500

// OSVClient fragt die OSV-API ab.
type OSVClient struct {
	BaseURL   string
	HTTP      *http.Client
	BatchSize int
	UserAgent string
}

// NewOSVClient liefert einen Client mit Standardwerten.
func NewOSVClient() *OSVClient {
	return &OSVClient{
		BaseURL:   DefaultOSVBaseURL,
		HTTP:      &http.Client{Timeout: 60 * time.Second},
		BatchSize: DefaultBatchSize,
		UserAgent: "pqpam-vuln-watch",
	}
}

// VulnRef ist ein Treffer aus querybatch (die API liefert nur id und modified).
type VulnRef struct {
	ID       string `json:"id"`
	Modified string `json:"modified"`
}

type osvPackage struct {
	Name      string `json:"name,omitempty"`
	Ecosystem string `json:"ecosystem,omitempty"`
	PURL      string `json:"purl,omitempty"`
}

type osvQuery struct {
	Version   string     `json:"version,omitempty"`
	Package   osvPackage `json:"package"`
	PageToken string     `json:"page_token,omitempty"`
}

type osvBatchResponse struct {
	Results []struct {
		Vulns         []VulnRef `json:"vulns"`
		NextPageToken string    `json:"next_page_token"`
	} `json:"results"`
}

// Queryable meldet, ob ein Paket bei OSV abgefragt werden kann (Package-URL vorhanden).
func (p Package) Queryable() bool { return strings.HasPrefix(p.PURL, "pkg:") }

// query baut die Anfrage. Regel laut Doku: entweder `version` oder eine versionierte
// Package-URL, nicht beides (sonst 400 Bad Request).
func (p Package) query() osvQuery {
	purl := p.PURL
	if i := strings.IndexAny(purl, "?#"); i >= 0 {
		purl = purl[:i] // Qualifier/Subpfad gehören nicht zur Paketidentität bei OSV (nicht verifiziert – im Pilot testen)
	}
	q := osvQuery{Package: osvPackage{PURL: purl}}
	if !hasPURLVersion(purl) && p.Version != "" {
		q.Version = p.Version
	}
	return q
}

func hasPURLVersion(purl string) bool {
	// Das Versions-Trennzeichen "@" steht nach dem letzten "/" (Namespaces können "@" nur kodiert enthalten).
	return strings.Contains(purl[strings.LastIndex(purl, "/")+1:], "@")
}

// QueryBatch fragt alle abfragbaren Pakete ab. Das Ergebnis hat dieselbe Länge und
// Reihenfolge wie pkgs; nicht abfragbare Pakete erhalten nil. Seiten (next_page_token)
// werden laut Doku einzeln nachgeladen.
func (c *OSVClient) QueryBatch(ctx context.Context, pkgs []Package) ([][]VulnRef, error) {
	results := make([][]VulnRef, len(pkgs))
	var idx []int
	for i, p := range pkgs {
		if p.Queryable() {
			idx = append(idx, i)
		}
	}
	size := c.BatchSize
	if size <= 0 {
		size = DefaultBatchSize
	}
	for start := 0; start < len(idx); start += size {
		end := min(start+size, len(idx))
		pending := map[int]osvQuery{}
		for _, i := range idx[start:end] {
			pending[i] = pkgs[i].query()
		}
		for len(pending) > 0 {
			order := make([]int, 0, len(pending))
			for _, i := range idx[start:end] {
				if _, ok := pending[i]; ok {
					order = append(order, i)
				}
			}
			queries := make([]osvQuery, len(order))
			for k, i := range order {
				queries[k] = pending[i]
			}
			resp, err := c.post(ctx, queries)
			if err != nil {
				return nil, err
			}
			if len(resp.Results) != len(queries) {
				return nil, fmt.Errorf("vulnwatch: OSV lieferte %d Ergebnisse für %d Anfragen", len(resp.Results), len(queries))
			}
			next := map[int]osvQuery{}
			for k, i := range order {
				results[i] = append(results[i], resp.Results[k].Vulns...)
				if tok := resp.Results[k].NextPageToken; tok != "" {
					q := pending[i]
					q.PageToken = tok
					next[i] = q
				}
			}
			pending = next
		}
	}
	return results, nil
}

func (c *OSVClient) post(ctx context.Context, queries []osvQuery) (*osvBatchResponse, error) {
	body, err := json.Marshal(map[string]any{"queries": queries})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/v1/querybatch", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("vulnwatch: OSV nicht erreichbar: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return nil, fmt.Errorf("vulnwatch: OSV antwortete %s: %s", res.Status, strings.TrimSpace(string(msg)))
	}
	var out osvBatchResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("vulnwatch: OSV-Antwort nicht lesbar: %w", err)
	}
	return &out, nil
}
