#!/usr/bin/env bash
# Installiert die Pipeline-Werkzeuge in der Version aus versions.yaml (tools) nach $TOOLS_BIN.
# Aufruf: ci/install-tools.sh <werkzeug>...   (benötigt pqpamctl im PATH)
#  - Go-Module: `go install <modul>@<version>` (https://go.dev/ref/mod#go-install)
#  - PyPI:      venv + pip install <paket>==<version>
#  - npm:       npm install --prefix <dir> <paket>@<version>
#  - Release:   Download + SHA-256-Prüfung gegen versions.yaml
set -euo pipefail
bin="${TOOLS_BIN:-$HOME/.local/pqpam-tools/bin}"
mkdir -p "$bin"
for tool in "$@"; do
  version="$(pqpamctl bom tool "$tool" version 2>/dev/null)"
  if module="$(pqpamctl bom tool "$tool" module 2>/dev/null)"; then
    # Mit der Toolchain des Repositorys (go.mod) bauen, damit die Werkzeuge die Go-Version des Codes verstehen.
    GOBIN="$bin" GOTOOLCHAIN="$(go env GOVERSION)" go install "${module}@${version}"
  elif pkg="$(pqpamctl bom tool "$tool" pypi 2>/dev/null)"; then
    python3 -m venv "$bin/../venv-$tool"
    "$bin/../venv-$tool/bin/pip" install --quiet "${pkg}==${version}"
    ln -sf "$bin/../venv-$tool/bin/$tool" "$bin/$tool"
  elif pkg="$(pqpamctl bom tool "$tool" npm 2>/dev/null)"; then
    npm install --silent --no-audit --no-fund --prefix "$bin/../npm-$tool" "${pkg}@${version}"
    ln -sf "$bin/../npm-$tool/node_modules/.bin/$tool" "$bin/$tool"
  elif url="$(pqpamctl bom tool "$tool" release 2>/dev/null)"; then
    sum="$(pqpamctl bom tool "$tool" sha256 2>/dev/null)"
    tmp="$(mktemp -d)"
    curl -fsSL -o "$tmp/archive.tar.gz" "$url"
    echo "${sum}  $tmp/archive.tar.gz" | sha256sum -c -
    tar -xzf "$tmp/archive.tar.gz" -C "$tmp" "$tool"
    install -m 0755 "$tmp/$tool" "$bin/$tool"
    rm -rf "$tmp"
  else
    echo "unbekannte Bezugsart für $tool" >&2
    exit 1
  fi
  echo "installiert: $tool $version"
done
