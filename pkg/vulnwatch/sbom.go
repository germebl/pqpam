package vulnwatch

import (
	"encoding/json"
	"fmt"
	"io"
)

// Package ist ein Eintrag aus einer SBOM.
type Package struct {
	Name    string
	Version string
	PURL    string
	BOMRef  string
}

// CycloneDX-JSON: Felder `components[]` mit `name`, `version`, `purl`, `bom-ref` und
// verschachtelten `components` sowie `metadata.component`; Spezifikation:
// https://github.com/CycloneDX/specification/blob/master/schema/bom-1.6.schema.json
// (Referenzdoku https://cyclonedx.org/docs/1.6/json/).
type cdxComponent struct {
	BOMRef     string         `json:"bom-ref"`
	Name       string         `json:"name"`
	Version    string         `json:"version"`
	PURL       string         `json:"purl"`
	Components []cdxComponent `json:"components"`
}

type cdxBOM struct {
	BOMFormat  string         `json:"bomFormat"`
	Components []cdxComponent `json:"components"`
}

// ReadCycloneDX liest eine CycloneDX-SBOM im JSON-Format und liefert alle
// (auch verschachtelten) Komponenten. Doppelte Package-URLs werden zusammengefasst.
func ReadCycloneDX(r io.Reader) ([]Package, error) {
	var b cdxBOM
	if err := json.NewDecoder(r).Decode(&b); err != nil {
		return nil, fmt.Errorf("vulnwatch: SBOM nicht lesbar: %w", err)
	}
	if b.BOMFormat != "CycloneDX" {
		return nil, fmt.Errorf("vulnwatch: bomFormat %q, erwartet CycloneDX", b.BOMFormat)
	}
	var out []Package
	seen := map[string]bool{}
	var walk func([]cdxComponent)
	walk = func(cs []cdxComponent) {
		for _, c := range cs {
			key := c.PURL
			if key == "" {
				key = c.BOMRef + "|" + c.Name + "|" + c.Version
			}
			if !seen[key] {
				seen[key] = true
				out = append(out, Package{Name: c.Name, Version: c.Version, PURL: c.PURL, BOMRef: c.BOMRef})
			}
			walk(c.Components)
		}
	}
	walk(b.Components)
	return out, nil
}
