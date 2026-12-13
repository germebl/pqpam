package bom

import (
	"net/url"
	"strings"

	"github.com/germebl/pqpam/pkg/status"
)

// PURL bildet eine Package-URL für Komponenten mit Image oder Quellpaket.
//
// Typ docker: Namespace = Registry-Pfad, Version bevorzugt der Digest, Registry als
// Qualifier repository_url (https://github.com/package-url/purl-spec/blob/main/types/docker-definition.json).
// Typ generic: download_url und checksum als Qualifier
// (https://github.com/package-url/purl-spec/blob/main/types/generic-definition.json).
// CPE-Namen werden in M0 nicht vergeben (nicht verifiziert – im Pilot testen), siehe docs/specs/M0.md.
func (c Component) PURL() string {
	switch {
	case c.Image != "":
		registry, path, _ := strings.Cut(c.Image, "/")
		version := c.Version
		if c.Digest != "" {
			// ":" → "%3A" wie im Spezifikationsbeispiel
			version = strings.ReplaceAll(c.Digest, ":", "%3A")
		}
		p := "pkg:docker/" + path + "@" + version
		if registry != "docker.io" {
			p += "?repository_url=" + registry
		}
		return p
	case strings.HasPrefix(c.Source, "https://") && c.SHA256 != "":
		name := c.Name
		if c.Name == "guacamole" {
			name = "guacamole-server"
		}
		q := url.Values{}
		q.Set("download_url", c.Source)
		q.Set("checksum", "sha256:"+c.SHA256)
		return "pkg:generic/" + name + "@" + c.Version + "?" + q.Encode()
	}
	return ""
}

// StatusBOM wandelt die BOM in den Abschnitt `bom` von status.json.
func (b *BOM) StatusBOM() status.BOM {
	out := status.BOM{Version: b.Version}
	for _, c := range b.Components {
		out.Components = append(out.Components, status.Component{
			Name: c.Name, Version: c.Version, Image: c.Image, Digest: c.Digest, PURL: c.PURL(),
		})
	}
	return out
}
