#!/usr/bin/env bash
# Example internal-import gate.
#
# Fails when any examples/**/*.go file imports
# github.com/chinmay-sawant/ownframe/internal/. Examples build against the
# public API only, so they can live in a separate repository. There is no
# allowlist: export what an example needs instead.
#
# Usage:
#   bash scripts/check-example-internal.sh
#
# Wired as `make internal-import-check`, which `make lint` calls.
set -euo pipefail

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
cd "$repo_root"

hits=$(grep -rn --include='*.go' --exclude-dir=.git --exclude-dir=temp \
	--exclude-dir=node_modules --exclude-dir=testdata \
	-E '"github.com/chinmay-sawant/ownframe/internal/' examples || true)

if [ -n "$hits" ]; then
	echo "internal-import-check: examples must not import ownframe/internal/:" >&2
	echo "$hits" >&2
	exit 1
fi

echo "internal-import-check: clean."
