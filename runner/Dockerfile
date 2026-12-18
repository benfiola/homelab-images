FROM docker:29.10.2-cli AS docker

FROM node:26-trixie@sha256:f7efbd697621b9f37c18767f5e02f116b2301818fb967b56ee7c049fa5d64be4

RUN <<EOT
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git sudo xz-utils
rm -rf /var/lib/apt/lists/*
EOT

COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins/docker-buildx /usr/local/libexec/docker/cli-plugins/docker-buildx
