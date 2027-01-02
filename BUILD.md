# Building from the captured source

Use an isolated x86-64 Linux environment with AVX2. For a source bootstrap and full proof recheck, plan for at least 48 GiB RAM and 150 GiB free disk. These are planning figures. Record actual resource use on the test host.

## Public checks

A full public checkout includes the upstream history, the bootstrap scripts and input pins. It does not contain the retained compiler or the private dependency archive. For an audit, obtain a reviewed full commit ID through an independent channel. A checksum read from the same untrusted checkout is insufficient to authenticate that checkout.

Use a fresh, isolated full clone on Linux. Check out the reviewed commit and set `REV` to its full ID. Run the commands from the root of the clone without credentials. Use Git, GNU coreutils, Bash 4.4 or newer, awk, diff, find, grep, sed, [cmark-gfm](ci/catalog/README.md) and Go 1.23 or newer compatible with [experiments/go.mod](experiments/go.mod). The clean-tree check includes ignored files to exclude extra sources and fixtures.

```sh
set -eu
test "$(git rev-parse HEAD)" = "${REV:?set REV to the reviewed commit}"
state=$(git status --porcelain=v1 --untracked-files=all --ignored)
test -z "$state"
EXPECTED_SHA="$REV" bash ci/public.sh
```

Run individual groups with `bash ci/public.sh integrity`, `tests`, `docs` or `dependencies` after exporting `EXPECTED_SHA`. The documentation group includes the offline ecosystem inventory and site links. The dependency group tests the pinned Bazel payload list and rejection of damaged cache fixtures. It does not download or reconstruct a cache.

The integrity check requires the [single Qedran root](UPSTREAM.md#qedran-history), compares its tree with the preserved main tip and verifies the upstream ancestry of that tip. It also compares the frozen paths at HEAD against the original commit and verifies the input manifest. The Go tests exercise CI and experiment logic. They do not build the compiler or discharge proofs. The [public recovery bundle](RECOVERY.md) restores the original upstream tree alone. The fork's CI files and CLI symlinks require the fork checkout.

The [documentation checker](ci/docs/README.md) reads the committed tree. Its optional public URL audit runs separately from the offline checks.

## Building outside the project

For a separate source build, start in a fresh, disposable checkout with the [audited inputs](#audited-inputs). Follow the [upstream procedure](rattle/README.md#building-from-source) from `rattle/`. It uses rustup with the toolchain selected in `antt/`, adds the musl target, builds AnTT with Cargo and bootstraps the compiler. The script replaces previous build outputs. Never run it in a workspace that holds reference artifacts. A cold setup needs network access to obtain the toolchain and dependencies unless they have already been provisioned.

An external user can inspect these sources and attempt the networked procedure without project credentials. An independent end-to-end build from public inputs has not been demonstrated.

- **Offline inputs.** Reproducing the recorded environment requires OS packages, Rust components, vendored crates, registry and Bazel data, and the [pinned consumer inputs](VERIFICATION.md#compatibility). See the [versioned inventory](docs/inputs/) for archive coverage and the public source of the separately retained ACL lock. The [recorded digests](#offline-preparation-results) cannot reconstruct missing files.
- **Evidence.** A new run generates its own logs. Auditing the original maintainer attestations requires the original private logs and artifacts listed in the [stand procedure](ci/stand/README.md#attesting-the-frozen-inputs). A successful source build alone cannot reproduce those attestations.

For a new build, record the host, paths, environment, versions, resolved input hashes and a comparison of the last two optimized stages. Compare the compiler and AnTT against the [published control hashes](ci/stand/compiler.sha256) and report any differences.

- **Testing a new compiler.** Record the new executable hashes. Run [proof checks](VERIFICATION.md#required-checks) in isolation. For separate consumer experiments, verify that the installed and Bazel-selected compiler bytes match the new compiler under test. Attribute results only to that build and its actual inputs. If the toolchain cannot be identified, leave the result unverified.
- **Checking the baseline.** The recorded compatibility procedure requires the original control A bytes and pinned consumer inputs. Never substitute a new build, change a pin or reuse an attestation for a different compiler. Without the original inputs, report the baseline check as unavailable.

The [public resolution record](docs/inputs/PUBLIC.md) covers credential-free fetches and offline dependency resolution without compiling a release. The [public verification backlog](ROADMAP.md#public-independent-verification) tracks missing evidence and distribution work.

## Maintainer recovery

For baseline checks, [restore control A](RECOVERY.md#restore-control-a) in a private work directory. Verify the archive and both executables against the reviewed fork. If any input is missing or mismatched, stop and recover the original bytes. Keep B for comparison only.

Both authorized reproducibility experiments have finished. Each started from a clean copy of the upstream snapshot without a prebuilt compiler. See the [results and stand procedure](ci/stand/README.md). The commands below document the source path used during those runs. Do not repeat the bootstrap to run CI or to recover a missing artifact.

## Prepare inputs

- Resolve Rust from [rust-toolchain.toml](antt/rust-toolchain.toml), including nightly-2026-08-15 and the x86_64-unknown-linux-musl target. Retain Cargo.lock and the local allocator replacement in the bootstrap tree.
- Use Bazel 9.3.1. Preserve the [module manifest](rattle/MODULE.bazel), lockfile, repositories, registries and toolchains. Include GCC, a linker, GNU coreutils 8.31 or newer, Bash 4.4 or newer and the OS package inventory.
- Record the checksum and license of every external input. Include model and consumer dependencies when running those suites. Keep input archives separate from compilation results and proof caches.

## Completed bootstrap experiments

Historical commands from the two authorized runs, shown for audit only. Both slots are consumed.

```sh
cd rattle
# ./bootstrap.sh  (already completed)
sha256sum build/stage4/rattle build/stage5/rattle build/rattle
```

The script builds AnTT, generates sources and creates the first compiler using the reference frontend. It then builds the full compiler and an optimized intermediate compiler. It compares the final two O3 directories recursively. Preserve the exit status and the full comparison result.

The two offline experiments used separate workspaces on one host. The final compiler and AnTT executables matched across runs. The compiler executable differed from the historical package. The results establish repeatability on this host alone.

## Offline preparation results

The internal input archive contains 170 Debian packages, six Rust components, 21 crates with vendored sources, Bazel with its external repository cache and two historical consumer snapshots. Those snapshots predate control A. Obtain the [current LZ4 and ACL commits](VERIFICATION.md#compatibility) separately for A. The input archive SHA-256 is `cd6af40ba8763724de548f7827ae896cb4ffd9d06abe7352412994da299ca46a`. After extraction, all 12,318 entries in its manifest verified. Preserve the generated ACL module lock separately (SHA-256 `d27c0baad0207070a6e24a86d7eca7ea514d02cc7938c37bd2981ca037b10665`). Cold resolution without that file attempted to fetch registry metadata.

The restore test used isolated Debian 13 user space, a fresh output root and no external network. Keep loopback up for the Bazel profiler. Cargo resolved the bootstrap and image metadata offline. Bazel resolved 12,147 targets under `//...` with downloads disabled. Resolution does not execute their tests. See [verification results](VERIFICATION.md#initial-measurements) for the executed subset. The archive does not include a bootable VM or establish a successful source bootstrap. Preserve third-party terms and check redistribution conditions before sharing the inputs.

## Audited inputs

[Eight input checksums](ci/build-inputs.sha256) pin the bootstrap entry point, Rust toolchain descriptor, Cargo lock, Bazel version, module, lock and the x86 model's Lean descriptors. The Git tree additionally pins all scripts and local replacements. Cargo.lock records 21 registry packages. The bootstrap copies the lock, patches mimalloc to the local implementation and compares registry sources and checksums against the original. Preserve both the archives and registry metadata for cold Cargo resolution.

Bazel directly requests rules_cc 0.2.18, rules_rust 0.74.0, bazel_skylib 1.9.0, platforms 1.1.0 and rules_shell 0.8.0. Verify the [Linux x86-64 binary](https://releases.bazel.build/9.3.1/release/bazel-9.3.1-linux-x86_64.sha256) against SHA-256 `7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c`. Bazel and Cargo resolve different dependencies. An archive of crates alone cannot provision the full test environment.

A historical bootstrap log for the old package recorded equal final stages. Its stage directories are no longer available for comparison. Two later starts in that log end at stage 1 without a result. These observations predate controls A and B.
