package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germebl/pqpam/pkg/status"
)

// Abnahmekriterium M0: vuln-watch erzeugt gegen eine Test-SBOM mit bekannter verwundbarer
// Testabhängigkeit einen Bericht, der den Fund enthält und gegen das Schema validiert.
// Die Konsole nennt den Fund nicht.
func TestReportContainsFindingButLogDoesNot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Queries []struct {
				Package struct{ PURL string } `json:"package"`
			} `json:"queries"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		var res []map[string]any
		for _, q := range req.Queries {
			if q.Package.PURL == "pkg:pypi/jinja2@2.4.1" {
				res = append(res, map[string]any{"vulns": []map[string]string{{"id": "GHSA-462w-v97r-4m45", "modified": "2023-03-10T05:23:41Z"}}})
			} else {
				res = append(res, map[string]any{})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": res})
	}))
	defer srv.Close()

	out := filepath.Join(t.TempDir(), "report.json")
	var stdout bytes.Buffer
	err := run([]string{
		"--root", "../..",
		"--sbom", "../../test/fixtures/sbom/vulnerable-test.cdx.json",
		"--commit", strings.Repeat("0", 40),
		"--osv-url", srv.URL,
		"--out", out,
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := status.Validate(data); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("GHSA-462w-v97r-4m45")) {
		t.Fatal("Bericht enthält den Fund nicht")
	}
	if strings.Contains(stdout.String(), "GHSA") {
		t.Fatalf("Konsolenausgabe nennt Befunde: %q", stdout.String())
	}
}

func TestRequiresSBOM(t *testing.T) {
	if err := run([]string{"--root", "../.."}, &bytes.Buffer{}); err == nil {
		t.Fatal("ohne --sbom gestartet")
	}
}
