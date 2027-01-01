#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Use the same trusted, immutable inputs after verifying them with the Go reader.
set -euo pipefail
export LC_ALL=C PATH=/usr/bin:/bin
root=$(realpath -e -- "$1")
inputs=$(dirname "$(realpath -e -- "$0")")
direct=$inputs/elf-dynamic.tsv
libs=$inputs/elf-transitive.tsv
{
    cut -f1 "$direct" | sed 's/^\.//'
    cut -f3 "$libs"
} | sort -u |
while IFS= read -r path; do
    readelf -W --dyn-syms -- "$root$path" |
    mawk -v path="$path" '
        BEGIN {OFS="\t"}
        $1 ~ /^[0-9]+:$/ && $8!="" {
            if ($7=="UND") {
                if ($8 !~ /@/) {
                    if ($5!="GLOBAL" && $5!="WEAK") exit 1
                    print "I",path,$8,($5=="GLOBAL" ? 1 : 2)
                }
            } else if ($5 ~ /^(GLOBAL|WEAK|UNIQUE)$/ && $6 ~ /^(DEFAULT|PROTECTED)$/ &&
                       $7!="ABS" && ($8 !~ /@/ || $8 ~ /@@/)) {
                sub(/@@.*/, "", $8)
                print "D",path,$8
            }
        }
    '
done |
mawk -F '\t' '
    BEGIN {OFS=FS}
    FILENAME==ARGV[1] {
        if ($2=="NEEDED") deps[substr($1,2)]=deps[substr($1,2)] "," $3
        next
    }
    FILENAME==ARGV[2] {
        file[$2]=$3
        deps[$3]=$5
        next
    }
    $1=="D" {defined[$2,$3]=1}
    $1=="I" {path[++n]=$2; name[n]=$3; bind[n]=$4}
    function visit(p,    i,k,list,lib) {
        k=split(deps[p],list,",")
        for (i=1;i<=k;i++) {
            lib=list[i]
            if (lib=="" || lib=="-" || seen[lib]) continue
            seen[lib]=1
            visit(file[lib])
        }
    }
    END {
        for (i=1;i<=n;i++) {
            if (path[i]!=prev) {
                delete seen
                visit(path[i])
                prev=path[i]
            }
            count=0; result="-"
            for (lib in seen) if ((file[lib],name[i]) in defined) {
                count++
                result=lib
            }
            # The pinned sample has at most one provider per import.
            if (count>1) exit 1
            print path[i],name[i],bind[i],count,result
        }
    }
' "$direct" "$libs" - | sort
