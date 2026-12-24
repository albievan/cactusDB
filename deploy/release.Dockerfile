# cactusdb in a container, built straight from a GitHub release: no copy of
# the repository is needed. docs/CONTAINER.md has the steps for every system.
#
#   docker build --pull -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
#   docker build --pull -t cactusdb:1.62.58 --build-arg CACTUSDB_VERSION=1.62.58 https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
#
# CACTUSDB_VERSION is a version number, or latest (the default). The Linux
# program for the image's processor (amd64 or arm64) is downloaded from the
# release and checked against the release's SHA256SUMS before it goes in.
# The download runs on the building computer's own processor, so an image for
# another one (e.g. amd64 on an arm64 Mac: --platform linux/amd64) builds
# without emulation. Rebuilding with latest needs --no-cache, or Docker keeps
# the version it downloaded before.
FROM --platform=$BUILDPLATFORM alpine:3.20 AS fetch
ARG TARGETARCH
ARG CACTUSDB_VERSION=latest
RUN set -eu; \
    case "$TARGETARCH" in amd64|arm64) ;; *) echo "cactusdb is released for amd64 and arm64, not $TARGETARCH" >&2; exit 1 ;; esac; \
    base=https://github.com/albievan/cactusDB/releases; \
    v=${CACTUSDB_VERSION#v}; \
    if [ "$v" = latest ]; then url=$base/latest/download; else url=$base/download/v$v; fi; \
    file=cactusdb-linux-$TARGETARCH; \
    cd /tmp; \
    wget -q -O "$file" "$url/$file"; \
    wget -q -O SHA256SUMS "$url/SHA256SUMS"; \
    grep " $file\$" SHA256SUMS | sha256sum -c -; \
    mkdir -p /out/opt/cactusdb/conn /out/opt/cactusdb/export; \
    chmod 1777 /out/opt/cactusdb/conn /out/opt/cactusdb/export; \
    install -m 755 "$file" /out/opt/cactusdb/cactusdb

# The same image as deploy/Dockerfile (which deploy.sh builds from release/):
# alpine for the CA certificates (TLS database connections) and busybox wget
# (health check); time zones are compiled into cactusdb.
FROM alpine:3.20
COPY --from=fetch /out/ /

# /opt/cactusdb/conn:   cactus.conn.db (saved connections and settings) and
#                       cactus.key (the key that encrypts the credentials)
# /opt/cactusdb/export: exported files, one folder per connection
VOLUME ["/opt/cactusdb/conn", "/opt/cactusdb/export"]
WORKDIR /opt/cactusdb
# CACTUSDB_CONTAINER: cactusdb explains that "localhost" is the container
# itself, and points to docs/CONTAINER.md for updates (an update installed
# inside a container would be lost when it is re-created).
ENV CACTUSDB_PORT=8080 PATH=/opt/cactusdb:$PATH CACTUSDB_CONTAINER=1
EXPOSE 8080
USER 65532:65532

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s \
  CMD wget -q -O /dev/null "http://127.0.0.1:${CACTUSDB_PORT}/api/info" || exit 1

# Foreground: the action log goes to `docker logs`. Options after the image
# name in `docker run` are passed to cactusdb, e.g. --remotelogin.
ENTRYPOINT ["/bin/sh", "-c", "exec cactusdb --host 0.0.0.0 --port \"$CACTUSDB_PORT\" --conn-db /opt/cactusdb/conn/cactus.conn.db \"$@\"", "cactusdb"]
