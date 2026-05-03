#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
REPORT_DIR="$PROJECT_ROOT/.security-reports"
CONFIG_PATH="$PROJECT_ROOT/.semgrep/security.yml"
TARGET_PATH="$PROJECT_ROOT/src"
JSON_REPORT="$REPORT_DIR/semgrep-results.json"
SARIF_REPORT="$REPORT_DIR/semgrep-results.sarif"

mkdir -p "$REPORT_DIR"

if [[ ! -f "$CONFIG_PATH" ]]; then
  echo "Semgrep config not found at $CONFIG_PATH" >&2
  exit 2
fi

declare -a SEMGREP_CMD
if command -v semgrep >/dev/null 2>&1; then
  SEMGREP_CMD=(semgrep)
elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  SEMGREP_CMD=(
    docker run --rm
    -v "$PROJECT_ROOT:/src"
    -w /src
    semgrep/semgrep:latest
    semgrep
  )
else
  cat >&2 <<'MSG'
Semgrep is not installed and Docker is not available (or the daemon is not running).
Install Semgrep locally (https://semgrep.dev/docs/getting-started/quickstart)
or start Docker so this script can run semgrep/semgrep.
MSG
  exit 2
fi

cd "$PROJECT_ROOT"

CONFIG_REL=".semgrep/security.yml"
TARGET_REL="src"
JSON_REPORT_REL=".security-reports/semgrep-results.json"
SARIF_REPORT_REL=".security-reports/semgrep-results.sarif"

echo "Running Semgrep policy scan..."
set +e
"${SEMGREP_CMD[@]}" scan \
  --config "$CONFIG_REL" \
  --error \
  --exclude tests \
  --exclude .expo \
  --exclude node_modules \
  "$TARGET_REL"
SCAN_EXIT=$?

echo "Writing Semgrep JSON report to $JSON_REPORT"
"${SEMGREP_CMD[@]}" scan \
  --config "$CONFIG_REL" \
  --exclude tests \
  --exclude .expo \
  --exclude node_modules \
  --quiet \
  --json \
  --output "$JSON_REPORT_REL" \
  "$TARGET_REL"
JSON_EXIT=$?

echo "Writing Semgrep SARIF report to $SARIF_REPORT"
"${SEMGREP_CMD[@]}" scan \
  --config "$CONFIG_REL" \
  --exclude tests \
  --exclude .expo \
  --exclude node_modules \
  --quiet \
  --sarif \
  --output "$SARIF_REPORT_REL" \
  "$TARGET_REL"
SARIF_EXIT=$?
set -e

if [[ $JSON_EXIT -ne 0 || $SARIF_EXIT -ne 0 ]]; then
  echo "Semgrep report export failed." >&2
  exit 2
fi

if [[ $SCAN_EXIT -ne 0 ]]; then
  echo "Semgrep found issues. Review reports in $REPORT_DIR." >&2
  exit $SCAN_EXIT
fi

echo "Semgrep scan completed without findings."
