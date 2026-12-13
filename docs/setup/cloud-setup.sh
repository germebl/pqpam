#!/bin/bash
# Setup-Skript für die Claude-Code-Cloud-Umgebung von pqpam.
# In die Umgebungseinstellung "Setup script" kopieren. Muss in < ~5 Minuten fertig sein.
set -euo pipefail

# Go: Die vorinstallierte Go-Version lädt die in go.mod (toolchain-Direktive) verlangte
# Version automatisch über proxy.golang.org (GOTOOLCHAIN=auto, Go-Standardverhalten).
go version || true
docker --version || true
docker compose version || true

# Weitere Werkzeuge (helm, trivy, kind/k3d, govulncheck) ergänzt Claude Code in M0
# hier, sobald die Download-Quellen und Prüfsummen belegt sind.
