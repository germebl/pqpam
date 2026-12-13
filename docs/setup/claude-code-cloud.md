# Claude Code in der Cloud – Umgebung für `pqpam`

Quelle für alle Angaben: https://code.claude.com/docs/en/cloud-environments.md (Stand 13.12.2026).

## Netzwerkzugriff

Empfohlen: **Limited** mit angehaktem **Allow package managers** (Standard-Allowlist: u. a. GitHub, ghcr.io, Docker Hub, proxy.golang.org, npm, downloads.apache.org) und zusätzlich diese Domains im Feld **Allowed domains**:

```text
quay.io
*.quay.io
deb.debian.org
security.debian.org
guacamole.apache.org
openbao.org
www.keycloak.org
nginx.org
www.openssl-library.org
www.postgresql.org
docs.renovatebot.com
fluxcd.io
get.helm.sh
get.k3s.io
api.osv.dev
services.nvd.nist.gov
www.cisa.gov
api.first.org
trivy.dev
```

- `quay.io`: Keycloak-Image. `deb.debian.org`/`security.debian.org`: `apt` in Debian-13-Images.
- Dokumentationsseiten: damit Claude Konfiguration gegen die offizielle Doku belegen kann (Regel 1).
- CVE-Quellen: OSV, NVD, CISA KEV, FIRST EPSS.
- Ergebnis M0 (13.12.2026): blockiert waren `quay.io`, `openbao.org`, `www.keycloak.org`, `docs.renovatebot.com`, `go.dev`, `api.osv.dev`, `get.helm.sh` (alle oben enthalten, aber in der Sitzung nicht freigegeben). Erreichbar waren u. a. `ghcr.io`, Docker Hub (mit Rate-Limit 429), `downloads.apache.org`, `proxy.golang.org`, `registry.npmjs.org`, `pypi.org` und GitHub-Release-Downloads.
- Nachtrag 13.12.2026: Persönliche Umgebung „pqpam“ (für `pqpam` und `pqpam-central`) mit `quay.io` angelegt; damit wurde der Keycloak-Digest ermittelt. Die übrigen Domains oben sind dort noch nicht eingetragen.
- Die Liste ist ein Startpunkt (nicht vollständig verifiziert). Blockierte Domains meldet Claude im PR unter „Benötigte Domains“; dann hier und in der Umgebung ergänzen.
- Alternative: **Full** (jede Domain). Einfacher, aber weniger kontrolliert.

## Setup-Skript

Das Skript läuft vor dem Start jeder neuen Sitzung, das Ergebnis wird zwischengespeichert, wenn es in ca. fünf Minuten fertig ist. Inhalt von `docs/setup/cloud-setup.sh` in das Feld **Setup script** der Umgebung kopieren.

## Vorinstalliert (laut Doku)

Go, Node.js 22/24, Docker inkl. `docker compose`, PostgreSQL 16, Redis, `gh`, `jq`, `yq`, Chrome for Testing. Ressourcen ca. 4 vCPU, 16 GB RAM, 30 GB Disk – reicht für L0–L4, nicht für L5 (3 Knoten + K3s-Matrix) und nicht für L8 (Windows-VM).

## Grenzen

- GitHub-API nur über REST (`gh api ...`); GraphQL (u. a. `gh pr`, `gh issue`) ist gesperrt.
- Pushen von Tags ist über den GitHub-Proxy nicht möglich – Releases/Tags erzeugt die CI.
- Teststufen L5, L8, L9 laufen nicht in Claude-Sitzungen, sondern in GitHub Actions bzw. auf eigener Infrastruktur (nicht als selbst gehosteter Runner dieses öffentlichen Repos).
