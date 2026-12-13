# SBOM-Testdaten

`vulnerable-test.cdx.json` ist eine künstliche CycloneDX-SBOM **ohne Bezug zum Produkt**. Sie enthält
`mlflow 0.4.0` und `jinja2 2.4.1`, die Beispielpakete aus der offiziellen OSV-Dokumentation
([POST /v1/querybatch](https://google.github.io/osv.dev/post-v1-querybatch/)), für die OSV bekannte
Schwachstellen liefert. Damit wird geprüft, dass `vuln-watch` einen Fund erkennt und einen
schema-gültigen Bericht schreibt (Abnahmekriterium M0).
