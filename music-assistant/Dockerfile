ARG MUSIC_ASSISTANT_VERSION=2.10.15@sha256:cb79972cb4b0ee5bc34430fdfc068d0b28cf839922a5999cb8e22166c9a56cb8

FROM ghcr.io/music-assistant/server:${MUSIC_ASSISTANT_VERSION}

COPY patches/ /tmp/patches/

RUN <<'EOF'
set -e
apt-get update
apt-get install -y --no-install-recommends patch
PATCH_DIR=$(python3 -c "import music_assistant, os; print(os.path.dirname(os.path.dirname(music_assistant.__file__)))")
for p in /tmp/patches/*.patch; do patch -p1 -d "${PATCH_DIR}" < "$p"; done
apt-get purge -y patch
rm -rf /var/lib/apt/lists/* /tmp/patches
EOF
