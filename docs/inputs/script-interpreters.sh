#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Static lookup for the exact Debian trees described in ROOT.md.
set -euo pipefail
export LC_ALL=C
test "$(id -u)" -ne 0
PACKAGES=$(realpath -e -- "${1:?pass the trusted extracted package tree}")
LINKED=$(realpath -e -- "${2:?pass the trusted copy with the four links}")
test -d "$PACKAGES"
test -d "$LINKED"
umask 077
mkdir interpreter-report
cd ./interpreter-report

# Recompute all three inventories in a fresh working directory.
tree() (
    out=$PWD
    cd -- "$1"
    find . -type f -print0 | sort -z | xargs -0 -r sha256sum > "$out/$2.files"
    find . -type l -printf '%p -> %l\n' | sort > "$out/$2.links"
    find . -mindepth 1 -printf '%p\t%y\t%m\n' | sort > "$out/$2.modes"
)
tree "$PACKAGES" bare
sha256sum --strict -c - <<'PINS'
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  bare.files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  bare.links
7c12f4ba26952e1af68a7183f1289b0eae91ffc55b3d69cea11b20908a54e22f  bare.modes
PINS
tree "$LINKED" linked
cmp bare.files linked.files
for kind in links modes; do
    comm -23 "bare.$kind" "linked.$kind" > removed
    test ! -s removed
    comm -13 "bare.$kind" "linked.$kind" > "added.$kind"
    test "$(wc -l < "added.$kind")" = 4
    cat "added.$kind"
done
(
    cd -- "$PACKAGES"
    test "$(find . -type f -perm /111 -printf x | wc -c)" -eq 487
    find . -type f -perm /111 -print0 | sort -z |
        xargs -0 -r mawk '{
            if (substr($0, 1, 2) == "#!") print FILENAME "\t" $0
            nextfile
        }'
) > scripts.tsv
wc -l scripts.tsv
cut -f2- scripts.tsv | sort | uniq -c

sha256sum --strict -c - <<'PINS'
9b8204e27d1174931043262c6d43ca9aa7f1115164fad242ae65af3787c9f045  added.links
e4c43e34f8261d6193008761419ea4eba188615d139ba085c3e368a2146ee839  added.modes
f37bc8df8ea64fe3f05a1521b2afc2e411d9d477b58118a0f88dbb387947a492  scripts.tsv
PINS
cut -f2- scripts.tsv | sed 's/^#![[:blank:]]*//' |
    mawk '{print $1}' | sort | uniq -c > counts
# Look up the pinned paths under each root, including absolute links.
resolve() {
    env -i PATH=/usr/bin:/bin LC_ALL=C unshare -Urnm bash -euc '
        mount --bind "$1" "$1"
        mount -o remount,bind,ro,nodev,nosuid "$1"
        exec /usr/sbin/chroot "$1" /bin/bash -eu -s
    ' bash "$1" 3<counts <<'INNER'
while read -r n path <&3; do
    if [[ -f "$path" && -x "$path" ]]; then
        target=$(readlink -e "$path")
        if [[ $path == /usr/bin/env ]]; then
            py=$(type -P python3)
            test -f "$py" && test -x "$py" || exit 1
            test "$(readlink -e "$py")" = /usr/bin/python3.13
        fi
    elif [[ ! -e "$path" && ! -L "$path" ]]; then
        target=missing
    else
        exit 1
    fi
    printf '%s\t%s\t%s\n' "$n" "$path" "$target"
done
INNER
}
resolve "$PACKAGES" > bare.tsv
resolve "$LINKED" > linked.tsv
paste bare.tsv linked.tsv
sha256sum --strict -c - <<'REPORTS'
212cfd0368b5b3032c0da88a5b96df390d41c4357a1b63f4e8c42e02ee36df57  bare.tsv
753d0ae3d404e0d2b16a6cddc913eea4e175d06b7ef43504fc179002e7cc4058  linked.tsv
REPORTS
