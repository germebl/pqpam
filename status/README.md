# Statusdaten

`schema/status.schema.json` ist der Vertrag zwischen diesem Repository und der privaten Entwicklungszentrale.

- Jeder CI-Lauf auf `main` lädt ein Artefakt `pqpam-status` mit `status.json` hoch.
- Jedes Release hängt `status.json` als Release-Asset an.
- Das Feld `vulnerabilities.findings` bleibt in diesem öffentlichen Repository leer, solange ein Fund nicht behoben und veröffentlicht ist (siehe `SECURITY.md`).
- Schemaänderungen nur abwärtskompatibel; sonst neue `schemaVersion` und ADR.
