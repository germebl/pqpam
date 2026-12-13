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
- [Sicherheitsrichtlinie](SECURITY.md)

## Mitwirken

Siehe [CONTRIBUTING.md](CONTRIBUTING.md).
