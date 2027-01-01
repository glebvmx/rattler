#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Check version labels in the exact Rattler Debian inventory.
set -euo pipefail
export LC_ALL=C PATH=/usr/bin:/bin
umask 077
root=$(realpath -e -- "${1:?pass the trusted bare extraction}")
inputs=$(dirname "$(realpath -e -- "$0")")
mkdir version-report
cd ./version-report
out=$PWD

(
    cd -- "$inputs"
    sha256sum --strict -c - <<'PINS'
f150ff3bd938e8635232d3da4128eff2fcd9c8409b6992864e823732c0be590c  elf-dynamic.tsv
cc12a68ab976aa1db88bd872d02f90a194e23c6f13b1c9f22453c410935d6848  elf-transitive.tsv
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

# One row per path. Use the pinned SONAME for all library candidates.
mawk -F '\t' '
    NR==FNR {lib[substr($1,2)]="-"; next}
    {lib[$3]=$2}
    END {for (p in lib) print p "\t" lib[p]}
' "$inputs/elf-dynamic.tsv" "$inputs/elf-transitive.tsv" | sort > paths
test "$(wc -l < paths)" = 387

while IFS=$'\t' read -r path lib; do
    readelf -VW -- "$root$path" > headers
    mawk -v path="$path" -v lib="$lib" '
        BEGIN {OFS="\t"}
        function flags(s) {
            if (s=="none") return 0
            if (s=="WEAK") return 2
            exit 1
        }
        /^Version / {section=$2}
        section=="definition" && lib!="-" && $2=="Rev:" && $5!="BASE" {
            print "D",path,lib,$NF,flags($5)
        }
        section=="needs" && $2=="Version:" {provider=$5}
        section=="needs" && $2=="Name:" {print "N",path,provider,$3,flags($5)}
    ' headers
done < paths | sort > records.tsv

# Match the requested provider and name together. Retain repeated requirements.
mawk -F '\t' '
    $1=="D" {defined[$3,$4]=1}
    $1=="N" {
        if (!(($3,$4) in defined)) {
            print "missing", $2, $3, $4 > "/dev/stderr"
            bad=1
        }
        count[$3 "\t" $4]++
    }
    END {
        if (bad) exit 1
        for (key in count) print key "\t" count[key]
    }
' records.tsv | sort > elf-versions.tsv
echo '9af5f2daf9bb3f8ddb8e8a39e14701f70a197baf03be3b84c4a36ca5901b4090  records.tsv' |
    sha256sum --strict -c -
cmp "$inputs/elf-versions.tsv" elf-versions.tsv
sha256sum elf-versions.tsv
