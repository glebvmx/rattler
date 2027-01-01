# SPDX-License-Identifier: Apache-2.0
# Match within each Rust group first. Reuse only the Debian rows of the
# earlier provider table, not its embedded JDK candidates.
BEGIN {FS=OFS="\t"}
NR==FNR {
    if ($3 ~ /^\//) deb[$1]=$3
    next
}
{
    n=split($3,part,"/")
    if ($5=="DYN" && $7==part[n]) {
        copies[$1,$7]++
        if (!(($1,$7,$4) in seen)) {
            seen[$1,$7,$4]=1
            distinct[$1,$7]++
        }
    }
    if ($10=="-") next
    n=split($10,lib,",")
    for (i=1;i<=n;i++) requests[$1,lib[i]]++
}
END {
    for (key in requests) {
        split(key,k,SUBSEP)
        name=k[2]
        source="unmatched"
        if (copies[key]) source="bundled"
        else if (name in deb) source=deb[name]
        print k[1],name,requests[key],source,copies[key]+0,distinct[key]+0
    }
}
