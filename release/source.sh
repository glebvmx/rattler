#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Export exactly the reviewed Git objects. Supply a new output directory outside Git.
set -euo pipefail
umask 022
export LC_ALL=C TZ=UTC GOPROXY=off GOTOOLCHAIN=local GOENV=off GOWORK=off GOFLAGS=
base=3237c1496bb7566637d2bacf51c67d8c984d4e56
tree=0910be818f0d294300395cfba2a0c40d577af4f7
name=rattler-0.1.0
out=$(realpath -m -- "${1:?expected new output path}")
root=$(git rev-parse --show-toplevel)
cd "$root"
test "$(git rev-parse HEAD)" = "${REV:?expected reviewed fork commit}"
state=$(git status --porcelain --ignored --untracked-files=all)
test -z "$state"
case "$out/" in "$root/"*) exit 1 ;; esac
mkdir -- "$out"
tmp=$(mktemp -d "$out/.stage.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
stage=$tmp/checkout
git clone -q --no-local --no-checkout . "$stage"
git -C "$stage" checkout -q --detach "$base"
(cd experiments && go run ./candidate -rc2 "$stage") >"$tmp/tree"
test "$(cat "$tmp/tree")" = "$tree"
pkg=$tmp/$name
mkdir -p "$pkg/src"
git -C "$stage" -c tar.umask=0022 archive --format=tar "$tree" | tar xf - -C "$pkg/src"
bash release/verify.sh "$pkg/src"
git -C "$stage" diff --cached --no-renames --name-status "$base" >"$pkg/CHANGES.tsv"
git -C "$stage" ls-tree -r "$tree" >"$pkg/SOURCES.txt"
(
  cd "$pkg/src"
  find . \( -type f -o -type l \) \( -iname 'license*' -o -iname 'licence*' -o -iname 'copyright' \
    -o -iname 'authors' -o -iname 'unlicense' -o -iname 'copying' -o -iname 'notice' -o -iname 'notice*.md' -o -iname '*.notice' -o -iname 'attribution*' \) \
    -print0 | sort -z | xargs -0 sha256sum
) >"$pkg/NOTICES.sha256"
# Carry modification notices even on the exact-output fixtures. Only the local
# restored tree loses these transport lines, so replay sees the reviewed bytes.
mv "$pkg/src" "$pkg/payload"
notice='# Modified by Rattler from Anthropic Rattle. See CHANGES.tsv.'
sed -i "2i$notice" "$pkg/payload/rattle/bootstrap/recheck/recheck.sh"
sed -i "1i$notice" "$pkg/payload/rattle/tests/dialect/moves/expected.txt" \
  "$pkg/payload/rattle/tests/errors/patterns.stderr"
cp release/{RELEASE.md,verify.sh,restore.sh} "$pkg/"
cp experiments/02-caches/graph/main.go "$pkg/cache-plan.go"
cp experiments/13-includes/NOTICE "$pkg/NOTICE.open-rattle"
for notice in experiments/1[4-7]-*/NOTICE; do cmp "$notice" "$pkg/NOTICE.open-rattle"; done
# Pin the fork metadata as well as the staged sources.
printf 'fork=%s\nupstream=%s\nsource_tree=%s\n' "$REV" "$base" "$tree" >"$pkg/ORIGIN"
bash "$pkg/restore.sh" "$tmp/restored"
file=$name-source.tar.gz
tar --sort=name --format=gnu --owner=0 --group=0 --numeric-owner --mtime=@0 \
    --mode='u+rwX,go+rX,go-w' -C "$tmp" -cf - "$name" | gzip -n >"$tmp/$file"
(cd "$tmp" && sha256sum "$file" >SHA256SUMS)
mv "$tmp/$file" "$tmp/SHA256SUMS" "$out/"
