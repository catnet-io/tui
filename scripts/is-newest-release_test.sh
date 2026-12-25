#!/usr/bin/env bash
# Tests is-newest-release.sh in a throwaway repository.
set -euo pipefail

SCRIPT="$(cd "$(dirname "$0")" && pwd)/is-newest-release.sh"
REPO="$(mktemp -d)"
trap 'rm -rf "$REPO"' EXIT
cd "$REPO"

git init -q -b main
git config user.name test
git config user.email test@example.com
git config commit.gpgsign false
git config tag.gpgsign false
git commit -q --allow-empty -m "chore: release"

# Creates the tag, then checks the answer for it.
check() {
  local want="$1" tag="$2" got
  git tag "$tag"
  got="$("$SCRIPT" "$tag")"
  if [ "$got" != "$want" ]; then
    echo "FAIL: $tag: expected $want, got $got"
    exit 1
  fi
  echo "PASS: $tag: $got"
}

check true v0.6.0
check true v0.7.0-rc.2
check true v0.7.0-rc.10
check false v0.7.0-rc.9
check false v0.6.1
check true v0.7.0
check false v0.7.0-rc.11
check true v0.10.0-rc.1
check false v0.9.0
