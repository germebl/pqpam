package vulnwatch

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/germebl/pqpam/pkg/status"
)

const fixture = "../../test/fixtures/sbom/vulnerable-test.cdx.json"

func readFixture(t *testing.T) []Package {
	t.Helper()
	f, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	pkgs, err := ReadCycloneDX(f)
	if err != nil {
		t.Fatal(err)
	}
	return pkgs
}

func TestReadCycloneDX(t *testing.T) {
	pkgs := readFixture(t)
	// mlflow (doppelt → einmal), verschachteltes jinja2, Paket ohne purl
	if len(pkgs) != 3 {
		t.Fatalf("erwartet 3 Pakete, bekommen %d: %+v", len(pkgs), pkgs)
	}
	if _, err := ReadCycloneDX(strings.NewReader(`{"bomFormat":"SPDX"}`)); err == nil {
		t.Fatal("Nicht-CycloneDX akzeptiert")
	}
}

func TestQueryRules(t *testing.T) {
	cases := []struct {
		p       Package
		purl    string
		version string
	}{
		{Package{PURL: "pkg:pypi/jinja2@3.1.4", Version: "3.1.4"}, "pkg:pypi/jinja2@3.1.4", ""},
		{Package{PURL: "pkg:pypi/jinja2", Version: "3.1.4"}, "pkg:pypi/jinja2", "3.1.4"},
		{Package{PURL: "pkg:deb/debian/openssl@3.5.1-1?arch=amd64&distro=debian-13", Version: "3.5.1-1"}, "pkg:deb/debian/openssl@3.5.1-1", ""},
		{Package{PURL: "pkg:npm/%40scope/name@1.0.0"}, "pkg:npm/%40scope/name@1.0.0", ""},
	}
	for _, c := range cases {
		q := c.p.query()
		if q.Package.PURL != c.purl || q.Version != c.version {
			t.Errorf("%s: purl=%q version=%q, erwartet %q/%q", c.p.PURL, q.Package.PURL, q.Version, c.purl, c.version)
		}
	}
}

// osvMock beantwortet querybatch wie in der Doku (Sample 200 response) und testet Paginierung.
func osvMock(t *testing.T, calls *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/querybatch" {
			http.Error(w, "falscher Endpunkt", http.StatusNotFound)
			return
		}
		var req struct {
			Queries []osvQuery `json:"queries"`
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		type result struct {
			Vulns         []VulnRef `json:"vulns,omitempty"`
			NextPageToken string    `json:"next_page_token,omitempty"`
		}
		var res []result
		for _, q := range req.Queries {
			if q.Version != "" && strings.Contains(q.Package.PURL, "@") {
				http.Error(w, "version und versionierte purl", http.StatusBadRequest)
				return
			}
			switch {
			case q.Package.PURL == "pkg:pypi/mlflow@0.4.0" && q.PageToken == "":
				res = append(res, result{Vulns: []VulnRef{{ID: "GHSA-vqj2-4v8m-8vrq", Modified: "2023-03-14T05:47:39.989396Z"}}, NextPageToken: "seite-2"})
			case q.Package.PURL == "pkg:pypi/mlflow@0.4.0" && q.PageToken == "seite-2":
				res = append(res, result{Vulns: []VulnRef{{ID: "PYSEC-2022-28", Modified: "2022-03-02T06:39:30.836439Z"}, {ID: "GHSA-vqj2-4v8m-8vrq"}}})
			case q.Package.PURL == "pkg:pypi/jinja2@2.4.1":
				res = append(res, result{Vulns: []VulnRef{{ID: "GHSA-462w-v97r-4m45", Modified: "2023-03-10T05:23:41.874079Z"}}})
			default:
				res = append(res, result{})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": res})
	}))
}

func TestScanFindsKnownVulnerabilityAndValidates(t *testing.T) {
	var calls int32
	srv := osvMock(t, &calls)
	defer srv.Close()
	c := NewOSVClient()
	c.BaseURL = srv.URL
	pkgs := readFixture(t)
	scanned := time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC)
	v, err := Scan(context.Background(), c, pkgs, scanned)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, f := range v.Findings {
		ids[f.ID] = true
		if f.Class != PlaceholderClass || f.State != "new" {
			t.Errorf("unerwartete Einstufung: %+v", f)
		}
	}
	for _, want := range []string{"GHSA-vqj2-4v8m-8vrq", "PYSEC-2022-28", "GHSA-462w-v97r-4m45"} {
		if !ids[want] {
			t.Errorf("Befund %s fehlt: %+v", want, v.Findings)
		}
	}
	if len(v.Findings) != 3 {
		t.Errorf("Duplikate nicht entfernt: %+v", v.Findings)
	}
	if calls != 2 {
		t.Errorf("Paginierung: erwartet 2 Aufrufe, bekommen %d", calls)
	}
	doc := &status.Document{
		SchemaVersion:   status.SchemaVersion,
		GeneratedAt:     scanned.Format(time.RFC3339),
		Source:          status.Source{Kind: "nightly", Commit: strings.Repeat("0", 40)},
		BOM:             status.BOM{Version: "2026.12.0", Components: []status.Component{}},
		Vulnerabilities: v,
	}
	if _, err := status.Marshal(doc); err != nil {
		t.Fatalf("Bericht verletzt das Schema: %v", err)
	}
}

func TestBatchSplitting(t *testing.T) {
	var calls int32
	srv := osvMock(t, &calls)
	defer srv.Close()
	c := NewOSVClient()
	c.BaseURL = srv.URL
	c.BatchSize = 1
	res, err := c.QueryBatch(context.Background(), readFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 3 || res[2] != nil {
		t.Fatalf("Ergebnisliste falsch: %+v", res)
	}
	if calls != 3 { // mlflow (2 Seiten) + jinja2; Paket ohne purl wird nicht abgefragt
		t.Fatalf("erwartet 3 Aufrufe, bekommen %d", calls)
	}
}

func TestOSVErrorIsReported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "kaputt", http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := NewOSVClient()
	c.BaseURL = srv.URL
	if _, err := c.QueryBatch(context.Background(), readFixture(t)); err == nil {
		t.Fatal("Fehler von OSV nicht gemeldet")
	}
}

// TestRealOSV fragt die echte OSV-API ab (nur mit PQPAM_OSV_INTEGRATION=1, z. B. in CI).
func TestRealOSV(t *testing.T) {
	if os.Getenv("PQPAM_OSV_INTEGRATION") != "1" {
		t.Skip("PQPAM_OSV_INTEGRATION=1 nicht gesetzt")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	v, err := Scan(ctx, NewOSVClient(), readFixture(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Findings) == 0 {
		t.Fatal("OSV lieferte für die Test-SBOM keinen Befund")
	}
	doc := &status.Document{
		SchemaVersion: status.SchemaVersion, GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Source: status.Source{Kind: "nightly", Commit: strings.Repeat("0", 40)},
		BOM:    status.BOM{Version: "2026.12.0", Components: []status.Component{}}, Vulnerabilities: v,
	}
	if _, err := status.Marshal(doc); err != nil {
		t.Fatal(err)
	}
}
