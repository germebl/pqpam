# Mitwirken

1. Jede Änderung beginnt mit einem Issue oder einer Spezifikation in `docs/specs/`.
2. Branch-Namen: `<typ>/<thema>`, z. B. `feat/m1-pqtls`, `fix/guacamole-adapter`. Claude Code nutzt `claude/<meilenstein>-<thema>`.
3. Pull Requests brauchen grüne Pipeline (Stufen laut Konzept) und ein Review durch eine/n Maintainer/in. Minor-Updates von Fremdkomponenten: eine Freigabe; Major-Updates: zwei Freigaben und ein ADR.
4. Konfiguration von Fremdkomponenten nur mit Quellenlink auf die offizielle Doku der gepinnten Version (Regel 1 in `CLAUDE.md`).
5. Versionen nur in `versions.yaml` ändern, generierte Dateien nie von Hand.
6. Commit-Nachrichten im Format [Conventional Commits](https://www.conventionalcommits.org/de/v1.0.0/).
7. Keine Geheimnisse in Commits, Tests oder Fixtures.
