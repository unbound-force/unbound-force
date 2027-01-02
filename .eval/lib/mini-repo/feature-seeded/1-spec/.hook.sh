#!/usr/bin/env bash
# Same spec as feature-clean: the seeded defects are departures from it.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --checksum --exclude .commit --exclude .hook.sh "$here/../../feature-clean/1-spec/" ./
