# Parkly

Parkly is a mobile parking marketplace for discovering, booking, and renting parking spots in real time. The app includes a map/list explorer, driver bookings, owner listing management, messaging/calls, payments, reviews, admin management screens, and local mock/HTTP E2E coverage.

## Repository Structure

```text
.
├── backend/   # Go HTTP API, PostgreSQL/PostGIS, Redis, WebSocket services
├── frontend/  # Expo React Native app, unit tests, Maestro/Appium E2E tests
├── postman/   # API collections
└── docker/    # Supporting Docker files
```

## Prerequisites

- Node.js and npm
- Go 1.25 or newer
- Docker and Docker Compose
- iOS Simulator or Android Emulator for mobile runs
- Maestro CLI for Maestro E2E tests

```bash
curl -Ls "https://get.maestro.mobile.dev" | bash
maestro --version
```

## Backend Quickstart

```bash
cd backend
cp .env.example .env
cp configs/config.example.yaml configs/config.yaml
task docker-up
```

The API runs at `http://localhost:8080`, with API routes under `http://localhost:8080/api`.

Useful backend commands:

```bash
task run-web
task test
task docker-down
```

Backend details live in [backend/README.md](backend/README.md).

## Frontend Quickstart

```bash
cd frontend
npm install
npm start
```

For native builds:

```bash
npm run ios
npm run android
```

By default the frontend uses mock mode:

```env
EXPO_PUBLIC_API_MODE=mock
```

To run against the local backend, set:

```env
EXPO_PUBLIC_API_MODE=http
EXPO_PUBLIC_API_URL=http://localhost:8080/api
```

Frontend details live in [frontend/README.md](frontend/README.md).

## Tests

Backend:

```bash
cd backend
task test
```

Frontend static/unit checks:

```bash
cd frontend
npm run format:check
npm run lint
npm test -- --ci
```

## Maestro E2E

Smoke Maestro flows run from `frontend/.maestro/flows/`:

```bash
cd frontend
npm run maestro
```

Mock-mode comprehensive journeys run from `frontend/.maestro/comprehensive/`:

```bash
npm run maestro:comprehensive
```

HTTP backend smoke flows run from `frontend/.maestro/http/` and require an app build configured with `EXPO_PUBLIC_API_MODE=http`:

```bash
npm run maestro:http -- \
  --env MAESTRO_HTTP_USER_EMAIL=user@example.com \
  --env MAESTRO_HTTP_USER_PASSWORD='user-password'
```

For local HTTP comprehensive E2E, seed deterministic data and run the suite:

```bash
npm run maestro:http:seeded
```

That command applies `backend/db/seeds/seed_maestro_e2e.sql` and supplies seeded Maestro env values for:

- `maestro.driver@parkly.test` / `password123`
- `maestro.owner@parkly.test` / `password123`
- `maestro.admin@parkly.test` / `password123`
- A fixed parking, active/upcoming/past bookings, a pending approval booking, a review, and a conversation

To seed only and print the env values:

```bash
npm run maestro:http:seed
```

Full Maestro instructions are in [frontend/README-maestro.md](frontend/README-maestro.md).

## Security Notes

- Do not commit real credentials, Stripe keys, Firebase keys, or production backend URLs.
- Keep local secrets in `.env` files generated from the checked-in examples.
- HTTP-mode mobile OAuth and Stripe checkout are not automated by the local comprehensive Maestro suite.

## License

See [LICENSE](LICENSE).
