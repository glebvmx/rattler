#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Compare direct entries and one directory of candidates for the pinned tree.
set -euo pipefail
export LC_ALL=C PATH=/usr/bin:/bin
umask 077
root=$(realpath -e -- "${1:?pass the trusted bare extraction}")
loaders=$(realpath -e -- "${2:?pass the prior loaders.tsv}")
inputs=$(dirname "$(realpath -e -- "$0")")
mkdir dynamic-report
cd ./dynamic-report
out=$PWD

# Validate both the selected population and all possible local input paths.
echo "bb8eab23e4496bf7cb96364a17da7f67c4803831ac39e7488143fa097912d07e  $loaders" |
    sha256sum --strict -c -
(
    cd -- "$root"
    find . -type f -print0 | sort -z | xargs -0 -r sha256sum > "$out/files"
    find . -type l -printf '%p -> %l\n' | sort > "$out/links"
    find . -mindepth 1 -printf '%p\t%y\t%m\n' | sort > "$out/modes"
)
sha256sum --strict -c - <<'PINS'
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  links
7c12f4ba26952e1af68a7183f1289b0eae91ffc55b3d69cea11b20908a54e22f  modes
PINS

# Preserve tag order and include even the paths with no selected entries.
while IFS=$'\t' read -r file rest; do
    readelf -dW -- "$root/$file" > tags
    mawk -v file="$file" '
        $2 ~ /^\((NEEDED|RPATH|RUNPATH)\)$/ {
            tag=substr($2,2,length($2)-2)
            if (!match($0,/\[.*\]$/)) exit 1
            print file "\t" tag "\t" substr($0,RSTART+1,RLENGTH-2)
            n++
        }
        END {if (!n) print file "\t-\t-"}
    ' tags
done < "$loaders" > elf-dynamic.tsv
cmp "$inputs/elf-dynamic.tsv" elf-dynamic.tsv

mawk -F '\t' '$2=="NEEDED" {print $3}' elf-dynamic.tsv | sort -u > names
dir=$root/usr/lib/x86_64-linux-gnu
while IFS= read -r name; do
    [[ $name != */* && -n $name ]]
    target=$(realpath -e -- "$dir/$name")
    [[ $target == "$dir/"* && -f $target ]]
    readelf -hdW -- "$target" > headers
    grep -Eq '^  Class: +ELF64$' headers
    grep -Eq '^  Data: .*little endian$' headers
    grep -Eq '^  Type: +DYN ' headers
    grep -Eq '^  Machine: +Advanced Micro Devices X86-64$' headers
    test "$(mawk '$2=="(SONAME)" {print $NF}' headers)" = "[$name]"
    digest=$(sha256sum < "$target")
    printf '%s\t%s\t%s\n' "$name" "${target#"$root"}" "${digest%% *}"
done < names > elf-candidates.tsv
cmp "$inputs/elf-candidates.tsv" elf-candidates.tsv
sha256sum elf-dynamic.tsv elf-candidates.tsv
