FROM debian:trixie-slim@sha256:353279db7fe205451ab3aaf24621c31ce51c344b72fc8a1e9e8003dc03833747

ARG TARGETARCH

RUN <<EOF
apt -y update
apt -y install ca-certificates procps
rm -rf /var/lib/apt/lists/*
EOF

COPY .build/dynamic-dns_linux_${TARGETARCH} /usr/bin/dynamic-dns

ENTRYPOINT ["dynamic-dns"]
