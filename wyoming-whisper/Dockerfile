ARG WYOMING_WHISPER_VERSION=3.12.0@sha256:02221f39679d361139c410a092641e0eade7e1f8692925825ffda2053b5453f3
FROM docker.io/rhasspy/wyoming-whisper:${WYOMING_WHISPER_VERSION}

# ctranslate2 wheels are built against cuda 12 (libcublas.so.12) and no cuda 13 wheel is published.
# nvidia doesn't publish cuda 12 apt packages for debian 13, so cublas is installed from pypi into the venv instead.
# the host driver (cuda 13.0 runtime) runs cuda 12 userspace libraries.
# renovate: datasource=pypi depName=nvidia-cublas-cu12
ARG NVIDIA_CUBLAS_CU12_VERSION=12.9.3.13

ENV LD_LIBRARY_PATH=/usr/src/.venv/lib/python3.13/site-packages/nvidia/cublas/lib

RUN <<EOF
set -e
.venv/bin/pip3 install --no-cache-dir nvidia-cublas-cu12==${NVIDIA_CUBLAS_CU12_VERSION}
# fail the build if cublas can't be resolved (e.g. the python version in the venv path above changed)
.venv/bin/python3 -c "import ctypes; ctypes.CDLL('libcublas.so.12'); ctypes.CDLL('libcublasLt.so.12')"
EOF
