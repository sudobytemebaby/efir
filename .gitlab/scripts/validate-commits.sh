#!/usr/bin/env bash
# Validates commit messages against Conventional Commits format.
# Translates GitLab CI variables into the range expected by the validator.
set -euo pipefail

PATTERN='^(feat|fix|infra|refactor|test|docs|ci|style|chore)(\([a-z0-9-]+\))?: \S.{0,99}$'
ZERO_SHA='0000000000000000000000000000000000000000'

if [ -n "${CI_MERGE_REQUEST_DIFF_BASE_SHA:-}" ]; then
  range="$CI_MERGE_REQUEST_DIFF_BASE_SHA..$CI_COMMIT_SHA"
elif [ -n "${CI_MERGE_REQUEST_SOURCE_BRANCH_SHA:-}" ] && [ -n "${CI_MERGE_REQUEST_TARGET_BRANCH_SHA:-}" ]; then
  range="$CI_MERGE_REQUEST_TARGET_BRANCH_SHA..$CI_MERGE_REQUEST_SOURCE_BRANCH_SHA"
elif [ -n "${CI_COMMIT_BEFORE_SHA:-}" ] && [ "$CI_COMMIT_BEFORE_SHA" != "$ZERO_SHA" ]; then
  range="$CI_COMMIT_BEFORE_SHA..$CI_COMMIT_SHA"
else
  range="$CI_COMMIT_SHA^..$CI_COMMIT_SHA"
fi

echo "Validating commits in range: $range"

status=0
while IFS= read -r subject; do
  [ -n "$subject" ] || continue
  if ! printf '%s\n' "$subject" | grep -qE "$PATTERN"; then
    echo "✗ Invalid commit message: $subject"
    status=1
  else
    echo "✓ $subject"
  fi
done < <(git log --no-merges --format=%s "$range")

exit "$status"
