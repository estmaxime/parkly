#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
REPORT_DIR="$PROJECT_ROOT/.security-reports"
LOCKFILE_PATH="$PROJECT_ROOT/package-lock.json"
JSON_REPORT="$REPORT_DIR/osv-results.json"
SARIF_REPORT="$REPORT_DIR/osv-results.sarif"
OSV_DOCKER_IMAGE="ghcr.io/google/osv-scanner:latest"

mkdir -p "$REPORT_DIR"

if [[ ! -f "$LOCKFILE_PATH" ]]; then
  echo "Lockfile not found at $LOCKFILE_PATH" >&2
  exit 2
fi

run_local_osv_scan() {
  local format="$1"
  local output="$2"

  if osv-scanner scan source --help >/dev/null 2>&1; then
    osv-scanner scan source \
      --recursive "$PROJECT_ROOT" \
      --lockfile "$LOCKFILE_PATH" \
      --format "$format" \
      --output-file "$output"
    return $?
  fi

  if osv-scanner scan --help >/dev/null 2>&1; then
    osv-scanner scan \
      --recursive "$PROJECT_ROOT" \
      --lockfile "$LOCKFILE_PATH" \
      --format "$format" \
      --output-file "$output"
    return $?
  fi

  osv-scanner \
    --recursive \
    --lockfile="$LOCKFILE_PATH" \
    --format "$format" \
    --output "$output" \
    "$PROJECT_ROOT"
}

run_docker_osv_scan() {
  local format="$1"
  local output="$2"
  local docker_output="/src/.security-reports/$(basename "$output")"
  local docker_lockfile="/src/package-lock.json"

  if docker run --rm \
    -v "$PROJECT_ROOT:/src" \
    "$OSV_DOCKER_IMAGE" \
    scan source --help >/dev/null 2>&1; then
    docker run --rm \
      -v "$PROJECT_ROOT:/src" \
      "$OSV_DOCKER_IMAGE" \
      scan source \
      --recursive /src \
      --lockfile "$docker_lockfile" \
      --format "$format" \
      --output-file "$docker_output"
    return $?
  fi

  docker run --rm \
    -v "$PROJECT_ROOT:/src" \
    "$OSV_DOCKER_IMAGE" \
    --recursive \
    --lockfile="$docker_lockfile" \
    --format "$format" \
    --output "$docker_output" \
    /src
}

scan_with_osv() {
  local format="$1"
  local output="$2"

  if command -v osv-scanner >/dev/null 2>&1; then
    run_local_osv_scan "$format" "$output"
    return $?
  fi

  if command -v docker >/dev/null 2>&1; then
    run_docker_osv_scan "$format" "$output"
    return $?
  fi

  cat >&2 <<'MSG'
OSV-Scanner is not installed.
Install OSV-Scanner locally (https://google.github.io/osv-scanner/)
or install Docker so this script can run the official OSV scanner image.
MSG
  return 2
}

echo "Running OSV-Scanner (JSON report)..."
set +e
scan_with_osv json "$JSON_REPORT"
JSON_EXIT=$?

echo "Running OSV-Scanner (SARIF report)..."
scan_with_osv sarif "$SARIF_REPORT"
SARIF_EXIT=$?
set -e

if [[ $JSON_EXIT -eq 2 || $SARIF_EXIT -eq 2 ]]; then
  exit 2
fi

if [[ $JSON_EXIT -ne 0 || $SARIF_EXIT -ne 0 ]]; then
  if [[ ! -s "$JSON_REPORT" || ! -s "$SARIF_REPORT" ]]; then
    echo "OSV-Scanner execution failed before reports were produced." >&2
    exit 2
  fi

  echo "OSV-Scanner found vulnerabilities. Review reports in $REPORT_DIR." >&2
  # Preserve vulnerability failure semantics.
  exit 1
fi

echo "OSV-Scanner completed without findings."
