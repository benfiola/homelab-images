FROM docker:29.10.2-cli AS docker

FROM node:24-trixie@sha256:49393d610466875753327931c2ec7828aafb81a6c4b143b92a0c3cda929ea0be

RUN <<EOT
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git sudo xz-utils
rm -rf /var/lib/apt/lists/*
EOT

COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins/docker-buildx /usr/local/libexec/docker/cli-plugins/docker-buildx
