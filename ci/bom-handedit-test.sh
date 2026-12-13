#!/usr/bin/env bash
# L0-Negativtest: Eine absichtliche Handänderung an einer generierten Datei muss
# `pqpamctl bom --check` fehlschlagen lassen (Abnahmekriterium M0).
set -euo pipefail
pqpamctl="${PQPAMCTL:-pqpamctl}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
git ls-files -z | xargs -0 -I{} cp --parents {} "$work"
for f in deploy/compose/compose.yaml deploy/helm/pqpam/values.versions.yaml docs/site/reference/versions.md; do
  cp -r "$work" "$work.case"
  echo "# Handänderung" >> "$work.case/$f"
  if (cd "$work.case" && "$pqpamctl" bom --check > /dev/null 2>&1); then
    echo "FEHLER: Handänderung an $f wurde nicht erkannt" >&2
    exit 1
  fi
  rm -rf "$work.case"
  echo "erkannt: Handänderung an $f"
done
(cd "$work" && "$pqpamctl" bom --check > /dev/null)
echo "unveränderte Kopie besteht die Prüfung"
