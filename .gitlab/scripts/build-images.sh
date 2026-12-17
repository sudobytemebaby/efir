#!/usr/bin/env bash
# Builds and pushes Containerfile-based images to GitLab Container Registry.
# Required env vars: CI_REGISTRY, CI_REGISTRY_IMAGE, CI_COMMIT_SHORT_SHA
# Optional: CI_COMMIT_TAG, CI_COMMIT_BRANCH
set -euo pipefail

IMAGE_TAGS="$CI_COMMIT_SHORT_SHA"

if [ -n "${CI_COMMIT_TAG:-}" ]; then
  IMAGE_TAGS="$IMAGE_TAGS $CI_COMMIT_TAG"
fi

if [ "${CI_COMMIT_BRANCH:-}" = "main" ]; then
  IMAGE_TAGS="$IMAGE_TAGS latest"
fi

echo "Image tags: $IMAGE_TAGS"

found=0

for containerfile in services/*/Containerfile; do
  [ -f "$containerfile" ] || continue
  svc=$(basename "$(dirname "$containerfile")")
  echo "→ Building $svc..."
  docker build -t "$CI_REGISTRY_IMAGE/$svc" -f "$containerfile" .
  for tag in $IMAGE_TAGS; do
    docker tag "$CI_REGISTRY_IMAGE/$svc" "$CI_REGISTRY_IMAGE/$svc:$tag"
    docker push "$CI_REGISTRY_IMAGE/$svc:$tag"
  done
  echo "✓ $svc pushed with tags: $IMAGE_TAGS"
  found=1
done

if [ "$found" -eq 0 ]; then
  echo "No Containerfiles found under services/."
fi
