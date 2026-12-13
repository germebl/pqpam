// Package vulnwatch ist der öffentliche, wiederverwendbare Kern von vuln-watch:
// SBOMs lesen, Pakete bei OSV abfragen und einen Bericht im Format des
// Abschnitts `vulnerabilities` von status/schema/status.schema.json erzeugen.
//
// Das Paket wird vom privaten Repository pqpam-central importiert. Seine API ist
// deshalb stabil und ändert sich nur abwärtskompatibel:
//
//	ReadCycloneDX(r io.Reader) ([]Package, error)
//	NewOSVClient() *OSVClient
//	(*OSVClient).QueryBatch(ctx, []Package) ([][]VulnRef, error)
//	BuildReport(pkgs []Package, results [][]VulnRef, scannedAt time.Time) *status.Vulnerabilities
//	Scan(ctx, *OSVClient, []Package, time.Time) (*status.Vulnerabilities, error)
//
// Stand M0: keine Einstufung (P0–P3 nach security-policy.yaml folgt in M8).
// Das Schema verlangt für jeden Befund eine Klasse; bis zur Einstufung trägt
// jeder Befund PlaceholderClass und den Zustand "new". Counts bleiben leer.
//
// Öffentliche Läufe dürfen Befunde nicht ausgeben (SECURITY.md): das Paket
// schreibt nichts in Logs; Aufrufer entscheiden, wohin der Bericht geht.
package vulnwatch
