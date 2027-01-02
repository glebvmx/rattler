#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Follow DT_NEEDED names in one directory of the pinned Debian extraction.
set -euo pipefail
export LC_ALL=C PATH=/usr/bin:/bin
umask 077
root=$(realpath -e -- "${1:?pass the trusted bare extraction}")
inputs=$(dirname "$(realpath -e -- "$0")")
mkdir transitive-report
cd ./transitive-report
out=$PWD

(
    cd -- "$inputs"
    sha256sum --strict -c - <<'PINS'
f150ff3bd938e8635232d3da4128eff2fcd9c8409b6992864e823732c0be590c  elf-dynamic.tsv
082c7d0c835f82f56964d622f4cf53332d4dd5a00c9cb1a3fe23477f9ba11906  elf-candidates.tsv
PINS
)
(
    cd -- "$root"
    find . -type f -print0 | sort -z | xargs -0 -r sha256sum > "$out/files"
    find . -type l -printf '%p -> %l\n' | sort > "$out/links"
)
sha256sum --strict -c - <<'PINS'
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  links
PINS

# First discovery in a FIFO queue gives the shortest distance from any seed.
declare -A depth
queue=()
enqueue() {
    [[ $1 =~ ^[a-zA-Z0-9_+.-]+$ ]] || exit 1
    if [[ ! -v depth[$1] ]]; then
        depth[$1]=$2
        queue+=("$1")
    fi
}
while IFS=$'\t' read -r seed rest; do
    enqueue "$seed" 0
done < "$inputs/elf-candidates.tsv"

dir=$root/usr/lib/x86_64-linux-gnu
for ((i=0; i<${#queue[@]}; i++)); do
    name=${queue[i]}
    level=${depth[$name]}
    target=$(realpath -e -- "$dir/$name")
    [[ $target == "$dir/"* && -f $target ]]
    path=${target#"$root"}
    digest=$(sha256sum < "$target")
    # Reuse the earlier dynamic entries for overlapping paths, including leaves.
    mawk -F '\t' -v key=".$path" '$1==key {print $2, $3}' "$inputs/elf-dynamic.tsv" > tags
    if [[ ! -s tags ]]; then
        readelf -hdW -- "$target" > headers
        grep -Eq '^  Class: +ELF64$' headers
        grep -Eq '^  Data: .*little endian$' headers
        grep -Eq '^  Type: +DYN ' headers
        grep -Eq '^  Machine: +Advanced Micro Devices X86-64$' headers
        test "$(mawk '$2=="(SONAME)" {print $NF}' headers)" = "[$name]"
        mawk '
            $2 == "(RPATH)" || $2 == "(RUNPATH)" {exit 1}
            $2 == "(NEEDED)" {
                if (!match($0,/\[.*\]$/)) exit 1
                print "NEEDED", substr($0,RSTART+1,RLENGTH-2)
            }
        ' headers > tags
    fi
    deps=()
    while read -r tag child; do
        [[ $tag == - ]] && continue
        test "$tag" = NEEDED
        enqueue "$child" "$((level+1))"
        deps+=("$child")
        printf '%s\t%s\n' "$name" "$child" >> edges
    done < tags
    list=$(IFS=,; echo "${deps[*]}")
    printf '%s\t%s\t%s\t%s\t%s\n' "$level" "$name" "$path" "${digest%% *}" "${list:--}"
done > elf-transitive.tsv

# tsort treats a self-pair as a node declaration, so check it separately.
mawk '$1==$2 {exit 1}' edges
tsort edges > order
cmp "$inputs/elf-transitive.tsv" elf-transitive.tsv
sha256sum elf-transitive.tsv
