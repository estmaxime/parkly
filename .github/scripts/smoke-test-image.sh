#!/usr/bin/env bash
# Starts a service's image as Kubernetes will, read-only and without capabilities, with its
# example configuration, an empty Postgres and a Redis. It has to apply its migrations, become
# ready and stop cleanly. There is no Kafka: services have to start without it.
#
#   docker build -f services/user/Dockerfile -t parkly/user services
#   .github/scripts/smoke-test-image.sh user parkly/user
set -euo pipefail

service=$1
image=$2
name="smoke-$service-$$"
configs=$(mktemp -d)

cleanup() {
  docker rm --force --volumes "$name" "$name-postgres" "$name-redis" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
  rm -rf "$configs"
}
trap cleanup EXIT

fail() {
  docker logs "$name" 2>&1 | tail -n 50 || true
  echo "::error::$service: $1"
  exit 1
}

# wait_for runs a command every second until it succeeds. It gives up after a minute, or when
# the container stops.
wait_for() {
  local container=$1
  shift
  for _ in $(seq 60); do
    if "$@" >/dev/null 2>&1; then return 0; fi
    if [ "$(docker inspect --format '{{.State.Running}}' "$container")" != true ]; then return 1; fi
    sleep 1
  done
  return 1
}

# Every key the configuration names, made up for this run.
cp "services/$service/configs/config.example.yaml" "$configs/config.yaml"
mkdir "$configs/keys"
sed -n 's#.*configs/keys/\([a-z0-9-]*\)\..*#\1#p' "$configs/config.yaml" | sort -u | while read -r key; do
  openssl genpkey -algorithm ed25519 -out "$configs/keys/$key.pem"
  openssl pkey -in "$configs/keys/$key.pem" -pubout -out "$configs/keys/$key.pub.pem"
done
chmod -R a+rX "$configs" # the image runs as another user

docker network create "$name" >/dev/null
docker run --detach --name "$name-postgres" --network "$name" \
  --env POSTGRES_USER=parkly --env POSTGRES_PASSWORD=smoke --env POSTGRES_DB=smoke \
  postgis/postgis:17-3.5 >/dev/null
docker run --detach --name "$name-redis" --network "$name" redis:7-alpine redis-server --requirepass smoke >/dev/null
# Over TCP, because the server that only prepares the database doesn't listen there.
wait_for "$name-postgres" docker exec "$name-postgres" pg_isready --host 127.0.0.1 --username parkly ||
  fail "Postgres didn't start"

docker run --detach --name "$name" --network "$name" --publish 127.0.0.1::8080 \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  --volume "$configs:/app/configs:ro" \
  --env HTTP_PORT=8080 --env LOG_FORMAT=json \
  --env POSTGRES_HOST="$name-postgres" --env POSTGRES_DB=smoke --env POSTGRES_PASSWORD=smoke \
  --env REDIS_HOST="$name-redis" --env REDIS_PASSWORD=smoke \
  --env S3_ACCESS_KEY_ID=smoke --env S3_SECRET_ACCESS_KEY=smoke \
  --env STRIPE_SECRET_KEY=sk_test_smoke --env STRIPE_WEBHOOK_SECRET=whsec_smoke \
  "$image" >/dev/null

address=$(docker port "$name" 8080/tcp) || fail "it stopped right after it started"
wait_for "$name" curl --fail --max-time 3 "http://$address/health/ready" || fail "it didn't become ready"
curl --silent --fail --max-time 3 "http://$address/health/live" >/dev/null || fail "it is ready, but not live"

docker stop --time 25 "$name" >/dev/null
exit_code=$(docker inspect --format '{{.State.ExitCode}}' "$name")
[ "$exit_code" = 0 ] || fail "it stopped with exit code $exit_code"

echo "$service: ready with all migrations applied, and stopped cleanly"
