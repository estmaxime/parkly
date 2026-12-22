#!/usr/bin/env bash
# Prints which jobs of backend-ci.yml have to run, as GITHUB_OUTPUT lines. New modules and services
# are found by their go.mod and Dockerfile, so they don't have to be listed anywhere.
#
#   .github/scripts/find-changes.sh <event name>
set -euo pipefail

event=$1

# changed says whether a path differs from the base branch. GitHub checks a pull request out
# merged into its base branch, so HEAD^1 is that branch. If git fails, that counts as changed.
changed() {
  [ "$everything" = true ] || ! git diff --quiet HEAD^1 HEAD -- "$@"
}

if_changed() {
  if changed "$@"; then echo true; else echo false; fi
}

json() {
  jq --compact-output --null-input '$ARGS.positional' --args -- "$@"
}

everything=false
if [ "$event" != pull_request ] || changed .github/workflows/backend-ci.yml .github/scripts; then
  everything=true
fi

# All modules are tested together: they are quick, and a change in one can break another.
modules=()
if changed services go.work ':!*.md'; then
  for file in services/*/go.mod; do
    modules+=("$(basename "$(dirname "$file")")")
  done
fi

# The monolith is left out: it is released as a binary (backend-cd.yml).
images=()
for file in services/*/Dockerfile; do
  service=$(basename "$(dirname "$file")")
  if [ "$service" != backend ] &&
    changed "services/$service" services/shared services/protos services/.dockerignore ':!*.md' ':!*_test.go'; then
    images+=("$service")
  fi
done

echo "go-modules=$(json ${modules[@]+"${modules[@]}"})"
echo "images=$(json ${images[@]+"${images[@]}"})"
# With a wildcard, git only matches whole paths, so these end in /*.
echo "generated=$(if_changed 'services/*/api/*' 'services/*/internal/transport/http/oapi/*' 'services/*/Taskfile.yml' \
  services/shared/openapi services/redocly.yaml services/protos)"
echo "workflows=$(if_changed .github)"
