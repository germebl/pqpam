# Platzhalter-Basis-Image (M0) für alle eigenen Images: Debian 13 (OpenSSL 3.5).
# Das Basis-Image wird NICHT hier gepinnt, sondern aus versions.yaml übergeben:
#   docker build --build-arg BASE_IMAGE="$(pqpamctl bom image debian)" images/base
# ARG vor FROM: https://docs.docker.com/reference/dockerfile/#understand-how-arg-and-from-interact
ARG BASE_IMAGE
FROM ${BASE_IMAGE}

# Unprivilegierter Standardbenutzer (Härtung laut Konzept: nicht als root).
# useradd aus Debian-Paket passwd (im Basis-Image enthalten): https://manpages.debian.org/trixie/passwd/useradd.8.en.html
RUN useradd --system --uid 10001 --user-group --no-create-home --shell /usr/sbin/nologin pqpam
USER 10001:10001

LABEL org.opencontainers.image.title="pqpam-base" \
      org.opencontainers.image.source="https://github.com/germebl/pqpam"
