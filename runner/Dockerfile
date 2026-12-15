FROM node:26-trixie@sha256:dbb2466ce9312874d6fb2e7424c0b85a11ba3da17d1c322d0760c78c47d031ff

RUN <<EOT
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git sudo xz-utils
rm -rf /var/lib/apt/lists/*
EOT
