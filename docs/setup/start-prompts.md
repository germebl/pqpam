# Start-Prompts für Claude Code

## Erste Sitzung (M0)

```text
Lies CLAUDE.md, docs/concept/produktkonzept.md und docs/specs/M0.md vollständig.
Kläre zuerst die offenen Fakten aus M0.md und trage die Ergebnisse mit Quellen unter "Ergebnisse" ein.
Setze danach M0 vollständig um, bis alle Abnahmekriterien automatisiert grün sind.
Arbeite auf dem Branch claude/m0-fundament und öffne einen Pull Request nach der Vorlage.
Erfinde keine Konfigurationsoptionen; was du nicht belegen kannst, markierst du als "nicht verifiziert – im Pilot testen".
```

## Jede weitere Sitzung (Mx)

```text
Lies CLAUDE.md und docs/concept/produktkonzept.md. Erstelle docs/specs/Mx.md aus dem Abschnitt "Meilensteine"
und den offenen Fakten für Mx und öffne dafür zuerst einen PR (nur Spezifikation).
```

Nach dem Merge der Spezifikation:

```text
Setze docs/specs/Mx.md um. Branch claude/mx-<thema>. Erst Vertragstests gegen die echten Container, dann Implementierung.
```

## Review-Sitzung nach jedem Meilenstein

```text
Prüfe als unabhängiger Reviewer den Stand von main gegen docs/specs/Mx.md und docs/concept/produktkonzept.md:
Sicherheit (Geheimnisse, PQC-Pfade, Rechte), unbelegte Fremdkonfiguration, fehlende Tests.
Schreibe das Ergebnis als Issue mit Checkliste; ändere keinen Code.
```
