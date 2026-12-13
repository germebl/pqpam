#!/usr/bin/env bash
# L0: Renovate selbst (lokale Plattform, dryRun=extract) muss jeden Eintrag mit Image aus
# versions.yaml erkennen – mit dem Regex aus renovate.json5.
# Belege: https://docs.renovatebot.com/modules/platform/local/  (--platform=local, --dry-run=extract)
#         https://docs.renovatebot.com/self-hosted-configuration/#reporttype  (--report-type=file, --report-path)
# Erwartet: renovate im PATH (Version aus versions.yaml, tools.renovate), Node laut engines von renovate.
set -euo pipefail
pqpamctl="${PQPAMCTL:-pqpamctl}"
report="$(mktemp)"
RENOVATE_ENABLED_MANAGERS='["custom.regex"]' renovate --platform=local --dry-run=extract \
  --report-type=file --report-path="$report" > /dev/null
found="$(jq -r '[.repositories[].packageFiles[]?[]? | .deps[] | .depName] | sort | .[]' "$report")"
want="$("$pqpamctl" bom image-names 2>/dev/null | sort)"
if [[ "$found" != "$want" ]]; then
  echo "FEHLER: Renovate erkennt nicht alle Image-Einträge aus versions.yaml" >&2
  diff <(echo "$want") <(echo "$found") >&2 || true
  exit 1
fi
digests="$(jq -r '[.repositories[].packageFiles[]?[]? | .deps[] | select(.currentDigest) ] | length' "$report")"
echo "Renovate erkennt alle $(echo "$want" | wc -l) Image-Einträge (davon ${digests} mit Digest)"
