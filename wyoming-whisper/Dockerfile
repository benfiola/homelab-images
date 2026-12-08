ARG WYOMING_WHISPER_VERSION=3.10.1@sha256:58aa3cd23339e8afec8c5b0107c0a1b540ed7497b4c86e64a694d1482ec02074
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
