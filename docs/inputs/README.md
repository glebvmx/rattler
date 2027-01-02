# Linux x86-64 input inventory, revision 1

This inventory describes the private input archive used with upstream
`3237c1496bb7566637d2bacf51c67d8c984d4e56`. The [archive digest](../../BUILD.md#offline-preparation-results)
and its internal manifest identify one capture. All 12,318 file entries
passed a fresh SHA-256 check. The manifest itself has SHA-256
`5701110b141c95fe0a4f1fe61b041113f2d8e7c23ceeb931ea61097a2428c124`.
The tables contain metadata only. They do not grant permission to
redistribute binaries, source archives or cached repositories.

See the [public resolution record](PUBLIC.md) for the tested subset and remaining gaps.

## What the pins describe

- [Artifacts](artifacts.tsv) lists 67 files. Each row gives the origin or
  upstream project, version, SHA-256 and available licensing evidence.
  The two Git archive hashes identify the preserved tarballs. To check
  the code independently, compare the Git trees at the named commits.
  GitHub-generated archives can have different bytes.
- [Debian](debian.tsv) records all 170 packages from the acquisition
  records and package control fields. There are 156 from trixie/main
  and 14 from trixie-security/main. The [21 reference packages](host-packages.tsv)
  are a subset. [Native tool hashes](native-tools.tsv) identify 11
  executable names, including aliases, on the reference host.
- [Bazel notices](bazel-notices.tsv) indexes the license files in the
  extracted module roots. The text markers describe the observed files.
  The [archive notice check](NOTICES.md) adds nested files and crate
  notices with an offline comparison procedure. The rules_kotlin
  1.9.6 root had no LICENSE file. The [nested JAR scan](KOTLIN.md)
  found 11 notice candidates in three JARs. Review that release and the
  seven registry patches separately before distribution.
- [File groups](groups.tsv) accounts for every manifest entry. Each
  digest covers the group's lowercase hexadecimal file hashes, sorted
  bytewise with duplicates and one LF after each hash. This compares
  content counts independently of generated directory names. Use the
  original manifest to verify filenames and file contents together.

For Debian, resolve `/usr/share/doc/<package>/copyright` inside the
extracted package set. Shared documentation links led to 139 package
paths. The last two fields in the Debian table give the final package
and SHA-256 of its copyright file. Read the full file, its referenced
common licenses and any applicable source or notice requirements.
A package can contain several licenses and exceptions.

The [Cargo lock](../../antt/Cargo.lock) accounts for all 21 registry
crates. The license column for crates comes from their Cargo metadata.
The vendored tree has 1,204 files. Keep the local allocator replacement
and lock checks in the [bootstrap steps](../../rattle/bootstrap/steps.sh).
The [tool inventory](NOTICES.md#tool-distributions) covers selected
notices from Rust, Go, Bazel and its embedded JDK. The Rust channel
file pins the six installer archives. Check the Rust
copyright inventories and component notices, including Cargo's
third-party notices. Review Go's LICENSE, PATENTS and bundled code and
Bazel's embedded JDK notices separately.

## Bazel cache coverage

The cache contained 277 content-addressed payloads, 16 identity markers
and 10,612 entries under extracted repositories. These payloads overlap
the artifact table.

| Payloads | Evidence |
| ---: | --- |
| 198 | Registry records pinned by the [Rattle lock](../../rattle/MODULE.bazel.lock) and the consumer lock below. The Rattle lock records an absent registry root descriptor. The consumer lock supplies its digest. Preserve both locks unmodified. |
| 29 | Mutable module metadata snapshots. Their URLs are inferred from the module names. The lockfiles do not authenticate these snapshots. |
| 21 | 14 module archives and 7 patches matched to integrity fields in registry source records. |
| 16 | 15 of the 21 Cargo archives plus tinyjson 2.5.1. |
| 12 | Six nightly archives from the [Rattle module](../../rattle/MODULE.bazel), plus six other tool archives pinned by rules_rust. |
| 1 | LZ4 0.1.4 compatibility archive. |

Cache membership alone cannot tell which executable a build selected.
The retained nightly compiler is from 2026-08-15. The additional Rust
1.98.0 files and rustfmt nightly from 2026-08-20 are cache observations.
Bazel was captured directly at version 9.3.1. No separate Bazelisk
executable or Lean distribution was identified. The [model toolchain](../../x86-model/lean-toolchain)
selects Lean 4.33.1. Provision and verify that separately for Lean work.

## Consumer locks

The tarballs in the capture predate control A. Use the
[current pinned consumer revisions](../../VERIFICATION.md#compatibility) for its checks.
LZ4 includes a [public lock](https://github.com/glebvmx/rattle-rnd/blob/cf87893c62ecd02e38afd547baee3639db9272f0/MODULE.bazel.lock).
Its bytes also matched the generated ACL lock kept separately and the
lock in the historical LZ4 archive. The ACL snapshot has no tracked
root lock. Its module declaration differs from LZ4's.

With `LZ4` and `ACL` pointing to clean, disposable full clones at the
pinned commits, run these checks in a fresh scratch directory.

```sh
set -eu
test "$(git -C "$LZ4" rev-parse HEAD)" = cf87893c62ecd02e38afd547baee3639db9272f0
test "$(git -C "$ACL" rev-parse HEAD)" = c013d7827a6eb3a6ec6624c62dda8d66d32caed7
git -C "$LZ4" show HEAD:MODULE.bazel.lock > MODULE.bazel.lock
echo 'd27c0baad0207070a6e24a86d7eca7ea514d02cc7938c37bd2981ca037b10665  MODULE.bazel.lock' | sha256sum --strict -c -
(cd "$LZ4" && echo 'dc4b607dc7e12682490eb9f36877b99cd5361186106d44063dd1f28dffa468d9  MODULE.bazel' | sha256sum --strict -c -)
(cd "$ACL" && echo '55256d149dd18698daac4593c03ad74b51572967ae24116d92f92e7d365eb6a9  MODULE.bazel' | sha256sum --strict -c -)
```

Use the verified lock only in a disposable ACL resolution root alongside
its own module declaration. Require Bazel to reject lock changes.
The matching bytes recover a missing input. They do not show that a
future consumer revision will accept it.

## Preparing an independent cache

1. Start on a disposable Linux amd64 host without credentials. Use an
   independently reviewed Git commit. Verify the [input checksums](../../ci/build-inputs.sha256)
   and its ancestry with the [public checks](../../BUILD.md#public-checks).
   Fetch outside the source tree. Record every missing or changed input.
2. Resolve the exact Debian versions from signed Debian 13 release and
   package indexes, using an authenticated historical snapshot if needed.
   Compare the package hashes against the indexes and the table before
   installation. For source packages use the source columns. Stop if a
   required package cannot be authenticated.
3. Verify the dated Rust distribution manifest with an independently
   trusted release key. Match its hashes for both the installer and Bazel
   archives. Install the six verified installer components into one empty
   prefix, including the musl standard library. Check Bazel and Go against
   independent publisher checksums. Keep that toolchain first on PATH.
4. In a disposable checkout, with a fresh Cargo home and absolute empty
   cache directories, set `CACHE` to an absolute scratch path outside
   the repository. Populate the crate and repository caches. Review
   the upstream repository rules before allowing network access. The
   following example prepares inputs without invoking bootstrap.

```sh
set -eu
case "${CACHE:?set CACHE to a new absolute path}" in /*) ;; *) exit 1 ;; esac
test ! -e "$CACHE"
test ! -L "$CACHE"
export CARGO_HOME="$CACHE/cargo" CARGO_TERM_QUIET=false
mkdir -p "$CARGO_HOME" "$CACHE/repos"
(cd antt && cargo fetch --locked)
(cd antt && cargo vendor --locked --versioned-dirs "$CACHE/vendor" > "$CACHE/vendor.toml")
test -s "$CACHE/vendor.toml"
```

Use the [Bazel procedure](PUBLIC.md#inputs-and-controls) for all three source roots. Run `query` and then `fetch` online with separate fresh output roots. Only the repository cache is shared across Bazel invocations.

5. Compare each fetched crate archive with Cargo.lock and the table.
   Match Bazel payloads to the registry lock hashes, source record
   integrity fields and archive hashes. Prepare each consumer in its
   own root, with its exact module layout and pinned dependencies. A
   cache populated for Rattle alone need not cover consumer inputs.
6. Disconnect the disposable host, retaining loopback. Use fresh home
   and output directories with a copy of the reviewed cache. Place the
   generated vendor configuration in a new Cargo home, preserving
   the absolute vendor path. Keep the source and cache paths stable.
   Use the same `CACHE` path in the disconnected environment. Check Cargo
   metadata and Bazel resolution from the project root.

```sh
set -eu
case "${CACHE:?set CACHE to the copied cache path}" in /*) ;; *) exit 1 ;; esac
CARGO_HOME=$(mktemp -d)
export CARGO_HOME
test -s "$CACHE/vendor.toml"
cp "$CACHE/vendor.toml" "$CARGO_HOME/config.toml"
export CARGO_NET_OFFLINE=true
(cd antt && cargo metadata --offline --locked --format-version 1 > /dev/null)
```

Repeat the [Bazel procedure](PUBLIC.md#inputs-and-controls) in offline mode. Run `query` and then `fetch` with fresh output roots, one per command per module. Never reuse the online output trees.

A missing object, changed lock or network request leaves that step open.
No new bootstrap is authorized for this baseline. A fully independent
public run and a redistribution review remain [open work](../../ROADMAP.md#public-independent-verification).
Report cache resolution, source compilation, proof rechecks and consumer
tests separately. Do not infer compiler correctness from matching inputs.
