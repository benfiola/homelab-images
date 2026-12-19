FROM debian:trixie-slim@sha256:353279db7fe205451ab3aaf24621c31ce51c344b72fc8a1e9e8003dc03833747

RUN <<'EOF'
set -e
apt-get update
apt-get install -y --no-install-recommends avahi-daemon
rm -rf /var/lib/apt/lists/*
EOF

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
