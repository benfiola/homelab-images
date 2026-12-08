ARG HA_VERSION=2026.12.0@sha256:c9919da0a62f34530d1c640e15c4ec145e86360e22c30d6c55fb59304824f6b6

FROM alpine:3@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS addons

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
