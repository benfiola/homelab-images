FROM docker:29.10.2-cli AS docker

FROM node:26-trixie@sha256:92161bd46fb90ae229ff170d73c37f231bb152f52d2264b72b8ac5d00c760f21

RUN <<EOT
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git sudo xz-utils
rm -rf /var/lib/apt/lists/*
EOT

COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins/docker-buildx /usr/local/libexec/docker/cli-plugins/docker-buildx
