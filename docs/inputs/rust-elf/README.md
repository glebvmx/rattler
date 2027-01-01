# Native dependencies of the pinned Rust nightly

On 1 January 2027 UTC the [second host](../PUBLIC.md#second-host-recovery)
compared the two Rust archive groups independently. **One direct
dependency had no ELF candidate in the comparison.** The musl shared
standard library `libstd-4808d99298083ff7.so` requests `libc.so`.
The original 170-package tree contains one regular file with that
basename. It is a GNU ld script. The separate `libc.so.6` entry
does not match the requested name.

| Group | ELF paths | Direct requests | Bundled | Debian names matched | Unmatched |
| --- | ---: | ---: | ---: | ---: | ---: |
| rust-bazel | 33 | 175 | 23 | 152 | 0 |
| rust-installer | 28 | 97 | 9 | 87 | 1 |

The last three columns count entries, including repeated names.
The comparison reuses eight distinct Debian library names verified
in the [Bazel check](../bazel-elf/README.md). Both groups supply
LLVM and the Rust compiler driver. The Bazel group has two copies
of the requested LLVM library with identical SHA-256, one in
`llvm-tools` and one in `rustc`. Neither copy contributes to the
installer group's matches.

Of the 61 paths, 52 are dynamic objects and nine are relocatable
objects from the musl target. There are 44 interpreter requests,
counted separately from direct dependencies. All 18 installer ELF
members outside the musl archive have the same member path and
digest in the Bazel group.

This is a maintainer's static comparison. Name matches do not
establish ABI compatibility, runtime search order or installed layout.
In particular the Debian name match for `libgcc_s.so.1` does not
verify musl compatibility. The results leave open whether a build
selects the musl shared library at all. They say nothing about
success or failure of static linking. No Rust installer, compiler,
target program, loader or `ldd` ran.

## Repeat the comparison

Use a clean public checkout and the [artifact table](../artifacts.tsv).
Select the six `rust-bazel` and six `rust-installer` files dated
2026-08-15. Store each original compressed file under its lowercase
SHA-256 in a read-only directory. The [channel checks](../NOTICES.md#tool-distributions)
describe the earlier verification. Other dates and cache observations
are outside this comparison.

Set `REVIEW` and `ARCHIVES` to the absolute paths of the checkout and
the archive directory. Start in a new private directory outside both
inputs, unprivileged on Linux x86-64 with networking disabled. Use Bash,
Go 1.27.5, gzip and xz in `/usr/bin`, mawk, GNU coreutils and cmp.
The second host used `unshare -Un --map-current-user` for isolation.

```bash
set -euo pipefail
umask 077
export LC_ALL=C GOENV=off GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
inputs="$REVIEW/docs/inputs"
check="$inputs/rust-elf"
go run "$check/main.go" "$inputs/artifacts.tsv" "$ARCHIVES" > objects.tsv
cmp "$check/objects.tsv" objects.tsv
(cd "$inputs/bazel-elf" &&
    echo '1ac21ace91376ea69f58f5426a5c70fb90ce756a70370850bee9d71a6e5e28a2  providers.tsv' |
    sha256sum --strict -c -)
mawk -f "$check/providers.awk" "$inputs/bazel-elf/providers.tsv" objects.tsv |
    sort > providers.tsv
cmp "$check/providers.tsv" providers.tsv
```

The [Go reader](main.go) checks the table digest and verifies each
compressed archive before passing its bytes to the decompressor.
It reads regular tar members in memory without installing anything.
It parses little-endian x86-64 ELF objects and skips nested content
such as members of static archives. It checks each interpreter request
against `/lib64/ld-linux-x86-64.so.2`.

The sorted [object table](objects.tsv) records the group, archive
filename, member path, member SHA-256, ELF type, interpreter, SONAME,
RPATH, RUNPATH and comma-separated direct dependencies in declaration
order. A dash denotes absence.

The [matcher](providers.awk) looks for a dynamic object in the same
group whose basename and SONAME both equal the requested name. For
remaining names it consults only the Debian paths from the earlier
[Bazel provider table](../bazel-elf/providers.tsv). The sorted
[provider table](providers.tsv) records the group, requested name,
entry count, source, number of matching bundled paths and number of
distinct digests among those paths. Both tables use tabs and LF endings
without headers.

## Check the unmatched name

Use the trusted, stable [Debian extraction](../ROOT.md#repeat-the-extraction).
Set `MANIFESTS` to the directory containing the original package
manifests and `PACKAGES` to the extracted tree. Run offline.

```bash
set -euo pipefail
export LC_ALL=C
(cd "$MANIFESTS" && sha256sum --strict -c - <<'PINS'
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  packages.files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  packages.links
PINS
)
mawk '/\/libc\.so$/{print}' "$MANIFESTS/packages.files"
mawk '$1 ~ /\/libc\.so$/{print}' "$MANIFESTS/packages.links"
(cd "$PACKAGES" &&
    echo 'fe2a4ce2930fc6b3966aa987fae808375446c8d3823b8c21792e991aad9c75df  ./usr/lib/x86_64-linux-gnu/libc.so' |
    sha256sum --strict -c - &&
    head -n 1 ./usr/lib/x86_64-linux-gnu/libc.so)
```

Expect one regular file, no link named `libc.so` and the first line
`/* GNU ld script`. This check concerns the package inventory only.

## Cross-check and controls

The reader and matcher succeeded. A separate pass used Python 3.13.5
tarfile on verified bytes, passed each regular ELF member to GNU
readelf 2.44 through an anonymous memory file and read the ELF header,
program headers and dynamic entries with `-W -h -l -d`. Its sorted
object rows matched Go byte for byte. The readelf pass covered only
the object table.

| Table | SHA-256 |
| --- | --- |
| `objects.tsv` | `5c6c0a21a523779cfc1c78b31feeb57af3ed8b0e682440d382480c528915a01a` |
| `providers.tsv` | `280d1921cf7587644952272421e97c67bf3ed2065e2fc7283eb03ad46607bca6` |

Replacing either the artifact table or the first Bazel Cargo archive
with just its first 32 bytes made the reader exit 1 on the digest
check with empty stdout. A separate control removed the installer
LLVM definition row from a copy of the object table before matching.
All three remaining installer requests for LLVM became unmatched.
The 17 Bazel requests still matched two bundled paths with one digest.
