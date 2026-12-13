# Sicherheitsrichtlinie

## Schwachstellen melden

Bitte melde Schwachstellen **nicht** über öffentliche Issues, Pull Requests oder Diskussionen.

Nutze stattdessen die private Meldefunktion von GitHub: Reiter **Security** → **Report a vulnerability**. (Die Funktion muss in den Repository-Einstellungen unter *Code security* aktiviert sein.)

## Unterstützte Versionen

Unterstützt werden das aktuelle Release und die beiden vorherigen Minor-Releases. Die Regeln stehen in [`security-policy.yaml`](security-policy.yaml).

## Umgang mit Schwachstellen in enthaltenen Komponenten

- Täglich werden alle enthaltenen Komponenten jeder unterstützten Version gegen mehrere CVE-Quellen geprüft (siehe Konzept, Abschnitt „Schwachstellen-Management“).
- Solange kein Fix veröffentlicht ist, erscheinen **keine** Details zur Betroffenheit dieses Produkts in diesem öffentlichen Repository. Update-Pull-Requests tragen neutrale Titel.
- Nach dem Security-Release werden Advisory, VEX-Dokument und SBOM veröffentlicht.
