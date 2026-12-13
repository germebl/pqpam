# ADR-0003: Review-Gate, Projekt-Skills, Pflicht-Plugins und Doku auf GitHub Pages

- Status: angenommen (Review-Gate, Skills, Plugins); vorgeschlagen (Doku-Generator)
- Datum: 2026-12-13

## Kontext

Entwickelt wird in Claude-Code-Cloud-Sitzungen. Pull Requests sollen nicht mehr von Hand freigegeben werden, sondern
von einem eigenen Review-Agenten der privaten Entwicklungszentrale. Wiederkehrende Abläufe, etwa das Nachziehen der
Doku nach einer Änderung, sollen als Skills im Repository liegen. Die Benutzerdoku soll öffentlich als GitHub Pages
erscheinen.

## Entscheidung

1. **Review-Gate:** Jeder PR auf `main` braucht grüne CI **und** den Commit-Status `central/review = success` auf
   genau dem Head-Commit. Den Status setzt der Review-Agent der Zentrale (Claude Code, Opus, Effort `high`). Er
   behebt nötige Änderungen selbst, prüft danach in einer neuen Sitzung erneut und merged per Squash. Automatisch
   bearbeitet werden nur PRs von Branches `claude/*` dieses Repositories. PRs aus Forks und von anderen Autoren
   prüft weiterhin ein Mensch. Änderungen an `.github/workflows/`, `CLAUDE.md`, `.claude/`, `SECURITY.md`,
   `security-policy.yaml`, `docs/adr/` und Lizenzdateien merged der Agent nie selbst.
   Review-Kommentare hier sind neutral; Details zu ungefixten Schwachstellen bleiben privat (siehe `SECURITY.md`).
   Der Maintainer richtet auf `main` einen Branch-Schutz mit den CI-Checks und `central/review` als Pflicht ein.
2. **Projekt-Skills** liegen unter `.claude/skills/<name>/SKILL.md` und werden wie Code reviewt. `allowed-tools`
   bleibt minimal. Erste Skills: `doku-sync`, `pr-abschluss`, `quellenbeleg`, `bom-update`.
   Doku: https://code.claude.com/docs/en/skills
3. **Pflicht-Plugins** in allen Entwicklungs- und Review-Sitzungen: Superpowers, frontend-design, Humanizer,
   Security Guidance. In Cloud-Sitzungen kommen sie aus dem claude.ai-Konto des Maintainers
   (https://code.claude.com/docs/en/discover-plugins, Reiter „Cloud session“). Jede Sitzung vermerkt im PR unter
   „Plugins“, welche geladen waren. Fehlt der Vermerk, gibt der Review-Agent nicht frei.
4. **Doku auf GitHub Pages:** `docs/site/` wird per Workflow mit `actions/upload-pages-artifact` und
   `actions/deploy-pages` (SHA-gepinnt, minimale `permissions`: `pages: write`, `id-token: write`) veröffentlicht.
   CI baut die Seiten auf jedem PR. Generierte Seiten (z. B. `reference/versions.md`) bleiben generiert.
   **Offen:** Generator (Vorschlag MkDocs, weil die Seiten schon Markdown sind) und Gliederung. Beides wird vor dem
   ersten Pages-Workflow entschieden und hier nachgetragen.

## Konsequenzen

- `CLAUDE.md` (Abschnitt „Arbeitsweise“) verweist auf dieses ADR. Sitzungen nutzen `doku-sync` und `pr-abschluss`
  vor jedem PR.
- Ohne Branch-Schutz ist das Gate nur durch die Zentrale durchgesetzt. Bis der Schutz eingerichtet ist, merged
  niemand außer der Zentrale auf `main`.
- Umsetzung des Agenten: Meilensteine C5 und C6 in `pqpam-central` (privat).
