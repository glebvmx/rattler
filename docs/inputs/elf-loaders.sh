#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Static check for the pinned amd64 extraction and script report in ROOT.md.
set -euo pipefail
# Never search relative to the package tree after changing directories.
export PATH=/usr/bin:/bin LC_ALL=C
umask 077
root=$(realpath -e -- "${1:?pass the trusted package tree}")
report=$(realpath -e -- "${2:?pass interpreter-report}")
mkdir elf-report
cd ./elf-report
out=$PWD

(
    cd -- "$report"
    sha256sum --strict -c - <<'PINS'
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  bare.files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  bare.links
7c12f4ba26952e1af68a7183f1289b0eae91ffc55b3d69cea11b20908a54e22f  bare.modes
f37bc8df8ea64fe3f05a1521b2afc2e411d9d477b58118a0f88dbb387947a492  scripts.tsv
PINS
)

# Keep the same population as the script check without reading shebangs.
(
    cd -- "$root"
    find . -mindepth 1 -printf '%p\t%y\t%m\n' | sort > "$out/current.modes"
    find . -type l -printf '%p -> %l\n' | sort > "$out/current.links"
    find . -type f -perm /111 -print | sort > "$out/executable"
)
cmp "$report/bare.modes" current.modes
cmp "$report/bare.links" current.links
cut -f1 "$report/scripts.tsv" > scripts
comm -23 executable scripts > candidates
test "$(wc -l < candidates)" = 307
mawk 'NR == FNR {want[$0]=1; next} substr($0,67) in want' candidates "$report/bare.files" > checksums
test "$(wc -l < checksums)" = 307
(cd -- "$root" && sha256sum --strict --quiet -c "$out/checksums")

# Only inspect program headers. Keep absent PT_INTERP distinct from a parser error.
while IFS= read -r path; do
    readelf -lW -- "$root/$path" > program-headers
    interpreter=$(mawk '
        $1 == "INTERP" {segments++}
        /\[Requesting program interpreter: / {requests++; sub(/]$/, "", $4); name=$4}
        END {
            if (segments != requests || segments > 1) exit 1
            print segments ? name : "none"
        }
    ' program-headers)
    printf '%s\t%s\n' "$path" "$interpreter"
done < candidates > loaders.tsv
echo 'bb8eab23e4496bf7cb96364a17da7f67c4803831ac39e7488143fa097912d07e  loaders.tsv' |
    sha256sum --strict -c -

# These two literal link targets are relative in this tree. Do not use host /lib64.
loader=ld-linux-x86-64.so.2
test "$(readlink "$root/lib64")" = usr/lib64
test "$(readlink "$root/usr/lib64/$loader")" = "../lib/x86_64-linux-gnu/$loader"
resolved=$(realpath -e -- "$root/lib64/$loader")
test "$resolved" = "$root/usr/lib/x86_64-linux-gnu/$loader"
test -f "$resolved"
test -x "$resolved"
cut -f2 loaders.tsv | sort | uniq -c
mawk '$2 == "none"' loaders.tsv
sha256sum "$resolved"
