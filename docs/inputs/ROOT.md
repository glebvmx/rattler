# What the Debian archives supply

On 1 January 2027 UTC a maintainer unpacked the [170 pinned archives](debian.tsv)
into an empty directory on the [second host](PUBLIC.md#second-host-recovery).
The archives came from the earlier signed-index acquisition. The fresh
offline comparison used Debian 13.8 amd64 and dpkg-deb 1.22.22.

Every package path matched the unmounted test root. **52 additional paths**
came from outside the extracted tree. Only the package column can be
reproduced from the public archives alone.

| Entry | Packages | Test root | Extra |
| --- | ---: | ---: | ---: |
| Regular files | 11,698 | 11,730 | 32 |
| Symbolic links | 1,824 | 1,832 | 8 |
| Directories below the root | 1,426 | 1,438 | 12 |
| Total | 14,948 | 15,000 | 52 |

## Repeat the extraction

Use a new, private, empty working directory on an isolated Linux machine,
Bash 5, GNU coreutils, GNU findutils and dpkg-deb. Run unprivileged with
networking disabled. Set `INVENTORY` to the absolute path of
[debian.tsv at the reviewed revision](https://github.com/glebvmx/rattler/blob/01c26ffc95c8e859de8c1512c9562be47906df1e/docs/inputs/debian.tsv)
and `DEBS` to a read-only directory containing the 170 authenticated
[Debian downloads](PUBLIC.md#signed-packages-and-offline-environment).
Use ordinary archive names without backslashes or newlines. The inventory
SHA-256 was `b5f5fdbfddd3a80a7606ae93f8d60639f60b94632b6f7f8a654f7a717b310358`.

The commands compare the complete digest list before extraction, then
unpack in inventory order. No package scripts run. The recorded invocation
used `unshare -Un --map-current-user` to retain a nonzero user ID.

```bash
set -euo pipefail
export LC_ALL=C
umask 022
test "$(id -u)" -ne 0
mkdir packages
sha256sum "$DEBS"/*.deb > archives
awk -F '\t' 'NR > 1 {print $7}' "$INVENTORY" > pins
test "$(wc -l < pins)" -eq 170
test "$(sort -u pins | wc -l)" -eq 170
cut -c1-64 archives | sort > actual
sort pins | cmp - actual
declare -A files
while IFS= read -r line; do
    files[${line:0:64}]=${line:66}
done < archives
while IFS= read -r pin; do
    dpkg-deb -x "${files[$pin]}" packages
done < pins

inventory() (
    out=$PWD
    cd "$1"
    find . -type f -print0 | sort -z | xargs -0 -r sha256sum > "$out/$1.files"
    find . -type l -printf '%p -> %l\n' | sort > "$out/$1.links"
    find . -mindepth 1 -printf '%p\t%y\t%m\n' | sort > "$out/$1.modes"
)
inventory packages
wc -l packages.{files,links,modes}
sha256sum packages.{files,links,modes}
```

Check the three manifests against these SHA-256 values before continuing.

```text
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  packages.files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  packages.links
7c12f4ba26952e1af68a7183f1289b0eae91ffc55b3d69cea11b20908a54e22f  packages.modes
```

## Compare a prepared root

Continue in the same shell with a stable, unmounted comparison directory
named `base` alongside `packages`. A local root may contain private data.
Keep its manifests local. The line format assumes the simple paths and
link targets in this set, without tabs or newlines.

```bash
inventory base
for part in files links modes; do
    sort "packages.$part" > expected
    sort "base.$part" > observed
    comm -23 expected observed > "missing.$part"
    comm -13 expected observed > "added.$part"
    wc -l "missing.$part" "added.$part"
    test ! -s "missing.$part"
done
```

The three missing counts were zero. The check compares file bytes by
SHA-256, literal link targets and every path's type and permission bits.
A changed entry leaves the expected row missing. The modes list includes
files and links, so its 52 additions already include the other two counts.
Inspect the additions separately.

As negative controls, remove the first **package** row from a copy of the
corresponding base manifest, one manifest at a time. Each comparison
exited 1 and reported precisely the removed row. Removing only the extra
`./dev/null` file row instead left the check successful and reduced the
file additions to 31. This is a containment check. It cannot certify a
clean root. Setup attempts with a mapped UID of zero and then unset input
paths stopped before extraction. The comparison uses an absolute output
directory so a symlink to a root cannot redirect the reports to its parent.

## What the test host added

- Four empty device mount points under `/dev` for `null`, `zero`, `random`
  and `urandom`. The `fd` link points to `/proc/self/fd`. The `stdin`,
  `stdout` and `stderr` links point to entries 0, 1 and 2 there.
- Three local files under `/etc` for `passwd`, `group` and `hosts`.
- Four links under `/usr/bin`. The targets of `awk`, `c++`, `cc` and `sh`
  are `mawk`, `g++`, `gcc` and `bash`, respectively.
- Seven directories comprising `/work`, `/root/.cargo`, `/opt` and its
  `bin`, `go`, `rust` and `vendor` subdirectories. The three extra files
  here were `/root/.cargo/config.toml`, a copy of the [build input hashes](../../ci/build-inputs.sha256) in `/opt/build-inputs.sha256`
  and the [native tool hashes](native-tools.tsv) in `/opt/native.sha256`.
- Five Python 3.13 cache directories with 22 bytecode files. The retained
  list of file hashes covered 11,708 files. All matched. The 22 bytecode
  paths appeared in the type and mode record but had no historical
  content hashes. Their presence does not establish a build dependency.

The [earlier checks](PUBLIC.md#signed-packages-and-offline-environment)
used a separate network namespace with loopback, the host kernel, a proc
mount and four host device binds. The launcher bound the four tool and
vendor directories read-only, mounted a writable work tree and used
tmpfs for `/tmp` (8 GiB) and `/root` (4 GiB). The home mount hid the
on-disk Cargo config. The launcher supplied a fresh copy pointing to
`/opt/vendor`.

The comparison excludes ownership, timestamps, hard-link relationships,
extended attributes and runtime mount contents. It neither configures a
bootable system nor determines the minimum inputs for a compiler build.
It ran no bootstrap, proof or consumer suite. Independent replication
remains open.

## Which native tools need local links?

On 1 January 2027 UTC a maintainer tested a fresh copy of the retained
package tree on the second host. The three extraction manifests above
and the [native tool inventory](native-tools.tsv) matched before the test.
No account files, toolchain mounts, home configuration, Python bytecode
from the prepared root or host device binds were added.

| Links added under `/usr/bin` | Matching binaries that returned version information | Other results |
| --- | ---: | --- |
| None | 9 of 11 | Missing `awk` and `cc` |
| `awk → mawk`, `cc → bash` | 10 of 11 | The digest check rejected the misdirected `cc` before invocation |
| `awk → mawk`, `cc → gcc` | 11 of 11 | All matched |

The last row needed only two extra paths. The inventory also checks
`gcc` under its own name. Both `cc` and `gcc` resolve to the same bytes.
For a separate smoke test the host then added `sh → bash` and `c++ → g++`.
Inside `/bin/sh`, both compiler drivers reported `x86_64-linux-gnu` for
`-dumpmachine` and awk evaluated 41 + 1 as 42. The inventory has no
separate pin for `sh` or `c++`.

### Repeat the native tool check

Use a trusted, stable extraction from [the steps above](#repeat-the-extraction)
and a fresh private working directory. Run the [script](native-root.sh)
as a non-root user on isolated Linux amd64. Set `REVIEW` to the absolute
checkout path and `PACKAGES` to the absolute extracted package path.
The host needs Bash, GNU coreutils, findutils, awk, util-linux, unprivileged
user namespaces and GNU chroot at `/usr/sbin/chroot`. Use a filesystem
that permits execution and has room for a complete copy.

```bash
set -euo pipefail
bash "$REVIEW/docs/inputs/native-root.sh" "$PACKAGES" > output.log 2>&1
sha256sum output.log bare.tsv redirected.tsv linked.tsv
```

The script copies the tree, checks the manifests and changes links only
in the copy. Each invocation uses a private user, mount and network
namespace with a read-only bind mount, an empty environment apart from
`PATH` and `LC_ALL` supplied to the launcher, and no mounted procfs.
The host kernel, isolation tools and extraction trust chain remain inputs.
The script keeps version output in separate `*.versions` files. The
observed exit code was zero and the last line was `PASS`.
A control set `CDPATH` to a second directory containing another `probe`
and a sentinel `files` report. The sentinel stayed unchanged. No `links`
or `modes` report appeared there. All four output hashes matched.

```text
d538e5e332ddf857ef4613ee865d267b4eda0f1a19af71515637d1b2e4bbab8d  output.log
84615809daa92832f41195b501b3eca2a36f4a04cda0abb37f97c296f9643590  bare.tsv
6b87136319d30863e24401b56deaaa6e120f626650e6ab2e35c0ea2d97cbec2f  redirected.tsv
c7b9b93c7bbf74340cee360581ec3c411c734e65cfaf4b8ff863025c219bd2c5  linked.tsv
```

This checks command lookup, executable bytes and startup for these
arguments. It leaves compilation, linking, other runtime dependencies,
proofs and independent third-party reproduction open.

## Script interpreter paths

On 1 January 2027 UTC a maintainer checked the first lines of regular
files with any execute bit in the retained package tree on the second
host. Of 487 such paths, 180 started with `#!`. In the tree from the
archives alone, **104 of 180** had an executable file at the requested
interpreter path. In the copy with the four local links above, **all
180** did. The scripts themselves were never invoked.

| First path after `#!` | Scripts | Package tree | Copy with four links |
| --- | ---: | --- | --- |
| `/bin/sh` | 75 | Missing | `/usr/bin/bash` |
| `/usr/bin/awk` | 1 | Missing | `/usr/bin/mawk` |
| `/bin/bash` | 3 | `/usr/bin/bash` | Same |
| `/usr/bin/env` | 1 | `/usr/bin/env` | Same |
| `/usr/bin/make` | 1 | `/usr/bin/make` | Same |
| `/usr/bin/mawk` | 8 | `/usr/bin/mawk` | Same |
| `/usr/bin/perl` | 69 | `/usr/bin/perl` | Same |
| `/usr/bin/perl5.40-x86_64-linux-gnu` | 1 | `/usr/bin/perl5.40-x86_64-linux-gnu` | Same |
| `/usr/bin/python3` | 3 | `/usr/bin/python3.13` | Same |
| `/usr/bin/python3.13` | 18 | `/usr/bin/python3.13` | Same |

The package tree already has `/bin → usr/bin`. Adding `sh → bash`
there covers the 75 shell paths. The only `/usr/bin/awk` request
was the example `/usr/share/doc/mawk/examples/decl.awk`. No first line
requested `cc` or `c++`. The sole `env` line belonged to `/usr/bin/routel`.
With `PATH=/usr/bin:/bin`, Bash found its requested `python3` at
`/usr/bin/python3.13` after following the link in each root.

### Repeat the path comparison

Use the [native check prerequisites](#repeat-the-native-tool-check)
and host sed and mawk with `nextfile` support (tested with mawk 1.3.4
20250131). In a new private directory, set `REVIEW` to the reviewed
checkout, `PACKAGES` to the stable original extraction and `LINKED`
to the retained `probe` from the native check. Use absolute paths to
trusted trees outside the working directory. To prepare the second tree
from scratch, copy the extraction with `cp -a` to a new path and add only
the four relative links under `usr/bin` listed above. Keep both trees
stationary and unmounted. Run offline as an unprivileged user.

```bash
set -euo pipefail
bash "$REVIEW/docs/inputs/script-interpreters.sh" "$PACKAGES" "$LINKED"
cd ./interpreter-report
sha256sum scripts.tsv bare.tsv linked.tsv
```

The [check](script-interpreters.sh) verifies the three original manifests,
identical regular file contents and the exact four added links and their
modes. It records one row per matching path, including the complete first
line. A separate byte scan of up to 256 bytes per executable file matched
all 180 rows, including their line endings. The check groups these pinned
lines by their first interpreter token after optional spaces or tabs.
It runs Bash and readlink in each read-only chroot with separate user,
mount and network namespaces. The two reports give the count, requested
path and resolved target or `missing`. Passing the bare tree twice as a
negative control exited 1 before either lookup report was created.

```text
f37bc8df8ea64fe3f05a1521b2afc2e411d9d477b58118a0f88dbb387947a492  scripts.tsv
212cfd0368b5b3032c0da88a5b96df390d41c4357a1b63f4e8c42e02ee36df57  bare.tsv
753d0ae3d404e0d2b16a6cddc913eea4e175d06b7ef43504fc179002e7cc4058  linked.tsv
```

This comparison counts paths, including examples, regardless of whether
a build uses them. It excludes symlink entries from the input count.
It tests file type and execute access as namespace root. Shell semantics,
interpreter arguments, library loading, script dependencies and build
requirements remain untested.

## ELF interpreter paths

On 1 January 2027 UTC a maintainer checked the remaining **307 paths**
on the second host. The [script inventory](#script-interpreter-paths)
accounts for 180 of the 487 regular files with an execute bit. The
other 307 were all little-endian ELF64 files. Counts are by path,
including separate names for the same bytes.

**303** requested `/lib64/ld-linux-x86-64.so.2` in a `PT_INTERP` program
header. The original extraction supplied both links and the final
executable file. This path requires none of the four local command links.

| Package path | Recorded target or SHA-256 |
| --- | --- |
| `/lib64` | `usr/lib64` |
| `/usr/lib64/ld-linux-x86-64.so.2` | `../lib/x86_64-linux-gnu/ld-linux-x86-64.so.2` |
| `/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2` | `b2df024c2ba0a5885e975534a53531a4af5294a1427deb5518ceea2280e8fdd5` |

**Four** had no `PT_INTERP` header. The report marks them `none`.

- `/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2`
- `/usr/libexec/coreutils/libstdbuf.so`
- `/usr/libexec/gcc/x86_64-linux-gnu/14/liblto_plugin.so`
- `/usr/sbin/ldconfig`

Absence of this header alone does not establish static linking, lack of
library dependencies or suitability as a standalone command.

### Repeat the ELF check

Use the stable, trusted, unmounted extraction and the retained
`interpreter-report` directory from the [path comparison](#repeat-the-path-comparison).
Set `REVIEW`, `PACKAGES` and `REPORT` to the absolute paths of the
reviewed checkout, original package tree and report directory.
Use a fresh private working directory outside those inputs. The host
needs Bash, GNU coreutils, findutils, mawk, util-linux and GNU readelf
(tested with Debian binutils 2.44). Run offline as a non-root user.

```bash
set -euo pipefail
/usr/bin/unshare -Un --map-current-user /usr/bin/env -i /bin/bash "$REVIEW/docs/inputs/elf-loaders.sh" "$PACKAGES" "$REPORT"
sha256sum elf-report/loaders.tsv
```

The [check](elf-loaders.sh) verifies the four report pins, compares
the current modes and link targets, then removes the known script paths
from the executable list. It checks all 307 selected file hashes against
the pinned file inventory before inspecting program headers. It resolves
the two relative links inside the extraction and checks that the final
target is a regular file with execute access. It never invokes the
extracted programs, their loader or `ldd`.

The report records one relative path beginning with `./`, a tab, the
requested interpreter or `none`, and LF, in C path order. Its SHA-256
was `bb8eab23e4496bf7cb96364a17da7f67c4803831ac39e7488143fa097912d07e`.
A separate byte-level check on the same host used the ELF64 program
header offset, entry size and count. It read each type 3 segment by
file offset and size and required a single NUL at the end. Its report
matched the readelf output byte for byte.

In a disposable copy, redirecting the second link to
`../lib/x86_64-linux-gnu/libc.so.6` failed the link comparison. Restoring
the link and appending one byte to the loader failed the file hash
check. Both controls exited 1 before producing `loaders.tsv`.
The script sets `PATH=/usr/bin:/bin` before its first external command.
With an inherited `PATH=bin:/usr/bin:/bin`, a decoy `bin/realpath` in
the working directory stayed unused and the report remained identical.

The result covers loader paths in this extraction. It leaves shared
library lookup, symbol versions, runtime mounts, execution and external
reproduction open.

## Direct ELF dependencies

On 1 January 2027 UTC the second host inspected the dynamic entries of
the [307 previously selected paths](#elf-interpreter-paths). **305 paths**
declared 614 direct `DT_NEEDED` entries covering **53 distinct names**.
The bare package tree supplied a matching candidate for each name under
`/usr/lib/x86_64-linux-gnu`. The check used that single directory as
a fixed search location for the comparison. Actual runtime selection
remains open.

| Observation | Result |
| --- | --- |
| No `DT_NEEDED` entries | The loader itself and `/usr/sbin/ldconfig` |
| `DT_RPATH` entries | 0 |
| `DT_RUNPATH` entries | `/usr/bin/expr` and `/usr/bin/factor` each specify `/usr/lib/x86_64-linux-gnu` |
| Direct dependencies of both commands | `libgmp.so.10` and `libc.so.6` |

The counts are by input path. For example, `ld-linux-x86-64.so.2`
appears 16 times as a direct dependency. The earlier count of 303
interpreter requests concerns a different field, `PT_INTERP`.

The two tab-separated reports use LF endings and have no header.

- [Dynamic entries](elf-dynamic.tsv) contains the relative path, tag
  without the `DT_` prefix and value in file order for each path.
  Two dashes in separate fields mark a path with none of the three tags.
  SHA-256 `f150ff3bd938e8635232d3da4128eff2fcd9c8409b6992864e823732c0be590c`.
- [Candidates](elf-candidates.tsv) lists each distinct name in C sort
  order, its resolved path relative to the package root (shown with a
  leading slash) and the file SHA-256. Each target was a regular
  little-endian ELF64 x86-64 object of type `DYN` with a matching
  `DT_SONAME`. The table SHA-256 is
  `082c7d0c835f82f56964d622f4cf53332d4dd5a00c9cb1a3fe23477f9ba11906`.

### Repeat the dependency check

Use the [ELF check prerequisites](#repeat-the-elf-check) and host
GNU grep and cmp. Keep the same trusted, stable, unmounted extraction.
In a fresh private directory outside the inputs, set `REVIEW` to the
checkout, `PACKAGES` to the original extraction and `LOADERS` to the
retained `elf-report/loaders.tsv`. Use absolute paths and run offline
as a non-root user.

```bash
set -euo pipefail
/usr/bin/unshare -Un --map-current-user /usr/bin/env -i /bin/bash \
    "$REVIEW/docs/inputs/elf-dependencies.sh" "$PACKAGES" "$LOADERS"
```

The [script](elf-dependencies.sh) pins the selection by its digest and
verifies the original tree's file, link and mode manifests. It reads
dynamic entries with GNU readelf, checks candidate targets inside the
directory above and compares both generated reports in `dynamic-report`
with the reviewed tables. No extracted program, loader or `ldd` is run.

A separate check with GNU objdump 2.44 used `-p` on the same inputs.
It produced identical dynamic rows and confirmed the 53 candidate
names and ELF formats. Both tools come from GNU binutils. In separate
copies, dropping the first selection row, deleting the two expected
`RUNPATH` rows or changing `libgmp.so.10` to `libgmp.so.99` in the
candidate table each caused exit 1.

This step covers direct names in the selected files. The next step
follows dependencies declared by the library candidates themselves.

## Transitive ELF dependencies

On 1 January 2027 UTC the second host followed `DT_NEEDED` entries
starting from the [53 direct candidates](elf-candidates.tsv). The
walk found **29 additional names**. All 82 had a matching candidate
under `/usr/lib/x86_64-linux-gnu` in the original package tree. The
[dependency table](elf-transitive.tsv) records 197 library-to-library
entries. This count is separate from the 614 entries in the
[original selection](#direct-elf-dependencies).

| Shortest distance from any direct candidate | Names first reached |
| ---: | ---: |
| 0 | 53 |
| 1 | 16 |
| 2 | 10 |
| 3 | 3 |

For example, `libcurl-gnutls.so.4` needs `libgnutls.so.30`, which
needs `libp11-kit.so.0`, which in turn needs `libffi.so.8`. The other
two names at distance three were `libkeyutils.so.1` and `libresolv.so.2`.
The only candidate with no outgoing entry was `ld-linux-x86-64.so.2`.
No cycles or missing candidates were observed in this model.

### Repeat the transitive check

Use the [direct check prerequisites](#repeat-the-dependency-check)
including Bash 5 and GNU coreutils with `tsort`. In a fresh private
directory outside the trusted inputs, set `REVIEW` to the absolute
checkout path and `PACKAGES` to the absolute path of the stable,
unmounted extraction. Run offline as a non-root user.

```bash
set -euo pipefail
/usr/bin/unshare -Un --map-current-user /usr/bin/env -i /bin/bash \
    "$REVIEW/docs/inputs/elf-transitive.sh" "$PACKAGES"
wc -l transitive-report/{elf-transitive.tsv,edges,order}
```

The [script](elf-transitive.sh) verifies the pinned direct tables, file
contents and link targets. It visits names once in breadth-first order,
starting in direct candidate table order and adding newly encountered
names in each object's declaration order. It keeps edges to previously
seen names. The loader and `libc.so.6` already appeared in the original
selection, so the script uses their [recorded rows](elf-dynamic.tsv).
It reads the other 80 objects with GNU readelf and checks their format
and `DT_SONAME`. None of the 82 candidates declared `DT_RPATH` or
`DT_RUNPATH`. The script stops if either appears in this set.

Expect 82 table rows, 197 edges and 82 names in topological order.
Each tab-separated table row gives the distance, name, resolved path
inside the extraction, SHA-256 and comma-separated direct dependencies
(`-` for none). The table has LF endings and no header. Its SHA-256 is
`cc12a68ab976aa1db88bd872d02f90a194e23c6f13b1c9f22453c410935d6848`.
A separate walk using GNU objdump 2.44 and the same two reused paths
produced identical bytes. Both parsers belong to GNU binutils.

A copy missing only the `libffi.so.8` link failed the link manifest
check before traversal. A reference table missing its last row failed
the final comparison. In separate tests on copies of the edge list,
the explicit self-edge check rejected `libc.so.6` pointing to itself.
Adding an edge from the loader back to `libc.so.6` caused `tsort` to
reject a two-node cycle.

The walk never executes an extracted program or invokes the loader or
`ldd`. The one-directory model establishes candidate availability.
It leaves runtime search order, symbol versions, plugin loading and
execution open.

## ELF version requirements

On 1 January 2027 UTC the second host compared version requirements
from `.gnu.version_r` with named definitions from `.gnu.version_d`.
The [307 initial paths](elf-dynamic.tsv) and the [82 library candidates](elf-transitive.tsv)
share two paths, the loader and `libc.so.6`. Their union has 387 paths.

**All 180 distinct pairs of library name and required version label
matched.** A version label is specific to its provider. For example,
six entries request `GLIBC_PRIVATE` from `libc.so.6` and two request it
from `ld-linux-x86-64.so.2`. These are observations of this package
set. They give no stability guarantee for private interfaces.

| Observation | Count |
| --- | ---: |
| Paths with requirements | 385 |
| Requirement entries, including repetitions across paths | 3,814 |
| Library names with requested versions | 50 |
| Named definitions across the candidates, excluding base records | 443 |
| Candidates with no non-base definitions | 32 |
| Unmatched requirements | 0 |

The loader and `/usr/sbin/ldconfig` had no requirement entries.
All requirements had flag value zero. The only weak definition,
`LIBSFRAME_0.0` in `libsframe.so.1`, was never requested. The
[summary](elf-versions.tsv) gives library name, version label and
requirement count, tab-separated in C sort order with LF endings.

### Repeat the version check

Use the [direct check prerequisites](#repeat-the-dependency-check).
In a fresh private directory outside the inputs, set `REVIEW` to the
reviewed checkout and `PACKAGES` to the original stable, trusted and
unmounted extraction. Use absolute paths and run offline as a non-root
user. The [script](elf-versions.sh) reads the two pinned tables directly
without repeating the dependency walk.

```bash
set -euo pipefail
/usr/bin/unshare -Un --map-current-user /usr/bin/env -i /bin/bash \
    "$REVIEW/docs/inputs/elf-versions.sh" "$PACKAGES"
wc -l version-report/{paths,records.tsv,elf-versions.tsv}
```

The script checks file and link hashes, then runs host GNU readelf
2.44 with `-VW` once per distinct path. It records definitions only
for the pinned candidates. It excludes base names and parent lines.
Each sorted record contains a kind (`N` for need, `D` for definition),
object path within the root, provider name, label and numeric flags.
The comparison requires the exact provider and label together.

| Output | Rows | SHA-256 |
| --- | ---: | --- |
| `records.tsv` | 4,257 | `9af5f2daf9bb3f8ddb8e8a39e14701f70a197baf03be3b84c4a36ca5901b4090` |
| `elf-versions.tsv` | 180 | `484a25e5a1f3e1f6eded46c9979782382383ed259114d545d27036ff5083c823` |

A separate Go 1.27.5 check read the same pinned bytes with
`debug/elf`. It used `DynamicVersionNeeds` and `DynamicVersions` for
objects with the corresponding sections, skipping `VER_FLG_BASE`.
Its sorted records matched byte for byte. An initial manifest reader
stopped before ELF inspection because it retained a space in the path
key. Keeping the leading slash and omitting the dot fixed
the lookup.

Three controls used copies of the sorted records. Deleting only the
`libc.so.6` definition of `GLIBC_PRIVATE` left six unmatched entries.
Redirecting the loader requirement for `GLIBC_2.35` to `libffi.so.8`
left one. Dropping the last requirement row still allowed a match for
every remaining entry, but failed the record digest. All three controls
exited 1.

No extracted programs, loader or `ldd` ran. Matching version names
leaves individual symbol exports, relocation, runtime library selection,
plugin loading and execution untested.

## Versioned ELF symbols

On 1 January 2027 UTC the second host checked individual dynamic
symbols in the same 387 paths. **Every versioned import had a candidate
export with the requested library name, version and symbol name.**
For example, changing the requested version of `free` to another label
that exists in the same library broke the match.

| Observation | Count |
| --- | ---: |
| Paths with versioned imports | 385 |
| Global imports | 35,355 |
| Weak imports | 397 |
| Distinct requested triples across 50 providers | 4,733 |
| Eligible versioned definitions across the 82 candidates | 27,081 |
| Unmatched imports, global or weak | 0 |

The [summary](elf-symbols.tsv) lists the requested library, global
count and weak count, tab-separated without a header. Each import
counts once per dynamic symbol table entry. The comparison reports
missing weak imports separately through their binding field. A missing
weak import alone need not prevent a program from loading.

### Repeat the symbol check

Use the trusted, stable, unmounted [extraction](#repeat-the-extraction)
and its verified `packages.files` manifest. Set `PACKAGES`, `MANIFEST`
and `REVIEW` to absolute paths for that tree, manifest and reviewed
checkout. Work in a new private directory outside all three. Use
an unprivileged offline shell on Linux with Bash, Go 1.27.5, GNU
readelf 2.44, mawk, GNU coreutils and cmp. The host used
`unshare -Un --map-current-user` for the checks.

The [Go reader](elf-symbols.go) verifies the manifest and both input
tables by digest, then checks the bytes of each selected file before
parsing them with `debug/elf`. It reuses the pinned paths and provider
names without walking the dependency graph again. Run the
[readelf cross-check](elf-symbols-readelf.sh) only after those checks
succeed, with the same unchanged inputs. It pairs each import's
numeric version index with the provider in that object's needs table.

```bash
set -euo pipefail
umask 077
export LC_ALL=C GOENV=off GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
INPUTS="$REVIEW/docs/inputs"
go run "$INPUTS/elf-symbols.go" "$PACKAGES" "$MANIFEST" "$INPUTS" |
    sort > go.tsv
bash "$INPUTS/elf-symbols-readelf.sh" "$PACKAGES" > readelf.tsv
cmp go.tsv readelf.tsv
echo '0a90084e8262337260af71f2831642c880a42e6eb790f005cd79de09df7b118a  go.tsv' |
    sha256sum --strict -c -
mawk -f "$INPUTS/elf-symbols.awk" go.tsv | sort > elf-symbols.tsv
cmp "$INPUTS/elf-symbols.tsv" elf-symbols.tsv
```

Both readers produced identical sorted files of 62,833 rows. Each row
contains kind (`D` definition or `I` import), path, provider, version,
symbol, numeric binding and visibility. The [matcher](elf-symbols.awk)
reads definitions first. Imports must be undefined and versioned.
Definitions must have global, weak or GNU unique binding and default
or protected visibility. The check excludes absolute version labels.
It accepts a non-default version for an explicit version request.

Three controls changed separate copies of `go.tsv`. Running the matcher
on each copy returned 1 and wrote the unmatched imports to stderr.

| Change | Unmatched rows |
| --- | ---: |
| Remove the `libc.so.6` definition of `__cxa_finalize` at `GLIBC_2.2.5` | 368 weak |
| Change only the `free` import in `/usr/bin/[` from `GLIBC_2.2.5` to `GLIBC_2.34` | 1 global |
| Change only that import's provider from `libc.so.6` to `libffi.so.8` | 1 global |

This static inventory leaves unversioned imports, type and ABI
compatibility, relocation, library search order, plugins and execution
open. No extracted program, loader or `ldd` ran. A maintainer performed
the check on the second host. Independent reproduction by an external
reviewer remains open.

## Unversioned ELF symbols

On 1 January 2027 UTC the second host examined unversioned dynamic
imports in the same 387 paths. **All 4,233 global imports had one
candidate each. All 1,230 weak imports had none in this model.**
The [17 unmatched names](elf-unmatched.tsv) include 384 occurrences
of `__gmon_start__`. Each row gives the name and count, separated by
a tab. A weak import can remain unresolved without preventing a load.

| Scope | Global | Weak |
| --- | ---: | ---: |
| Distinct imported names | 1,798 | 17 |
| Entries with no candidate | 0 | 1,230 |
| Entries with one candidate | 4,233 | 0 |
| Entries with multiple candidates | 0 | 0 |

The [Go reader](elf-symbols.go) found 5,463 entries in 384 paths.
It followed each importing object's own `DT_NEEDED` edges using the
[direct](elf-dynamic.tsv) and [library](elf-transitive.tsv) tables.
It counted each reachable library name at most once per entry, even
if several paths led to it. All 33 matching libraries were direct
dependencies of their respective importers.

For example, `libctf-nobfd.so.0` has a weak import of `ctf_open`.
The extraction includes `ctf_open@@LIBCTF_1.0` in `libctf.so.0`.
That library is outside the importing object's dependency graph.
Searching all 82 libraries together would incorrectly count it here.

The model includes undefined global and weak entries with version
index 1 or no version table. It considers matching names on plain and
default-version exports with global, weak or GNU unique binding and
default or protected visibility. It excludes local version indices,
non-default versions and absolute version labels. It does not model
the enclosing process, siblings outside the graph, preloads, lookup
order or loader compatibility rules. These counts establish neither
runtime success nor failure.

### Repeat the unversioned check

Use the [symbol check prerequisites](#repeat-the-symbol-check),
GNU sed and a fresh private working directory. Keep the verified inputs
unchanged. Run the following offline without running the earlier checks.

```bash
set -euo pipefail
umask 077
export LC_ALL=C GOENV=off GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
INPUTS="$REVIEW/docs/inputs"
go test -count=1 "$INPUTS/elf-symbols.go" "$INPUTS/elf-symbols_test.go"
go run "$INPUTS/elf-symbols.go" -unversioned "$PACKAGES" "$MANIFEST" "$INPUTS" |
    sort > imports.tsv
bash "$INPUTS/elf-unversioned-readelf.sh" "$PACKAGES" > readelf.tsv
cmp imports.tsv readelf.tsv
echo 'c1df7d3e8714e4447c4f45746b7ff04cd84f09fc8930eea59475037a7fdb384d  imports.tsv' |
    sha256sum --strict -c -
mawk -F '\t' '$4==0{count[$2]++} END {for(n in count) print n "\t" count[n]}' imports.tsv |
    sort | cmp - "$INPUTS/elf-unmatched.tsv"
```

The sorted rows give the importing path, symbol, binding (1 global,
2 weak), provider count and comma-separated names or `-` for none.
Go 1.27.5 and the [GNU readelf 2.44 cross-check](elf-unversioned-readelf.sh)
produced identical bytes. The latter reads the printed symbol table,
skips absolute definitions and stops on multiple providers in this
pinned set. The [synthetic tests](elf-symbols_test.go) exercised
version selection, an unreachable export, two paths to the same
indirect provider and two distinct matching providers. Both tests
passed. No extracted program, loader or `ldd` ran.
