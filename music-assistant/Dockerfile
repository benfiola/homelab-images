ARG MUSIC_ASSISTANT_VERSION=2.11.0@sha256:2cb55dec1724650df3c265bae5a5d9af259a32122b749ec39adbd2a6fb2d43fb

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
