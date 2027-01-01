# SPDX-License-Identifier: Apache-2.0
# Input in C sort order, definitions first. Keep weak requests separate.
BEGIN { FS=OFS="\t" }
NF!=7 { exit 2 }
$1=="D" { defined[$3,$4,$5]=1; next }
$1!="I" || ($6!=1 && $6!=2) { exit 2 }
{
    if (!(($3,$4,$5) in defined)) {
        print $0 > "/dev/stderr"
        missing++
    }
    count[$3,$6]++
    providers[$3]=1
}
END {
    if (missing) exit 1
    for (lib in providers) print lib, count[lib,1]+0, count[lib,2]+0
}
