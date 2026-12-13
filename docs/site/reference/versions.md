<!-- GENERIERT von `pqpamctl bom` aus versions.yaml – nicht von Hand ändern. Vorlage: templates/versions.md.tmpl -->

# Versionen (BOM 2026.12.0)

Quelle: [`versions.yaml`](../../../versions.yaml). Belege für Image-Namen, Digests und Prüfsummen: [`docs/specs/M0.md`](../../specs/M0.md).

## Komponenten

| Komponente | Version | Image / Quelle | Digest bzw. SHA-256 | Zusätzlich getestet |
| --- | --- | --- | --- | --- |
| openbao | 2.7.3 | `ghcr.io/openbao/openbao` | `sha256:ba4b133eb9586630024e71a617e66f37f29cc3534cdd46a6233e098ceded8dc9` | – |
| guacamole | 1.6.0 | `https://downloads.apache.org/guacamole/1.6.0/source/guacamole-server-1.6.0.tar.gz` | `8bc45675da96d7b6f39728160181e3d4ff3c08f460f6d26de5805b642bf13f2b` | – |
| guacamole-webapp | 1.6.0 | `docker.io/guacamole/guacamole` | `sha256:f344085e618bb05e22b964b0208dbd06d3468275bac70206f93805245e067b40` | – |
| keycloak | 26.8.2 | `quay.io/keycloak/keycloak` | `sha256:b12c63c23040beff917078db3d32acfefae21383dc96362cd4b47dd7a9e3ec43` | – |
| postgresql | 18.7 | `docker.io/library/postgres` | `sha256:64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328` | 19.0 |
| nginx | 1.30.9 | `nginx` | – | – |
| openssl | 3.5.8 | – | – | – |
| go | 1.27.5 | – | – | – |
| k3s | v1.36.7+k3s1 | – | – | v1.35.11+k3s1, v1.37.3+k3s1 |
| flux | 2.10.0 | – | – | – |
| debian | 13 | `docker.io/library/debian` | `sha256:3cda3ca472ce45507a5109c6a3907093e24d9ae67d55954c9a07a45665dafba2` | – |
| openbao-plugin-secrets-ldap | 0.1.1 | Release `secrets-ldap-v0.1.1` | `d8f5cdf5dd3b5ed72c342473335717dc705fa1c9801b9dcfe4e2cdeece7121f0` | – |
| openbao-plugin-auth-ldap | 0.2.0 | Release `auth-ldap-v0.2.0` | `def2ca548b4a09f0df753ecd19dc8e670a4be4044d57a7c0208528fc340786d8` | – |

## Test-Abhängigkeiten (Canary)

| Name | Version | Image | Digest |
| --- | --- | --- | --- |
| renovate-canary | 3.24.3 | `docker.io/library/alpine` | `sha256:be2656061b536c1883c4034790e21d0a09c5aaaf51968b89368a3c0371ea2c9a` |

## Werkzeuge der Pipeline

| Werkzeug | Version | Bezug |
| --- | --- | --- |
| helm | v4.3.3 | Go-Modul `helm.sh/helm/v4/cmd/helm` |
| staticcheck | v0.8.2 | Go-Modul `honnef.co/go/tools/cmd/staticcheck` |
| actionlint | v1.7.12 | Go-Modul `github.com/rhysd/actionlint/cmd/actionlint` |
| yamllint | 1.38.0 | PyPI `yamllint` |
| renovate | 45.32.2 | npm `renovate` |
| trivy | 0.77.0 | `https://github.com/aquasecurity/trivy/releases/download/v0.77.0/trivy_0.77.0_Linux-64bit.tar.gz` |
