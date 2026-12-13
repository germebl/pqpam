# pqpam (Arbeitstitel)

PQC-fähige Privileged-Access-Plattform: Zugriff auf Linux, Windows, Datenbanken und Kubernetes über kurzlebige Client-Zertifikate, mit Session Recording, Access Requests mit Genehmigung, Live-Überwachung, Credential-Rotation und Anbindung an bestehendes LDAP/AD, Keycloak und PKI („bring your own“).

> **Status:** Konzeptphase / Meilenstein M0. Noch nicht für den Produktiveinsatz.

## Bausteine

| Bereich | Komponente |
| --- | --- |
| PKI, SSH-CA, Secrets, Rotation | OpenBao |
| Browser-RDP/-SSH, Aufzeichnung | Apache Guacamole |
| Identität | Keycloak (optional gebündelt) oder eigener OIDC-Anbieter, LDAP/AD |
| Edge | nginx mit OpenSSL 3.5 (hybrides ML-KEM) |
| Datenbank | PostgreSQL |
| Eigene Dienste | Go (core, gateway, sshrelay, recorder, agent, kube-agent, pqpamctl, vuln-watch, release-watcher), UI in React/TypeScript |

Genaue Versionen: [`versions.yaml`](versions.yaml).

## Dokumentation

- [Produktkonzept](docs/concept/produktkonzept.md)
- [Recherche-Grundlagen mit Quellen](docs/concept/recherche-grundlagen.md)
- [Meilenstein-Spezifikationen](docs/specs/)
- [Architekturentscheidungen](docs/adr/)
- [Diagramme](docs/concept/diagramme.md)
- [Versionen (generiert)](docs/site/reference/versions.md)
- [Sicherheitsrichtlinie](SECURITY.md)

## Entwickeln

```bash
go run ./cmd/pqpamctl bom          # generierte Dateien aus versions.yaml erzeugen
go run ./cmd/pqpamctl bom --check  # prüfen (läuft in CI, L0)
go test ./...                      # L1
```

Pipeline und Teststufen: [`.github/workflows/ci.yml`](.github/workflows/ci.yml), Skripte unter [`ci/`](ci/).

## Mitwirken

Siehe [CONTRIBUTING.md](CONTRIBUTING.md).
