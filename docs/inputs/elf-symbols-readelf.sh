#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Cross-check the Go inventory with GNU readelf on the same trusted inputs.
set -euo pipefail
export LC_ALL=C PATH=/usr/bin:/bin
root=$(realpath -e -- "$1")
inputs=$(dirname "$(realpath -e -- "$0")")
mawk -F '\t' '
    NR==FNR {lib[substr($1,2)]="-"; next}
    {lib[$3]=$2}
    END {for (p in lib) print p "\t" lib[p]}
' "$inputs/elf-dynamic.tsv" "$inputs/elf-transitive.tsv" |
while IFS=$'\t' read -r path lib; do
    readelf -W --dyn-syms -V -- "$root$path" |
    mawk -v path="$path" -v lib="$lib" '
        BEGIN {
            OFS="\t"
            bind["GLOBAL"]=1; bind["WEAK"]=2; bind["UNIQUE"]=10
            vis["DEFAULT"]=0; vis["PROTECTED"]=3
        }
        $2=="Version:" && $4=="File:" {provider=$5}
        $2=="Name:" && $6=="Version:" {need[$7]=provider; label[$7]=$3}
        $1 ~ /^[0-9]+:$/ && $8 ~ /@/ {
            split($8, part, /@+/)
            if ($7=="UND") {
                id=substr($9,2,length($9)-2)
                imports[++n]=id
                names[n]=part[1]; versions[n]=part[2]
                binding[n]=bind[$5]; visibility[n]=vis[$6]
            } else if (lib!="-" && ($5 in bind) && ($6 in vis) && NF==8) {
                print "D", path, lib, part[2], part[1], bind[$5], vis[$6]
            }
        }
        END {
            for (i=1; i<=n; i++) {
                id=imports[i]
                if (!(id in need) || label[id]!=versions[i]) exit 1
                print "I", path, need[id], versions[i], names[i], binding[i], visibility[i]
            }
        }
    '
done | sort
