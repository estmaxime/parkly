# Newman Tests

This folder stores Postman requests as YAML files. Newman requires Postman Collection JSON, so the build script generates Newman-ready assets in `postman/dist/`.

## Install

```bash
cd postman
npm install
```

## Run tests

```bash
# Run all requests in the collection
npm run newman:run

# Run only one folder
npm run newman:run:auth
npm run newman:run:bookings
npm run newman:run:owner
npm run newman:run:reviews
```

## Run in Docker

```bash
# From repo root: start backend stack
docker compose -f backend/docker-compose.yaml --env-file backend/.env up -d app

# Run Newman in Docker (same compose network, baseUrl=http://app:8080)
docker compose -f backend/docker-compose.yaml --env-file backend/.env --profile tests run --rm --build newman
```

```bash
# Run only one folder in Docker
docker compose -f backend/docker-compose.yaml --env-file backend/.env --profile tests run --rm \
  -e NEWMAN_FOLDER="Auth" \
  newman

# Override base URL in Docker (if needed)
docker compose -f backend/docker-compose.yaml --env-file backend/.env --profile tests run --rm \
  -e NEWMAN_BASE_URL="http://app:8080" \
  newman

# Provide a Google ID token for OAuth positive-path test (optional)
docker compose -f backend/docker-compose.yaml --env-file backend/.env --profile tests run --rm \
  -e NEWMAN_GOOGLE_ID_TOKEN="your-google-id-token" \
  newman
```

## Useful overrides

```bash
# Override base URL at runtime
npm run newman:run -- --env-var baseUrl=http://127.0.0.1:8080

# Provide admin credentials for admin endpoints (if not in globals)
npm run newman:run -- \
  --env-var adminEmail=admin@example.com \
  --env-var adminPassword=secret \
  --env-var adminDeviceId=dev-001

# Provide Google ID token for OAuth positive-path test (optional)
npm run newman:run -- --env-var googleIdToken=your-google-id-token

# Build artifacts only
npm run newman:build

# Build a specific collection folder under postman/collections
npm run newman:build -- --collection Parkly
```

## Notes

1. Build output files are generated into `postman/dist/`.
2. Form-data file fields with empty `src` in YAML are exported as disabled entries. To test those endpoints, set a concrete file path in the request YAML.
3. `Register` is expected to return `201 Created` (not `200 OK`).
4. This suite is positive-path only: tested requests are expected to return `2xx`.
5. OAuth Google login runs only when `googleIdToken` is provided.
