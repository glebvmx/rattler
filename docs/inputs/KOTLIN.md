# Notices inside rules_kotlin 1.9.6

The [outer archive scan](NOTICES.md#what-remains-to-review) found no
root license file in this release. On 1 January 2027 UTC the second
maintainer host inspected all seven JARs inside the [pinned module](artifacts.tsv).
Three JARs contained **11 candidate notice files with eight distinct SHA-256 values**.

| JAR basename | ZIP entries | Notice candidates |
| --- | ---: | ---: |
| compiler.jar | 8 | 0 |
| jdeps-gen.jar | 1,810 | 0 |
| jdeps_merger_worker.jar | 5,095 | 2 |
| kotlin_worker.jar | 5,095 | 2 |
| skip-code-gen.jar | 1,033 | 0 |
| empty.jar | 0 | 0 |
| jarjar.jar | 2,599 | 7 |

Both worker JARs contain identical pairs of `META-INF/LICENSE` and
`META-INF/LICENSE.txt` files. The former also matches the corresponding
file in `jarjar.jar`. The latter differs there. Preserve each occurrence
when tracing attribution. The [inventory](jar-notices.tsv) records the
outer member path, JAR SHA-256, inner member path, uncompressed size in
bytes and inner SHA-256. Its 11 rows have no header.

## Repeat offline

Obtain the reviewed rules_kotlin 1.9.6 tarball using the
[public cache procedure](PUBLIC.md#verify-the-rattle-only-bazel-cache).
Export `ARCHIVE` as the absolute path to the pinned bytes. With writers
stopped, run the following in a private, isolated Linux environment
without networking. Use Bash, GNU tar, gzip, GNU coreutils, grep, awk
and Info-ZIP UnZip 6.00. Use clean tool settings with `UNZIP` and
`UNZIPOPT` unset. The selected paths have no newlines or glob characters.

```bash
set -euo pipefail
export LC_ALL=C
pin=3b772976fec7bdcda1d84b9d39b176589424c047eb2175bed09aac630e50af43
echo "$pin  $ARCHIVE" | sha256sum --strict -c - >&2
work=$(mktemp -d)
cd "$work"
tar -tzf "$ARCHIVE" | grep -E '\.jar$' | sort > jars
test "$(wc -l < jars)" -eq 7
while IFS= read -r jar; do
    tar -xOzf "$ARCHIVE" -- "$jar" > input.jar
    hash=$(sha256sum input.jar | cut -c1-64)
    if [[ $jar == third_party/empty.jar ]]; then
        test "$hash" = 8739c76e681f900923b900c9df0ef75cf421d39cabb54650c4b9ad19b6a76d85
        continue
    fi
    unzip -Z1 input.jar > names
    sort names | uniq -d > duplicates
    test ! -s duplicates
    awk 'tolower($0) ~ /licen[sc]e|notice|copyright|copying|authors|third[-_ ]?party|patents|contributors/ &&
         $0 !~ /\/$|\.class$/' names | sort > selected
    while IFS= read -r member; do
        unzip -p input.jar "$member" > payload
        printf '%s\t%s\t%s\t%s\t%s\n' "$jar" "$hash" "$member" \
            "$(wc -c < payload)" "$(sha256sum payload | cut -c1-64)"
    done < selected
done < jars
```

Save the script outside the checkout. From the checkout root, run
`bash "$SCRIPT" > "$RESULT"` with an absolute script path and a new
output file outside the checkout. Require exit 0 before comparing with
`cmp "$RESULT" docs/inputs/jar-notices.tsv`. The expected result SHA-256
is `04a9ea7b6b725eb9290acf6a28c9e872e62f3888912e6a9b155f1ec020ecb716`.

## Checks and limits

A separate Python standard-library pass read the 108 tar members with
`tarfile`, checked for duplicate names and verified the ZIP entries with
`zipfile` and `testzip()`. It confirmed the 22-byte empty ZIP skipped by
digest above. Both readers agreed on all 11 paths, sizes and digests.
The filename search also matched seven compiled classes, including
`License.class` and two sets of three classes under `com/google/thirdparty/`.
The table excludes those classes.

A substituted outer file failed its checksum before producing any rows.
Dropping the final row from a copy of the result caused `cmp` to exit 1.

The selection covers matching filenames one JAR level deep. It does not
identify all embedded components or cover every source header. The
nested notices cannot establish the terms for the whole module.
The root license gap and the [redistribution review](../../ROADMAP.md#public-independent-verification)
remain open. No JAR was executed or redistributed.
