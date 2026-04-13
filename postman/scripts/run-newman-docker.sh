#!/usr/bin/env sh
set -eu

BASE_URL="${NEWMAN_BASE_URL:-http://app:8080}"
COLLECTION="${NEWMAN_COLLECTION:-}"
FOLDER="${NEWMAN_FOLDER:-}"
ADMIN_EMAIL="${NEWMAN_ADMIN_EMAIL:-}"
ADMIN_PASSWORD="${NEWMAN_ADMIN_PASSWORD:-}"
ADMIN_DEVICE_ID="${NEWMAN_ADMIN_DEVICE_ID:-}"
GOOGLE_ID_TOKEN="${NEWMAN_GOOGLE_ID_TOKEN:-}"

if [ -n "$COLLECTION" ]; then
  npm run newman:build -- --collection "$COLLECTION"
else
  npm run newman:build
fi

if [ -n "$FOLDER" ]; then
  set -- --folder "$FOLDER" "$@"
fi

exec npx --no-install newman run dist/collection.postman_collection.json \
  --globals dist/globals.postman_globals.json \
  --env-var "baseUrl=$BASE_URL" \
  --env-var "adminEmail=$ADMIN_EMAIL" \
  --env-var "adminPassword=$ADMIN_PASSWORD" \
  --env-var "adminDeviceId=$ADMIN_DEVICE_ID" \
  --env-var "googleIdToken=$GOOGLE_ID_TOKEN" \
  "$@"
