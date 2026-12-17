#!/usr/bin/env bash
# Checks for Containerfiles used to build the service images.
# Retains the has_dockerfiles output expected by the GitHub workflow.
set -euo pipefail

has_dockerfiles=false
for containerfile in services/*/Containerfile; do
  if [ -f "$containerfile" ]; then
    has_dockerfiles=true
    break
  fi
done

printf 'has_dockerfiles=%s\n' "$has_dockerfiles"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
  printf 'has_dockerfiles=%s\n' "$has_dockerfiles" >> "$GITHUB_OUTPUT"
fi
