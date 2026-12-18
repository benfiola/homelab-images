ARG MUSIC_ASSISTANT_VERSION=2.11.1@sha256:bc5fc89e943cd4821ee8af1c810a426c95121d9021cc4d8c7fd1105463bf84cc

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
