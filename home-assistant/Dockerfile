ARG HA_VERSION=2026.12.1@sha256:fabc5f84d03dec802ed41cf744f6b66440d5b02a93ab5760d30e6b18d0abd630

FROM alpine:3@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc AS addons

COPY install-*.sh /

RUN <<EOF
set -e
mkdir -p /addons/www /addons/custom_components /addons/blueprints/automation /addons/blueprints/script
for script in /install-*.sh; do ADDONS_DIR=/addons "$script"; done
rm /install-*.sh
EOF

FROM ghcr.io/home-assistant/home-assistant:${HA_VERSION}

ARG TARGETARCH

COPY --from=addons /addons /addons
COPY rootfs/ /

COPY patches/ /tmp/patches/

RUN <<'EOF'
set -e
apk add --no-cache patch jq
for p in /tmp/patches/*.patch; do patch -p1 -d /usr/src/homeassistant < "$p"; done
# the image ships generated translations, so patching strings.json alone isn't enough
TRANSLATIONS=/usr/src/homeassistant/homeassistant/components/esphome/translations/en.json
jq -s '.[0] * .[1]' "${TRANSLATIONS}" /tmp/patches/esphome-url-type-translations.json > /tmp/en.json
mv /tmp/en.json "${TRANSLATIONS}"
apk del patch jq
rm -rf /tmp/patches
EOF

COPY install-addon-requirements.py /install.py
RUN <<EOF
set -e

python3 /install.py /addons/custom_components
rm /install.py
EOF
