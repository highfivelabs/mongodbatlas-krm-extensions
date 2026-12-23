#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Regenerate types.yaml, config/crds, config/rbac and zz_generated.report.md from the
# pinned specs. RUNTIME is a krm-rest-runtime checkout (default: ../krm-rest-runtime).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd) root=$(cd "$here/../.." && pwd)
"$here/fetch-specs.sh"
# Apply the API-only extension to a copy of the pinned generator.
# Temporary: HFL-1640 moves it into krm-rest-runtime and deletes the patch.
generator=$(mktemp -d)
trap 'rm -rf "$generator"' EXIT
cp "${RUNTIME:-$root/../krm-rest-runtime}"/gen/*.py "$generator/"
patch -s -f -F 0 -d "$generator" -p1 < "$here/api-kinds.patch"
python3 "$generator/krmgen.py" "$here/vendor.yaml" "$root"
python3 "${RUNTIME:-$root/../krm-rest-runtime}/gen/examples.py" "$root"
python3 "$here/rbac.py" "$root"
