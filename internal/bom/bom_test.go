package bom

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot liefert die Wurzel des Repositorys (zwei Ebenen über internal/bom).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// copyRepo kopiert alles, was Generierung und Prüfung brauchen, in ein temporäres Verzeichnis.
func copyRepo(t *testing.T) string {
	t.Helper()
	src := repoRoot(t)
	dst := t.TempDir()
	paths := []string{VersionsFile, SchemaFile, "go.mod", "status/schema/status.schema.json"}
	for _, tg := range Targets {
		paths = append(paths, tg.Output)
		if tg.Template != "" {
			paths = append(paths, tg.Template)
		}
	}
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Join(src, p))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dst, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, p), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func TestRepositoryIsInSync(t *testing.T) {
	root := repoRoot(t)
	b, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	drifts, err := Check(root, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(drifts) > 0 {
		t.Fatalf("generierte Dateien weichen ab: %v", drifts)
	}
}

// Abnahmekriterium M0: eine absichtliche Handänderung an einer generierten Datei lässt die Prüfung fehlschlagen.
func TestHandEditIsDetected(t *testing.T) {
	for _, tg := range Targets {
		t.Run(tg.Output, func(t *testing.T) {
			root := copyRepo(t)
			p := filepath.Join(root, tg.Output)
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, append(data, []byte("\n# Handänderung\n")...), 0o644); err != nil {
				t.Fatal(err)
			}
			b, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			drifts, err := Check(root, b)
			if err != nil {
				t.Fatal(err)
			}
			if len(drifts) != 1 || drifts[0].Path != tg.Output {
				t.Fatalf("Handänderung an %s nicht erkannt: %v", tg.Output, drifts)
			}
		})
	}
}

func TestMissingGeneratedFileIsDetected(t *testing.T) {
	root := copyRepo(t)
	if err := os.Remove(filepath.Join(root, "deploy/compose/compose.yaml")); err != nil {
		t.Fatal(err)
	}
	b, _ := Load(root)
	drifts, _ := Check(root, b)
	if len(drifts) != 1 {
		t.Fatalf("fehlende Datei nicht erkannt: %v", drifts)
	}
}

func TestGoModToolchainMustMatch(t *testing.T) {
	root := copyRepo(t)
	gomod := filepath.Join(root, "go.mod")
	data, _ := os.ReadFile(gomod)
	b, _ := Load(root)
	goc, _ := b.Component("go")
	edited := strings.ReplaceAll(string(data), "toolchain go"+goc.Version, "toolchain go1.27.0")
	if err := os.WriteFile(gomod, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	drifts, _ := Check(root, b)
	if len(drifts) != 1 || drifts[0].Path != "go.mod" {
		t.Fatalf("abweichende toolchain-Direktive nicht erkannt: %v", drifts)
	}
}

// Ein simulierter Renovate-PR hebt die Test-Abhängigkeit an: nach erneuter Generierung ist alles konsistent,
// ohne Generierung schlägt die Prüfung fehl.
func TestSimulatedCanaryBump(t *testing.T) {
	root := copyRepo(t)
	vf := filepath.Join(root, VersionsFile)
	data, _ := os.ReadFile(vf)
	b, _ := Load(root)
	old := b.Canary[0]
	bumped := strings.Replace(string(data),
		"version: "+old.Version+", image: "+old.Image+", digest: \""+old.Digest+"\"",
		"version: 99.0.0, image: "+old.Image+", digest: \"sha256:"+strings.Repeat("a", 64)+"\"", 1)
	if bumped == string(data) {
		t.Fatal("Canary-Zeile nicht im erwarteten Renovate-Format")
	}
	if err := os.WriteFile(vf, []byte(bumped), 0o644); err != nil {
		t.Fatal(err)
	}
	nb, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if drifts, _ := Check(root, nb); len(drifts) == 0 {
		t.Fatal("Version angehoben, aber Doku nicht neu generiert – Prüfung hätte fehlschlagen müssen")
	}
	files, err := Generate(root, nb)
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(root, files); err != nil {
		t.Fatal(err)
	}
	if drifts, _ := Check(root, nb); len(drifts) != 0 {
		t.Fatalf("nach Generierung noch Abweichungen: %v", drifts)
	}
}

func TestSchemaRejectsInvalidBOM(t *testing.T) {
	schema, err := os.ReadFile(filepath.Join(repoRoot(t), SchemaFile))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"Image ohne Digest":       "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0, image: docker.io/library/x }\n",
		"Version als Zahl":        "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 18.7 }\n",
		"kurzer Digest":           "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0, image: docker.io/library/x, digest: \"sha256:abc\" }\n",
		"Digest und Pending":      "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0, image: docker.io/library/x, digest: \"sha256:" + strings.Repeat("a", 64) + "\", digestPending: \"Begründung lang genug\" }\n",
		"Quelle ohne SHA-256":     "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0, source: \"https://example.invalid/x.tar.gz\" }\n",
		"unbekanntes Feld":        "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0, foo: bar }\n",
		"Image mit Tag":           "bom: 2026.12.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0, image: \"docker.io/library/x:1\", digest: \"sha256:" + strings.Repeat("a", 64) + "\" }\n",
		"BOM-Version ungültig":    "bom: 2026.13.0\ntools: {}\ncomponents:\n  x: { version: 1.0.0 }\n",
		"Werkzeug ohne Prüfsumme": "bom: 2026.12.0\ntools:\n  t: { version: 1.0.0, release: \"https://example.invalid/t\" }\ncomponents:\n  x: { version: 1.0.0 }\n",
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(doc), schema); err == nil {
				t.Fatal("ungültige BOM wurde akzeptiert")
			}
		})
	}
}

func TestPURL(t *testing.T) {
	d := "sha256:" + strings.Repeat("a", 64)
	cases := []struct {
		c    Component
		want string
	}{
		{Component{Name: "openbao", Version: "2.7.3", Image: "ghcr.io/openbao/openbao", Digest: d}, "pkg:docker/openbao/openbao@sha256%3A" + strings.Repeat("a", 64) + "?repository_url=ghcr.io"},
		{Component{Name: "postgresql", Version: "18.7", Image: "docker.io/library/postgres", Digest: d}, "pkg:docker/library/postgres@sha256%3A" + strings.Repeat("a", 64)},
		{Component{Name: "keycloak", Version: "26.8.2", Image: "quay.io/keycloak/keycloak"}, "pkg:docker/keycloak/keycloak@26.8.2?repository_url=quay.io"},
		{Component{Name: "guacamole", Version: "1.6.0", Source: "https://downloads.apache.org/x.tar.gz", SHA256: strings.Repeat("b", 64)}, "pkg:generic/guacamole-server@1.6.0?checksum=sha256%3A" + strings.Repeat("b", 64) + "&download_url=https%3A%2F%2Fdownloads.apache.org%2Fx.tar.gz"},
		{Component{Name: "go", Version: "1.27.5"}, ""},
	}
	for _, c := range cases {
		if got := c.c.PURL(); got != c.want {
			t.Errorf("%s: PURL = %q, erwartet %q", c.c.Name, got, c.want)
		}
	}
}
