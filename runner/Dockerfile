FROM docker:29.10.2-cli AS docker

FROM node:24-trixie@sha256:a9ccfa0a937cdfbe4d6ffe4ed62802b88bdb2fcaf3d4ab7ac300e6d3f006c70d

RUN <<EOT
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git sudo xz-utils
rm -rf /var/lib/apt/lists/*
EOT

COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins/docker-buildx /usr/local/libexec/docker/cli-plugins/docker-buildx
