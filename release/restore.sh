#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Keep the distributed copy intact. Restore only to a new local directory.
set -euo pipefail
pkg=$(cd "$(dirname "$0")" && pwd -P)
out=$(realpath -m -- "${1:?expected new destination outside the package}")
case "$out/" in "$pkg/"*) exit 1 ;; esac
mkdir -- "$out"
cp -a "$pkg/payload/." "$out/"
cd "$out"
for f in rattle/bootstrap/recheck/recheck.sh rattle/tests/dialect/moves/expected.txt rattle/tests/errors/patterns.stderr; do
  test -f "$f" && test ! -L "$f" || exit 1
  line=1
  if [[ $f == *.sh ]]; then line=2; fi
  test "$(sed -n "${line}p" "$f")" = '# Modified by Rattler from Anthropic Rattle. See CHANGES.tsv.'
  sed -i "${line}d" "$f"
done
sha256sum --strict --quiet -c "$pkg/NOTICES.sha256"
bash "$pkg/verify.sh" "$out"
