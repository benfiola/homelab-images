FROM rclone/rclone:1.76.1@sha256:62dae32d3bf7a5d665b6bdb184ae8a154f94a4ef3481de0172d9f25768166134 AS rclone

FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

ARG TARGETARCH

RUN <<EOF
apk add --no-cache bash blkid ca-certificates curl e2fsprogs iproute2 jq libarchive-tools mailcap rsync tzdata
EOF

COPY --from=rclone /usr/local/bin/rclone /usr/local/bin/rclone
