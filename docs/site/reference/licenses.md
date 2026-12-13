# Lizenzen der gebündelten Komponenten

Geprüft am 13.12.2026 in den Lizenzdateien der offiziellen Quell-Repositories bzw. des Quellpakets (ADR-0002).
Die Produktlizenz selbst ist noch offen (ADR-0002, Vorschlag Apache-2.0).

| Komponente | Lizenz | Beleg |
| --- | --- | --- |
| OpenBao | MPL-2.0 | [`LICENSE`](https://github.com/openbao/openbao/blob/main/LICENSE) („Mozilla Public License, version 2.0“) |
| openbao-plugins (LDAP-Secrets, LDAP-Auth) | MPL-2.0 | [`LICENSE`](https://github.com/openbao/openbao-plugins/blob/main/LICENSE); zusätzlich im Release-Archiv enthalten |
| Apache Guacamole (guacamole-server, Webapp) | Apache-2.0 | `LICENSE` im Quellpaket `guacamole-server-1.6.0.tar.gz` (SHA-256 in `versions.yaml`) |
| Keycloak | Apache-2.0 | [`LICENSE.txt`](https://github.com/keycloak/keycloak/blob/main/LICENSE.txt) |
| PostgreSQL | PostgreSQL License | [`COPYRIGHT`](https://github.com/postgres/postgres/blob/master/COPYRIGHT) |
| nginx | BSD-2-Clause | [`LICENSE`](https://github.com/nginx/nginx/blob/master/LICENSE) (zwei Klauseln) |

Nicht geprüft (nicht verifiziert – vor dem ersten Release prüfen): Lizenzen der Debian-Pakete in den eigenen Images
(werden über die SBOM je Image erfasst), FreeRDP, OpenSSL (Apache-2.0 laut Projekt, hier nicht gegen die Quelle geprüft).
