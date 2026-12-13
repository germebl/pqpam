#!/usr/bin/env bash
# L0: `docker compose config` für jede nicht leere Kombination der Rollen-Profile.
# --profile: https://github.com/docker/compose/blob/main/docs/reference/compose.md
# config -q: https://github.com/docker/compose/blob/main/docs/reference/compose_config.md
set -euo pipefail
file="${1:-deploy/compose/compose.yaml}"
profiles=(edge core vault access data idp)
n=${#profiles[@]}
count=0
for ((mask = 1; mask < (1 << n); mask++)); do
  args=()
  names=()
  for ((i = 0; i < n; i++)); do
    if (( mask & (1 << i) )); then
      args+=(--profile "${profiles[i]}")
      names+=("${profiles[i]}")
    fi
  done
  if ! docker compose -f "$file" "${args[@]}" config -q; then
    echo "FEHLER: docker compose config für Profile ${names[*]}" >&2
    exit 1
  fi
  count=$((count + 1))
done
echo "docker compose config gültig für ${count} Profilkombinationen"
