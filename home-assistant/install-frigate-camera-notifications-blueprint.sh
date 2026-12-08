#!/bin/sh
set -e

# renovate: datasource=git-refs depName=https://github.com/SgtBatten/HA_blueprints branch=main
VERSION="4078a909511b707efdcef698735e37c9a4d119d9"
DEST="${ADDONS_DIR}/blueprints/automation"

apk add --no-cache curl
mkdir -p "${DEST}"
FILE="${DEST}/frigate_camera_notifications.yaml"
curl -o "${FILE}" -fsSL "https://raw.githubusercontent.com/SgtBatten/HA_blueprints/${VERSION}/Frigate_Camera_Notifications/Stable.yaml"

# notifications are tagged with detections[0], which frigate doesn't keep in a
# stable order, so later notifications don't replace earlier ones. tag them with
# the review id instead.
if ! grep -qF 'id: "{{ detections[0] }}"' "${FILE}" || ! grep -qE '[Tt]ag: "?\{\{ id \}\}' "${FILE}"; then
  echo "frigate blueprint no longer tags notifications by detections[0]; review and drop this patch" >&2
  exit 1
fi
sed -i -E 's/([Tt]ag: "?)\{\{ id \}\}/\1{{ review_id }}/' "${FILE}"
