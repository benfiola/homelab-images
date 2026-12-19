FROM rclone/rclone:1.76.1@sha256:62dae32d3bf7a5d665b6bdb184ae8a154f94a4ef3481de0172d9f25768166134 AS rclone

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

ARG TARGETARCH

RUN <<EOF
apk add --no-cache bash blkid ca-certificates curl e2fsprogs iproute2 jq libarchive-tools mailcap rsync tzdata
EOF

COPY --from=rclone /usr/local/bin/rclone /usr/local/bin/rclone
