#!/bin/bash
# Setup-Skript für die Claude-Code-Cloud-Umgebung von pqpam.
# In die Umgebungseinstellung "Setup script" kopieren. Muss in < ~5 Minuten fertig sein.
set -euo pipefail

# Go: Die vorinstallierte Go-Version lädt die in go.mod (toolchain-Direktive) verlangte
# Version automatisch über proxy.golang.org (GOTOOLCHAIN=auto, Go-Standardverhalten).
go version || true
docker --version || true
docker compose version || true

# Pipeline-Werkzeuge (Versionen aus versions.yaml, Trivy mit SHA-256-Prüfung) – optional,
# dauert wegen `go install helm` ca. 2 Minuten. Aus dem Repository-Verzeichnis:
#   go build -o "$HOME/.local/pqpam-tools/bin/pqpamctl" ./cmd/pqpamctl
#   PATH="$HOME/.local/pqpam-tools/bin:$PATH" ci/install-tools.sh helm staticcheck actionlint yamllint trivy
# Renovate braucht Node 24 (/opt/node24/bin in der Cloud-Umgebung).
