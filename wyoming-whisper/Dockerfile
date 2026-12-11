ARG WYOMING_WHISPER_VERSION=3.11.1@sha256:c47201a3780a7561284006f2380340ece0f9386cfd88f6d758f2018ed24fdd6d
FROM docker.io/rhasspy/wyoming-whisper:${WYOMING_WHISPER_VERSION}

ARG TARGETARCH

COPY install-cuda.sh /install-cuda.sh
RUN <<EOF
set -e
/install-cuda.sh
rm -rf /install-cuda.sh
# ctranslate2 4.6.2 supports cuda 12.4
# renovate-pinned: depName=ctranslate2 reason=release that supports CUDA 12.4
.venv/bin/pip3 install --force-reinstall ctranslate2==4.6.2
EOF
