#!/usr/bin/env bash
# Prints "true" when no other tag has a higher version, and "false" otherwise.
# The beta packages use it, so a patch for an older version (0.6.1) does not
# replace a newer candidate (0.7.0-rc.1).
# Usage: ./scripts/is-newest-release.sh vX.Y.Z[-prerelease]
set -euo pipefail

TAG="${1:?usage: $0 vX.Y.Z[-prerelease]}"

# The suffix setting sorts v1.2.3-rc.1 before v1.2.3, as SemVer does.
TAGS="$(git -c versionsort.suffix=- tag --list 'v[0-9]*' --sort=version:refname)"
if [ "$TAG" = "${TAGS##*$'\n'}" ]; then echo true; else echo false; fi
