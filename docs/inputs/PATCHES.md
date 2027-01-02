# Replaying the seven registry patches

On 1 January 2027 UTC the [second host](PUBLIC.md#second-host-recovery)
compared the root `MODULE.bazel` in each of seven upstream release archives
with the corresponding file pinned in the [Rattle lock](../../rattle/MODULE.bazel.lock).
**All seven matched byte for byte after patching.** All seven originals
differed. Comparing the files with `diff -U0` showed one version edit per
module. GNU patch reported no offsets.

| Module | Original version field | Registry version |
| --- | --- | --- |
| apple_support | absent | 2.5.2 |
| bazel_features | 0.0.0 | 1.50.0 |
| rules_cc | 0.0.0 | 0.2.18 |
| rules_kotlin | 1.9.0 | 1.9.6 |
| rules_python | 0.0.0 | 1.7.0 |
| rules_shell | 0.0.0 | 0.8.0 |
| rules_swift | 0 | 3.1.2 |

The [result rows](registry-patches.tsv) give the module, registry version,
exact archive member and SHA-256 before and after the patch, in that order.
The TSV has no header. Its SHA-256 is
`a5cafcb0411ed0e987c118814cdc4d987b620bb7906e897d0e562e3b915746b0`.

## Repeat offline

Use the [public cache procedure](PUBLIC.md#verify-the-rattle-only-bazel-cache).
Start from the root of an independently reviewed checkout. Export
`OBJECTS="$CACHE/repos/content_addressable/sha256"` using an absolute path.
Stop cache writers. Work offline as an unprivileged user in an isolated
environment with Bash, GNU tar, gzip, awk, GNU coreutils, GNU diffutils,
jq, OpenSSL and GNU patch. The run used jq 1.7, OpenSSL 3.5.10, tar 1.35
and patch 2.8. The input checkout was
`181316243ae9239f2566fa8cb211d3371bd1528a`.

For each [patch row](artifacts.tsv), check the archive and patch digests
against both the table and the locked registry source record. The lock
also pins the expected module independently of the archive. Select only
the root member using the recorded prefix. Two archives use a leading
`./`. Nested examples are outside this check.

Save this block as a script outside the checkout.

```bash
set -euo pipefail
export LC_ALL=C
lock=$PWD/rattle/MODULE.bazel.lock
table=$PWD/docs/inputs/artifacts.tsv
work=$(mktemp -d)
printf 'Reports in %s\n' "$work" >&2
cd "$work"
object() {
    [[ $1 =~ ^[0-9a-f]{64}$ ]] || return 1
    local path="$OBJECTS/$1/file"
    echo "$1  $path" | sha256sum --strict --quiet -c - || return 1
    printf '%s\n' "$path"
}
registry() {
    local hash
    hash=$(jq -er --arg k "$root/$1" '.registryFileHashes[$k]' "$lock") || return 1
    object "$hash"
}
sri() {
    printf 'sha256-'
    openssl dgst -sha256 -binary "$1" | base64 -w0
}
awk -F '\t' '$1=="patch"' "$table" > patches
test "$(wc -l < patches)" -eq 7
while IFS=$'\t' read -r kind name version digest url terms; do
    root="https://bcr.bazel.build/modules/$name/$version"
    src=$(registry source.json)
    expected=$(registry MODULE.bazel)
    diff=$(object "$digest")
    archive=$(object "$(awk -F '\t' -v n="$name" -v v="$version" \
        '$1=="module" && $2==n && $3==v {print $4}' "$table")")
    key=module_dot_bazel_version.patch
    test "$url" = "$root/patches/$key"
    a=$(sri "$archive")
    p=$(sri "$diff")
    jq -e --arg a "$a" --arg p "$p" --arg k "$key" \
        '.integrity==$a and .patch_strip==1 and .patches=={($k):$p}' "$src" >/dev/null
    prefix=$(jq -r '.strip_prefix // ""' "$src")
    member=${prefix:+$prefix/}MODULE.bazel
    case "$name" in apple_support|rules_swift) member=./MODULE.bazel ;; esac
    mkdir "$name"
    tar -xOf "$archive" -- "$member" > "$name/original"
    (
        cd "$name"
        cp original MODULE.bazel
        patch --batch --forward --fuzz=0 -p1 MODULE.bazel < "$diff" > patch.log
        cmp MODULE.bazel "$expected"
        if cmp -s original "$expected"; then exit 1; else test "$?" -eq 1; fi
        printf '%s\t%s\t%s\t' "$name" "$version" "$member"
        sha256sum original MODULE.bazel | cut -c1-64 | paste -sd $'\t'
    )
done < patches
```

Run `bash "$SCRIPT" > "$RESULT"` with absolute paths to the script and a
new output file outside the checkout. Require exit 0, then run
`cmp "$RESULT" docs/inputs/registry-patches.tsv`. Inspect each module's
`patch.log` and run `diff -U0 original MODULE.bazel` in that module's
temporary directory. Expect exit 1 from each diff and the edits above.

For a negative control the host substituted a file containing
`wrong bytes` and a newline for the first patch in a separate cache view.
The script exited 1 on a checksum mismatch before emitting any rows.

This comparison checks a single file per release. It does not execute
Bazel, evaluate the modules, authenticate their publishers or establish
redistribution rights. The [notice review](NOTICES.md#what-remains-to-review)
remains open, including the missing root license file for rules_kotlin.
