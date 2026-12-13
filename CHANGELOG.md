# Changelog

Alle nennenswerten Änderungen an diesem Projekt. Format nach [Keep a Changelog 1.1.0](https://keepachangelog.com/de/1.1.0/);
Releases folgen der BOM-Version (`YYYY.MM.n`).

## [Unreleased]

### Added

- ADR-0003: Review-Gate über die Entwicklungszentrale (Status `central/review`), Projekt-Skills, Pflicht-Plugins,
  Benutzerdoku auf GitHub Pages; `CLAUDE.md` (Arbeitsweise) entsprechend ergänzt.
- M0 Fundament: Go-Modul (`go 1.27.0`, `toolchain go1.27.5`) und Verzeichnisgerüst laut Konzept,
  öffentliche Pakete `pkg/status` und `pkg/vulnwatch`.
- `pqpamctl bom`: validiert `versions.yaml` gegen `schema/versions.schema.json` und generiert
  `deploy/compose/compose.yaml` (Profile edge, core, vault, access, data, idp), `deploy/helm/pqpam/Chart.yaml`,
  `deploy/helm/pqpam/values.versions.yaml`, `docs/site/reference/versions.md` und `pkg/status/status.schema.json`;
  `--check` erkennt Abweichungen und Handänderungen.
- `pqpamctl status` (status.json mit Schema-Validierung) und `pqpamctl ci check-workflows`
  (nur GitHub-gehostete Runner, SHA-Pins, `permissions` je Job).
- `vuln-watch` (`cmd/vuln-watch`, `pkg/vulnwatch`): CycloneDX-SBOM lesen, OSV `querybatch` mit Paginierung,
  Bericht im Format von `status.schema.json`; keine Befunde in Logs.
- `release-watcher`: neue Upstream-Versionen von guacamole-server, nginx, OpenSSL und openbao-plugins (Bericht).
- CI (`ci.yml`): L0 (Schema, BOM-Check, Negativtest, Workflow-Regeln, actionlint, gofmt/vet/staticcheck, yamllint,
  `docker compose config` aller 63 Profilkombinationen, `helm lint`/`helm template`, Renovate-Extraktion),
  L1 (Go-Tests inkl. OSV-Integrationstest), SBOM für `images/base`, `status.json` (Artefakt `pqpam-status` auf `main`).
- Workflows `vuln-watch` (täglich 14:00 UTC, ohne Veröffentlichung von Befunden), `release-watcher`, `bom-regen`
  (generierte Dateien auf Renovate-Branches), `release` (status.json als Release-Asset).
- Platzhalter-Image `images/base` (Debian 13) mit SBOM (CycloneDX, Trivy).
- Mermaid-Diagramme (`docs/concept/diagramme.md`), Lizenzübersicht (`docs/site/reference/licenses.md`).

### Changed

- `versions.yaml`: Keycloak 26.8.2 per Digest gepinnt (quay.io), `digestPending` entfällt.
- `versions.yaml`: Digests, SHA-256-Prüfsummen, openbao-plugins-Releases, Go 1.27.5, voll qualifizierte
  Image-Namen; neue Abschnitte `canary` und `tools` (Belege in `docs/specs/M0.md`).
- `renovate.json5`: Regex mit `currentDigest`, `versioningTemplate: docker`, `gitIgnoredAuthors`.
