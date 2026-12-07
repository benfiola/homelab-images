ARG WYOMING_WHISPER_VERSION=3.10.0@sha256:d767988552784f59bbd612fbfe493919f04c1d4a5b4c1e1e768a6f86f8daaf9c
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
