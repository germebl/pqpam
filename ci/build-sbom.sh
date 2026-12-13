#!/usr/bin/env bash
# Baut images/<name> auf dem Debian-Image aus versions.yaml und erzeugt eine CycloneDX-SBOM.
# trivy image --format cyclonedx: https://trivy.dev/docs/latest/supply-chain/sbom/
# (Quelltext der Doku: https://github.com/aquasecurity/trivy/blob/main/docs/docs/supply-chain/sbom.md)
# Aufruf: ci/build-sbom.sh <image-verzeichnis> <ausgabeverzeichnis>
set -euo pipefail
name="$1"
out="$2"
mkdir -p "$out"
tag="pqpam/${name}:sbom"
docker build --pull --build-arg BASE_IMAGE="$(pqpamctl bom image debian 2>/dev/null)" -t "$tag" "images/${name}"
# --skip-version-check/--disable-telemetry laut `trivy image --help` (v0.77.0): keine Verbindungen außer zur Image-Quelle.
trivy image --quiet --skip-version-check --disable-telemetry --format cyclonedx --output "$out/${name}.cdx.json" "$tag"
# Plausibilitätsprüfung: gültige CycloneDX-SBOM mit Debian-Paketen.
jq -e '.bomFormat == "CycloneDX" and ([.components[]? | select(.purl // "" | startswith("pkg:deb/debian/"))] | length > 0)' \
  "$out/${name}.cdx.json" > /dev/null
echo "SBOM geschrieben: $out/${name}.cdx.json"
