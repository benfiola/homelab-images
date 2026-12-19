ARG HA_VERSION=2026.12.2@sha256:03c0f60f78b6957be16883a996aca11ba3b8bb9cdde4110e6f926a85cdcb2c6d

FROM alpine:3@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS addons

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
