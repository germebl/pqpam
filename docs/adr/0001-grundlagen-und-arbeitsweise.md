# ADR-0001: Grundlagen und Arbeitsweise

- Status: angenommen
- Datum: 2026-12-13

## Kontext

Das Produkt soll eine PQC-fähige Privileged-Access-Plattform werden (vergleichbar mit Teleport/CyberArk). Teleport Community Edition steht seit v16 unter einer kommerziellen Lizenz mit Nutzungsgrenzen und darf nicht eingebettet werden; deshalb wird eine eigene Plattform auf Basis offener Komponenten gebaut. Die Umsetzung erfolgt überwiegend durch Claude Code.

## Entscheidung

- Fremdkomponenten: OpenBao, Apache Guacamole, Keycloak (optional), nginx, PostgreSQL; Versionen ausschließlich in `versions.yaml`.
- Eigene Dienste in Go, UI in TypeScript/React.
- Betrieb: Docker Compose pro Knoten (Profile), Kubernetes/K3s per Helm, optional Flux.
- Umfang V1: SSH, RDP, Datenbanken, Kubernetes; Access Requests mit Genehmigung; Live-Überwachung und Session-Join; Credential-Rotation für Fremdsysteme.
- Entwicklung meilensteinweise (M0–M8) mit Spezifikation zuerst und automatisierten Abnahmekriterien.
- Öffentliches GitHub-Repository für das Produkt; private Entwicklungszentrale im separaten privaten GitHub-Repository `pqpam-central` (lokale Windows-App + privater täglicher CVE-Lauf in dessen GitHub Actions).

## Konsequenzen

Alle Details stehen in `docs/concept/produktkonzept.md`. Abweichungen davon brauchen ein neues ADR.
