# Native dependencies of Bazel 9.3.1 on Linux x86-64

On 1 January 2027 UTC a maintainer inspected the [pinned Bazel download](../artifacts.tsv)
on the [second host](../PUBLIC.md#second-host-recovery). **The embedded JDK
and the 170 Debian packages together supplied name matches for all 13
direct library names.** This is a static comparison. It leaves actual
library selection and the ability to run a build offline open.

The launcher is both an ELF file and a ZIP archive. Of 436 outer ZIP
members, 29 started with the ELF magic bytes. These included 22 under
`embedded_tools/jdk/` and seven other native helpers or libraries.
Including the launcher gives 30 objects with 100 `DT_NEEDED` entries.

| Candidate source | Distinct names | Entries |
| --- | ---: | ---: |
| Embedded JDK | 4 | 20 |
| Debian package tree | 9 | 80 |

The launcher itself requests seven libraries, all in the package
tree. Across all 30 objects, six package names occur in the earlier
[Debian library inventory](../elf-transitive.tsv). The other three,
`libdl.so.2`, `libpthread.so.0` and `librt.so.1`, are also present in
the original extraction. Eleven objects request the interpreter
`/lib64/ld-linux-x86-64.so.2`. Those requests are counted separately
from the two direct dependencies on the loader.

## Why the lookup question remains open

The embedded names are `libjava.so`, `libjli.so`, `libjvm.so` and
`libnet.so`. For example, `bin/java` within the JDK asks for
`libjli.so`. Its `DT_RPATH` includes `$ORIGIN/../lib`, which contains
the candidate. In contrast, all nine objects that request `libjvm.so`
are in the JDK's `lib` directory and specify only `$ORIGIN`. The
candidate is in `lib/server`. Their own paths do not explain how the
process finds it. None of the 30 objects has `DT_RUNPATH`.

The check does not simulate the launcher, previously loaded libraries,
runtime search order, symbol resolution, indirect dependencies or
dynamic loading. It does not inspect nested archive members. No Bazel,
Java, embedded helper, extracted library, loader or `ldd` was invoked.
External reproduction remains open.

## Repeat the comparison

Use a clean public checkout and the stable, trusted, unmounted
[package extraction and verified manifests](../ROOT.md#repeat-the-extraction).
Set absolute paths for the checkout (`REVIEW`), the downloaded launcher
(`BAZEL`), the package directory (`PACKAGES`) and its `packages.files`
manifest (`MANIFEST`). Start in a new private directory outside the
inputs. Use an unprivileged Linux account, Bash, Go 1.27.5, util-linux
and cmp. The second host used an isolated network namespace.

```bash
set -euo pipefail
umask 077
export LC_ALL=C GOENV=off GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
check="$REVIEW/docs/inputs/bazel-elf"
unshare -Un --map-current-user go run "$check/main.go" \
    "$BAZEL" "$PACKAGES" "$MANIFEST" > objects.tsv
cmp "$check/objects.tsv" objects.tsv
cmp "$check/providers.tsv" providers.tsv
```

The [reader](main.go) verifies the launcher and manifest SHA-256
before parsing. It reads the ZIP in memory and checks for little-endian
x86-64 ELF objects. For each requested name, it looks first for an
embedded member whose basename and `DT_SONAME` both match. Multiple
matches for a requested name stop the check. The two copies of
`libjsig.so` are never requested by name in this set.

For remaining names the reader looks in `/usr/lib/x86_64-linux-gnu`
inside the extraction, allowing one same-directory link. It checks
the candidate bytes against the manifest, requires an ELF shared
object with the requested `DT_SONAME` and verifies the two interpreter
links. This order classifies candidates for the report.

Both tables are sorted, tab-separated, headerless and LF-terminated.

- [Objects](objects.tsv) gives the path, interpreter, SONAME, RPATH,
  RUNPATH and comma-separated direct dependencies in declaration
  order. A dash means absent. The outer launcher is called `bazel`.
- [Providers](providers.tsv) gives the requested name, entry count,
  candidate path and SHA-256. Absolute paths are relative to the
  package root. Other paths identify ZIP members.

## Cross-check and controls

The Go reader and both comparisons succeeded. A separate check read
the pinned bytes with Python's ZIP reader and passed the launcher
and each ELF member to GNU readelf 2.44 via anonymous in-memory files.
It used `readelf -W -l -d`, extracted the interpreter and four dynamic
tags above and sorted the same six fields in the C locale. The object
tables matched byte for byte. This cross-check covers the object table
only.

| Output | SHA-256 |
| --- | --- |
| `objects.tsv` | `60324862a8cfeb47aa5cc7298df30def329ecadb5ccac1fd26030f8b826d869b` |
| `providers.tsv` | `1ac21ace91376ea69f58f5426a5c70fb90ce756a70370850bee9d71a6e5e28a2` |

Four negative controls used separate test inputs. Each returned 1
with empty stdout and no provider table. The first two supplied only
the first 128 bytes of Bazel or the first three lines of the manifest.
A test root redirected the second loader link to `libc.so.6`. A
separate fixture with the nine package candidates and their links
replaced the bytes of `librt.so.1` with the literal string `invalid`.
The reader rejected the two digest mismatches, the loader link and
the changed library at their respective checks.
