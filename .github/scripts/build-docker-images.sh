#!/usr/bin/env bash
# Builds Docker images for all services that have a Containerfile.
# Images are tagged as efir-{service}:ci.
set -euo pipefail

found=0

for containerfile in services/*/Containerfile; do
  [ -f "$containerfile" ] || continue
  svc=$(basename "$(dirname "$containerfile")")
  echo "→ Building $svc..."
  docker build -t "efir-$svc:ci" -f "$containerfile" .
  echo "✓ efir-$svc:ci built."
  found=1
done

if [ "$found" -eq 0 ]; then
  echo "No Containerfiles found under services/."
fi
