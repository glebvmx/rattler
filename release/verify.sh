#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Run only on trusted, isolated inputs after checking the archive digest.
set -euo pipefail
export LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY
src=$(realpath -e -- "${1:?expected extracted src directory}")
test -d "$src"
test "$src" != /
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
find "$src" \( -name .git -o -type d -empty -o ! \( -type d -o -type f -o -type l \) \) -print -quit >"$tmp/invalid"
test ! -s "$tmp/invalid" || { cat "$tmp/invalid" >&2; exit 1; }
git init --quiet --bare --template= --object-format=sha1 "$tmp/repo"
# Include ignored fixtures. Use no index, object database or attributes from the fork.
g=(git -C "$src" --git-dir="$tmp/repo" --work-tree="$src" -c core.filemode=true -c core.symlinks=true)
"${g[@]}" add --force --all -- .
tree=$("${g[@]}" write-tree)
echo "$tree"
test "$tree" = 0910be818f0d294300395cfba2a0c40d577af4f7
