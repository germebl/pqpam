# CLAUDE.md – Arbeitsregeln für Claude Code im Repository `pqpam`

`pqpam` (Arbeitstitel) ist eine PQC-fähige Privileged-Access-Plattform auf Basis von OpenBao, Apache Guacamole, Keycloak, nginx und PostgreSQL mit eigenen Go-Diensten und einer React-UI. Ziel: ein Produkt in der Art von Teleport/CyberArk, das als Docker-Compose-Stack (ein oder mehrere Knoten), auf Kubernetes/K3s per Helm und optional per Flux betrieben wird.

## Pflichtlektüre zu Beginn jeder Sitzung

1. `docs/concept/produktkonzept.md` – das verbindliche Produktkonzept (Architektur, Komponenten, Meilensteine, offene Fakten).
2. `docs/specs/` – die Spezifikation des aktuellen Meilensteins (`Mx.md`). Arbeite nur am Meilenstein, den die Aufgabe nennt.
3. `docs/adr/` – getroffene Architekturentscheidungen.
4. `versions.yaml` und `security-policy.yaml`.

`docs/concept/recherche-grundlagen.md` enthält die zugrunde liegende Recherche mit Quellen (Konfigurationsbeispiele für OpenBao, Guacamole, nginx, Windows/Schannel, sshd).

## Verbindliche Regeln

1. **Keine unbelegte Fremdkonfiguration.** Jeder Parameter, Pfad, API-Aufruf oder Befehl einer Fremdkomponente braucht im Code-Kommentar oder in der README des Adapters einen Link auf die offizielle Doku der in `versions.yaml` gepinnten Version. Findest du keine Quelle, schreibst du einen Vertragstest gegen die echte Komponente im Container, der das Verhalten nachweist, und vermerkst das Ergebnis in der Spezifikation. Erfinde niemals Optionsnamen. Unbelegtes wird als `nicht verifiziert – im Pilot testen` markiert.
2. **Spezifikation zuerst.** Vor Code für einen Meilenstein existiert `docs/specs/Mx.md` mit Abnahmekriterien als prüfbaren Aussagen. Tests entstehen vor oder mit dem Code.
3. **PQC ist nicht verhandelbar.** TLS und SSH nur über `internal/pqtls` bzw. `internal/pqssh`. Jeder neue Endpunkt wird automatisch in den PQC-Konformitätstest (L3) aufgenommen.
4. **Keine Geheimnisse** in Code, Logs, Fehlermeldungen, Tests, Fixtures, Aufnahmen oder Commits. Keine Passwörter per Hand: Geheimnisse erzeugt und verwaltet OpenBao. Der Log-Scan-Test bleibt aktiv.
5. **Versionen nur in `versions.yaml`.** Generierte Dateien (Compose, Helm-Values, Flux-Vorlagen, Versionstabellen der Doku) werden nie von Hand geändert, sondern neu generiert. Ein CI-Check erzwingt das.
6. **Breaking Changes** an REST/gRPC/Konfigurationsschema nur mit ADR und Migrationspfad.
7. **Jede Aufgabe endet mit:** Tests grün, Doku-Referenz aktualisiert, Eintrag in `CHANGELOG.md`, Statusdaten gemäß `status/schema/status.schema.json` unverändert gültig.

## Öffentliches Repository – zusätzliche Regeln

- Dieses Repository ist öffentlich. Schreibe keine Details zu **noch nicht behobenen** Schwachstellen in Issues, PRs, Commits oder Workflow-Ausgaben. Security-PRs heißen neutral (z. B. „Update openbao 2.7.3 → 2.7.4“); Details folgen im Advisory nach dem Release. Siehe `SECURITY.md`.
- Keine selbst gehosteten Runner in Workflows (`runs-on` nur GitHub-gehostete Labels wie `ubuntu-latest`). Workflows, die Secrets nutzen, laufen nicht auf `pull_request` aus Forks.
- Workflows bekommen minimale `permissions:` pro Job; Actions werden per Commit-SHA gepinnt.

## Technik

- Go (Version laut `versions.yaml`, in `go.mod` per `toolchain`-Direktive), Module unter `cmd/`, `internal/`, `pkg/`.
  `pkg/` enthält nur, was bewusst von außen importierbar sein soll (z. B. `pkg/vulnwatch`, `pkg/status`), weil die private Entwicklungszentrale diese Pakete nutzt.
- UI: TypeScript + React unter `ui/`.
- Container-Images: Debian 13 als Basis (OpenSSL 3.5), Dockerfiles unter `images/`.
- Tests: `test/contract`, `test/e2e`, `test/pqc`, `test/upgrade`, `test/soak`; Teststufen L0–L9 laut Konzept.
- Docker und Docker Compose sind in der Cloud-Sitzung verfügbar; Vertragstests laufen gegen echte Container.

## Arbeitsweise

- Eine Sitzung = ein Meilenstein oder eine klar abgegrenzte Teilaufgabe (höchstens ein Paket bzw. ein Ablauf).
- Arbeite auf einem Branch `claude/<meilenstein>-<thema>` und öffne einen Pull Request mit: Zusammenfassung, erfüllte Abnahmekriterien (Checkliste), offene Fakten, Quellenliste.
- Offene Fakten aus `docs/concept/produktkonzept.md` („Offene Fakten“) klärst du als erste Aufgabe des jeweiligen Meilensteins und dokumentierst Ergebnis + Quelle in der Spezifikation.
- **Review und Merge** übernimmt der Review-Agent der Entwicklungszentrale (ADR-0003): Ein PR wird erst mit grüner CI und Status `central/review` auf dem Head-Commit gemergt. Merge nie selbst.
- **Vor jedem PR** die Projekt-Skills `doku-sync` und `pr-abschluss` anwenden (unter `.claude/skills/`, sobald vorhanden). Jede Doku-Änderung, die eine Code-Änderung nach sich zieht, gehört in denselben PR; die Benutzerdoku unter `docs/site/` erscheint auf GitHub Pages.
- **Pflicht-Plugins:** Superpowers, frontend-design, Humanizer, Security Guidance. Prüfe zu Beginn der Sitzung, ob sie geladen sind, und vermerke das im PR unter „Plugins“. Fehlt eines, sag es dem Maintainer, bevor du weiterarbeitest.
- Wenn eine Netzwerkanfrage an eine nötige Domain blockiert wird, brich nicht ab: dokumentiere die Domain im PR unter „Benötigte Domains“, damit sie in der Cloud-Umgebung freigegeben wird.
- GitHub-Zugriffe in der Cloud-Sitzung: `gh api repos/{owner}/{repo}/...` (REST). GraphQL-basierte Befehle wie `gh pr`/`gh issue` sind dort gesperrt.
