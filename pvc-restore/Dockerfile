FROM debian:trixie-slim@sha256:353279db7fe205451ab3aaf24621c31ce51c344b72fc8a1e9e8003dc03833747

ARG TARGETARCH

COPY .build/pvc-restore_linux_${TARGETARCH} /usr/bin/pvc-restore

ENTRYPOINT ["pvc-restore"]
