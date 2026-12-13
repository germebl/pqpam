# ADR-0002: Lizenz und Produktname

- Status: vorgeschlagen (Entscheidung durch den Produktverantwortlichen offen)
- Datum: 2026-12-13

## Kontext

Das Repository ist öffentlich. Die gebündelten Komponenten stehen unter verschiedenen Lizenzen (u. a. OpenBao: MPL-2.0, Apache Guacamole und Keycloak: Apache-2.0, PostgreSQL: PostgreSQL License, nginx: BSD-2-Clause). Die Lizenzen sind in M0 je Komponente aus der Quelle zu bestätigen und in `docs/site/reference/licenses.md` aufzulisten.

## Vorschlag

- Lizenz des eigenen Codes: **Apache-2.0** (permissiv, Patentklausel, kompatibel mit den Komponenten oben).
- Produktname: offen; bis zur Entscheidung Arbeitstitel `pqpam`. Vor einem öffentlichen Release Namens- und Markenprüfung.

## Konsequenzen

Wird beim Anlegen des Repositories Apache-2.0 gewählt, liegt die Datei `LICENSE` bereits vor. Andernfalls ist dieses ADR anzupassen, bevor Code veröffentlicht wird.
