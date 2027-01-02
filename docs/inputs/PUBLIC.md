# Repeating dependency resolution without private artifacts

This maintainer experiment used public downloads on a Linux x86-64 host, empty tool caches and no repository credentials. The host OS and system tools were already provisioned. The exercise covers input acquisition and resolution. An independent reviewer still needs to repeat it on a separately provisioned host.

## Inputs and controls

1. Check the [inventory and instructions](README.md). In separate disposable directories fetch the upstream commit `3237c1496bb7566637d2bacf51c67d8c984d4e56` from the public fork and both [pinned consumers](../../VERIFICATION.md#compatibility) by full ID. Confirm each checkout with `git rev-parse HEAD`. Set `RATTLE` to the absolute upstream **rattle subdirectory**, and `LZ4` and `ACL` to the consumer roots.
2. Recover the [lock from LZ4](README.md#consumer-locks) and compare its SHA-256 before copying it into the empty lock location at `$ACL/MODULE.bazel.lock`. Neither consumer uses a substitute module declaration. Override only the Rattle path.
3. Start with empty homes and an empty repository cache. Verify the downloaded Bazel 9.3.1 executable and the six dated Rust components against [the pins](artifacts.tsv). Keep downloads outside the source roots. Record the host and versions. Never let a preinstalled tool shadow a reviewed one.
4. Follow the Cargo procedure in the inventory. For Bazel, set `CACHE` to an absolute scratch path. Use a fresh `OUT` directory per invocation. In each module run both `query` and `fetch` online, then repeat disconnected with loopback enabled. Keep the repository cache, replace the home and output directories, disable downloads and preserve lockfiles.

For example, with Bash and the verified Bazel executable on PATH, run this function once per operation and module. Each invocation makes a fresh output root under the system temporary directory. Keep that directory outside the sources. Run the online phase before disconnecting and the offline phase after isolation.

```sh
resolve_module() (
  set -eu
  root=$1
  action=$2
  mode=$3
  OUT=$(mktemp -d)
  case "$action" in query|fetch) ;; *) exit 1 ;; esac
  args=()
  case "$mode" in
    offline) args+=(--repository_disable_download) ;;
    online) ;;
    *) exit 1 ;;
  esac
  if [ "$root" != "$RATTLE" ]; then
    args+=(--override_module=rattle="$RATTLE")
  fi
  cd "$root"
  bazel --batch --nosystem_rc --nohome_rc --output_user_root="$OUT" \
    "$action" --repository_cache="$CACHE/repos" --lockfile_mode=error \
    "${args[@]}" //...
)
# Online example. Repeat with "$LZ4" and "$ACL".
# resolve_module "$RATTLE" query online > rattle.online
# resolve_module "$RATTLE" fetch online
# After disconnection, repeat for each module in a new home.
# resolve_module "$RATTLE" query offline > rattle.offline
# resolve_module "$RATTLE" fetch offline
```

Save query stdout to a file only on successful exit. Compare the complete sorted lists between modes. Use `LC_ALL=C sort targets.txt | sha256sum` with pipefail for the digests below. A query enumerates labels. Fetch analyzes the requested target pattern and obtains repositories. Its count can differ from the query.

## Results

The [public checks](../../BUILD.md#public-checks) also passed offline at fork commit `9f94693fd306aa2833e2ecd011f2f42838fe9e63` in a fresh full public clone with a new cache and the pinned Go 1.27.5 distribution. These checks exercise the fork tooling. They do not require the private compiler.

All six Rust installer hashes and all 21 registry crate hashes matched. Cargo 1.99.0-nightly (`eb98b54bc`) reported 47 packages including workspace members with `metadata --offline --locked` in a fresh Cargo home. A first attempt with quiet output left an empty vendor configuration and failed on mimalloc. Disabling quiet mode and checking the generated file fixed offline resolution without changing the lock.

| Module | Query labels in each mode | SHA-256 of sorted labels |
| --- | ---: | --- |
| Rattle | 20,575 | `a2898e1f13b470c413655c69a85705b893ce3731908f61add9c0523ed6bd59e1` |
| LZ4 | 39 | `1e778eb6cc13d427e3f45357223b87182ba4d225b4d05f30eff2f1752f689f60` |
| ACL | 15 | `885531d6a2ed49ba7682a952c6b356b1a725e00f3c0a186ba8deb72c525418fb` |

With downloads disabled and networking isolated, `fetch` succeeded for 12,147 Rattle, 18 LZ4 and 6 ACL targets. All six online and offline fetches reported zero build actions. The module locks stayed unchanged.

## Debian package retrieval

All [170 package archives](debian-origins.tsv) were downloaded without installing them. The existing Debian archive keyring (package version 2025.1) and `gpgv` verified both InRelease files. The signed dates and the security index expiry were checked at retrieval. For each suite the SHA-256 of `main/binary-amd64/Packages.xz` matched the signed record. Each package matched both the index and [the inventory](debian.tsv) by name, version, architecture and archive SHA-256. The control fields came from `dpkg-deb`.

| Suite | InRelease date (UTC) | InRelease SHA-256 | Packages.xz SHA-256 |
| --- | --- | --- | --- |
| trixie | 2026-11-21 09:15:44 | `bfacad4ca61899ce20d4a0d439f29339f66541561b67506364efb88e27dee870` | `be3d7d96a040eda0505c1808cccc67f183bbc05dff0842c50f88e6c396557412` |
| trixie-security | 2026-12-29 21:53:24 | `7d11d3a4511cc6667cfcaa11ac5ce0972af36c6fff7dd75abcec7dbe16f09208` | `8f480d409eba429e019fd17aaaac1fdf162f82dd2e31a27ac49e45f4874be31d` |

These URLs and signed records describe one acquisition. Mirrors rotate and signed indexes expire. Obtain a trusted keyring independently, verify the applicable signed metadata and use authenticated historical sources for older versions. Stop on any mismatch.

## Second host recovery

On 31 December 2026 a maintainer repeated the public checks on a separately provisioned Debian 13 x86-64 host. The host obtained the fork, release and dependencies directly from public sources without repository credentials. It received no Rattle or AnTT executable, proof cache or build output from the first machine.

### Verify the Rattle-only Bazel cache

Use this check after fetching Rattle alone, before sharing the repository cache with either consumer. Use the same Linux x86-64 profile and Bazel 9.3.1 as the second host. Stop all writers, disconnect networking and run from the root of an independently verified fork checkout. Set `CACHE` to the absolute cache path used [above](#inputs-and-controls).

```sh
set -eu
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS=
go test -count=1 ci/bazelcache/*.go
go run ci/bazelcache/main.go "${CACHE:?set CACHE}/repos/content_addressable/sha256"
```

The [checker](../../ci/bazelcache/main.go) reads the [Rattle lock](../../rattle/MODULE.bazel.lock) and [artifact table](artifacts.tsv). The second host matched 240 distinct payloads.

| Source | Payloads |
| --- | ---: |
| Registry module declarations and source records | 168 + 29 |
| Bazel module archives and patches | 14 + 7 |
| Cargo registry archives and the extra tinyjson archive | 15 + 1 |
| Rust archives selected by the Rattle module | 6 |

The registry root has a `not found` record in this lock. Six Cargo archives were absent from this Bazel cache — `proc-macro2`, `quote`, `serde`, `serde_derive`, `syn` and `unicode-ident`. Keep them in the separate Cargo inventory. The SHA-256 of the sorted lowercase payload hashes, each followed by LF, is `ad67ddeebc03a1a76ce192dde42630b0eb94ea2bbb97bf36ee1e262bf21836ab`.

The checker hashes each `<sha256>/file` and rejects missing or extra objects. It permits empty `id-<sha256>` marker files without checking their association with a repository. It checks only the specified SHA-256 directory. Use a stable local path with trusted parents and no `..` components. Keep the [combined cache](README.md#bazel-cache-coverage) and fresh consumer fetches separate.

On 31 December 2026 a second offline comparison used a disposable copy with the 197 registry records from the public fetch, 37 [dependency archives and patches](NOTICES.md) and six `rust-bazel` archives from the [tool distributions](NOTICES.md#tool-distributions). It passed without identity markers. Removing tinyjson, substituting a symlink, flipping one byte and adding the valid Cargo archive for quote each caused a rejection. Restoring the set passed. This checks the payload inventory alone. It does not show that Bazel can resolve a reconstructed cache or execute every build action offline.

### Consumer inputs and registry drift

On 31 December 2026 the second host fetched both [pinned consumers](README.md#consumer-locks) and verified their module declarations and the LZ4 lock. ACL has no tracked root lock at that revision. Eight additional payloads beyond the 240 above matched public pins.

| Count | How to check the bytes |
| ---: | --- |
| 1 | Compare the two `registryFileHashes` maps. Of 198 entries, only `https://bcr.bazel.build/bazel_registry.json` differs. Verify the downloaded descriptor against the LZ4 lock. Rattle records `not found`. |
| 1 | Match the URL and SHA-256 of the LZ4 0.1.4 compatibility download to the LZ4 module's `http_file` and the `consumer-extra` row in [artifacts.tsv](artifacts.tsv). |
| 6 | Check the `rules_rust` 0.74.0 registry `source.json` against both locks, then verify the archive URL and integrity. In its `rust/private/known_shas.bzl`, look up each `rust-extra` origin after removing only `https://static.rust-lang.org/dist/`. Keep the date for nightly rustfmt. Compare each digest with the table and the downloaded bytes. |

All 248 distinct hashes occurred in the historical manifest. This establishes cache membership only. It does not identify the toolchain a build executed.

For each of the 29 `modules/<name>/<version>/source.json` records in the LZ4 lock, the host also fetched `https://bcr.bazel.build/modules/<name>/metadata.json`. The [dated observations](registry-metadata-20261231.tsv) give the locked version, byte count and SHA-256 of each response. Every version appeared in `versions` and none in `yanked_versions` at retrieval. These mutable responses have no lockfile authentication. Keep them separate from build inputs.

To compare with the [historical group](groups.tsv), start with the 248 lowercase hashes. Append the 29 observed hashes and 16 copies of the empty file hash for the historical identity markers. At each stage sort the hashes in byte order, retaining duplicates, and hash the resulting lines including the final LF (`LC_ALL=C sort | sha256sum`).

| Inventory | SHA-256 of sorted hashes |
| --- | --- |
| 248 pinned payloads | `300b5a9359db2091a38908b74ba4d498729bcddca829d0fe1f0b4a06c98c4738` |
| 277 including observations | `4b1c68a44af02ea72882b7b497a6812f4ed39dcb68b6ec9c655e187b37b1f661` |
| 293 including marker hashes | `6f54123982234ec33c09c43bf04a4c03422f9a4ccb96d1b0950efb7a635b99bd` |

Only the `rules_rust` metadata digest differed. Omitting the appended `"0.76.3"` entry (including the preceding comma, LF and eight spaces) in memory reproduced the historical digest `49569d733617f652f10bf62597c905b00cdcc92ba00892ab846c8d0803beb520`. Using that single prior digest in the calculation reproduced the `bazel-cache/content_addressable` group hash. The locked version stayed at 0.74.0. This comparison neither populated a combined cache nor ran Bazel for either consumer.

### Resolve both consumers offline

Keep the **entire upstream tree** and the **empty identity markers** when moving a Bazel repository cache. The Rattle-only checker verifies payloads. A pass there does not establish that a consumer can use them.

On 31 December 2026 the second host tested the [pinned consumers](README.md#consumer-locks) with Bazel 9.3.1 and the [offline flags](#inputs-and-controls). Each command started with a separate copy of the 248 payloads, an empty home and output root, loopback only and downloads disabled. No extracted repositories or mutable registry metadata were supplied.

| Starting state | LZ4 | ACL |
| --- | --- | --- |
| Only the upstream `rattle/` subtree, no markers | Query and fetch stopped at `rules_cc` | Same failure |
| Same subtree plus 15 markers from the public Rattle fetch | Query matched all 39 labels by sorted digest. Fetch stopped at `lz4_v014_source`. | Query matched all 15 labels by sorted digest. Fetch failed on the missing AnTT library. |
| Full upstream tree, 15 markers, verified compatibility archive in a separate `--distdir` for LZ4 only | Fetch found 18 targets and Bazel created a sixteenth marker. | Fetch found 6 targets. |
| Full upstream tree, 16 markers, no `--distdir` | Fetch found 18 targets. | Fetch found 6 targets. |

To repeat the final check, preserve `rattle/antt/lib` and `rattle/antt/port` as links into the sibling `antt/` tree. Supply each verified payload at `$CACHE/repos/content_addressable/sha256/<digest>/file` together with any Bazel-generated `id-*` files in that directory. If starting with the 15 Rattle markers, place the pinned `rattle_lz4_block-0.1.4.tar.gz` in an otherwise empty directory and add `--distdir="$directory"` to the offline LZ4 fetch. Carry forward only the resulting content-addressed directory into fresh caches. Preserve marker names and locations. An empty file's SHA-256 alone cannot identify its association.

Both final caches retained all 248 payload hashes and the same 16 empty marker paths. The module declarations and locks stayed unchanged. Each successful fetch reported zero build actions. This shows that these inputs sufficed for resolution on this host. It does not establish a minimal set, execute the consumer programs or verify their proofs.

### Tool publisher signatures

On 31 December 2026 the second host verified detached OpenPGP signatures for 20 distributions in [artifacts.tsv](artifacts.tsv). It fetched the signatures separately and checked the original public downloads offline with GnuPG 2.4.7. The Rust channel manifest had passed a separate signature check earlier. It is outside this count.

| Files | Signature location | Observed primary fingerprint |
| --- | --- | --- |
| 18 Rust archives | Append `.asc` to each `rust-installer`, `rust-bazel` and `rust-extra` origin. | `108F66205EAEB0AAA8DD5E1C85AB96E6FA1BE5FE` |
| Bazel 9.3.1 for Linux x86-64 | Append `.sig` to the Bazel origin. | `71A1D0EFCFEB6281FD0437C93D5919B448457EE0` |
| Go 1.27.5 for Linux amd64 | `https://dl.google.com/go/go1.27.5.linux-amd64.tar.gz.asc` | `EB4C1BFD4F042F6DDDCCEC917721F63BD38B4796` |

Establish trust in the full primary fingerprints independently before using downloaded keys. The table records what the host observed. The two Rust key copies from the publisher and Keybase linked by [Rust Forge](https://forge.rust-lang.org/infra/other-installation-methods.html) matched byte for byte. The key URL linked from the Bazel release index returned HTTP 404. The [Bazel installation instructions](https://bazel.build/install/ubuntu) supplied `https://releases.bazel.build/bazel-release.pub.gpg`. The index advertised only the final 16 hex digits of the fingerprint. [Google's Linux key page](https://www.google.com/linuxrepositories/) published the full primary fingerprint.

To repeat the check, verify each distribution's SHA-256 and keep the signature paired with that exact version. Place each accepted publisher key in its own binary keyring. Disconnect networking and run `gpgv --status-fd 1 --keyring "$absolute_keyring" "$signature" "$distribution"`. Require a successful exit, one valid signature and the expected primary fingerprint in `VALIDSIG`. Check the signing fingerprint and key validity as well. Stop on unresolved expiry or revocation warnings.

For Go the signing subkey was `0E225917414670F4442C250DFD533C07C264648F`. All five `KEYEXPIRED` timestamps matched older subkeys. The primary and actual signing subkey were valid at signing and verification. A control using only the Bazel key returned `NO_PUBKEY`. Pairing the 20 August rustfmt signature with the identically named 15 August XZ archive returned `BADSIG`.

These results cover the selected bytes under the stated keys. They do not establish which cache entries the build used, authenticate other dependencies or reproduce a compiler build.

### Signed packages and offline environment

Using Debian's installed archive keyring (2025.1), verify each InRelease with `gpgv`, check the signed codename and dates, then match the **uncompressed** `main/binary-amd64/Packages` bytes to the signed SHA-256. The hashes below differ from the compressed index hashes above. The security suite also rotated. Its new signed record was valid until 7 January 2027 at 13:10 UTC.

| Suite | Packages used | InRelease SHA-256 | Packages SHA-256 |
| --- | ---: | --- | --- |
| trixie | 156 | `bfacad4ca61899ce20d4a0d439f29339f66541561b67506364efb88e27dee870` | `2efd6103f013081f8118f4c9f228739bc97bff2e4e1de496f80458c7e72a24ac` |
| trixie-security | 14 | `680d89096c5edc98cf0d88192fff7e864d914e6b105409f1f0f20bbf23f9b782` | `2d6c28d5266589a8945446811c8cd00df6f305cfa66e85510694337e37938d82` |

All 170 archive hashes and the package names, versions and architectures from `dpkg-deb` matched both the indexes and [inventory](debian.tsv). The test root used extracted package files, local account and device setup, and explicit tool links including `cc` to GCC and `awk` to mawk. All [11 native tool hashes](native-tools.tsv) matched. The host ran Linux 6.12.123 with the pinned 6.12.122-1 headers inside the root. The host kernel and initial Debian trust root remain external inputs.

The disconnected chroot used loopback, six CPUs, a 48 GiB memory limit, an empty home with vendored Cargo configuration, `LC_ALL=C`, `TZ=UTC` and umask 022. The [public checks](../../BUILD.md#public-checks) passed at `181316243ae9239f2566fa8cb211d3371bd1528a`. Cargo metadata reported 47 packages. With only the 240 downloaded objects from Bazel's `content_addressable` directory and fresh output roots, Rattle matched the 20,575-label digest above. Fetch found 12,147 targets with zero build actions.

### Package dependencies and OS limits

The 170 packages satisfy their explicit dependency groups in an offline model. The set covers 14 of the 22 package names marked `Essential: yes` in the trixie index above. The eight absent names are `base-passwd`, `bsdutils`, `dash`, `hostname`, `init-system-helpers`, `ncurses-base`, `ncurses-bin` and `sysvinit-utils`. This comparison by name does not identify which of their files a particular build needs.

The second host checked the model in two ways without network access.

1. Match each inventory row to the signed package indexes by suite, name, version, architecture and archive SHA-256. Use `apt_pkg` 3.0.4 to parse alternatives and compare versions against the selected packages and their `Provides` entries. Count each group of alternatives once. All 61 `Pre-Depends` and 425 `Depends` groups had a match. Removing `libc6` from the model left 131 groups unsatisfied.
2. Read the control fields of the verified archives with `dpkg-deb -f`. In a scratch status file, mark each package as `install ok installed`. Point APT at that file with empty source lists, separate state and disabled cache files. Run `apt-get -s check`. It returned 0 for all 170 records and 100 for the 169-record copy without `libc6`. The latter reported the unsatisfied `bash` pre-dependency on `libc6 (>= 2.38)`.

Both checks use APT semantics. Neither installs packages, runs maintainer scripts, verifies configuration order or boots the extracted root. A complete OS reconstruction still needs an independently provisioned base system and a record of the host inputs used for the build.

The [offline root comparison](ROOT.md) found all 14,948 extracted package paths and 52 additional paths in the unmounted test root. It records the file, link and mode checks, the local additions and the mounts used during the earlier checks. A [native tool check](ROOT.md#which-native-tools-need-local-links) found nine of the eleven pinned commands directly in the extracted tree. Adding two local links made all eleven available for version queries.
The [script interpreter check](ROOT.md#script-interpreter-paths) found 75 requests for a missing `/bin/sh` and one for a missing `/usr/bin/awk`. The prepared copy resolved all 180 interpreter paths without running the scripts.
The [ELF check](ROOT.md#elf-interpreter-paths) covered the remaining 307 executable file paths. All 303 requests for a loader resolved inside the original package tree. Four files had no interpreter header.
The [direct dependency inventory](ROOT.md#direct-elf-dependencies) found candidates with matching names for all 53 direct library names. Runtime selection remains open.
The [transitive check](ROOT.md#transitive-elf-dependencies) found 29 further names and matching candidates for all 82 names in the same directory.
The [ELF version check](ROOT.md#elf-version-requirements) matched all 180 requested library and version pairs.
The [symbol check](ROOT.md#versioned-elf-symbols) found a candidate export for each of 35,752 versioned imports, including 397 weak imports.
The [unversioned check](ROOT.md#unversioned-elf-symbols) found one candidate for each of 4,233 global imports. All 1,230 weak imports lacked a candidate within the importing object's dependency graph. Runtime binding remains open.

The [Bazel launcher and embedded JDK inventory](bazel-elf/README.md) extends the comparison to tools outside the Debian archives. The package tree supplied candidates for nine direct library names and the embedded JDK supplied four. The location of `libjvm.so` illustrates why a matching name alone cannot predict loading.

The [Rust nightly inventory](rust-elf/README.md) found name matches for 271 of 272 direct dependency entries in the two archive groups. The musl shared standard library requests `libc.so`. The Debian file with that name is a linker script. Whether the build uses this shared library remains open.

### Release recovery and limits

The [release procedure](../../release/README.md#restore-independently) used the [v0.1.0 archive and digest](../../ROADMAP.md#source-release-v010). The packaging commit `07268feb34ba5f0ecec62ea29ab95d770c14a484` and tag commit `82cac78dd0edeba8ee7bd3f606b5d5a2080169b7` have the same Git tree. A second clone of a local checkout can omit the packaging commit when it is reachable only through remote-tracking refs. Fetch that full commit from the public fork before disconnecting and verify both the ID and tree equality.

Offline restoration and applying the RC2 series to a separate upstream checkout produced `0910be818f0d294300395cfba2a0c40d577af4f7`. The complete 59,156-entry inventory and 43 change records matched. The verifier rejected a missing file, edited bytes, an extra file, a changed executable bit and a redirected symlink. After undoing the changes, the tree and archive digest verified again.

**Still open.** An external reviewer must independently repeat the exercise. The second host did not bootstrap the compiler, run either proof kernel, check compiler rejection cases or execute LZ4 or ACL. Private control A binaries, raw logs and proof outputs remain outside the public procedure. A complete OS reconstruction, remaining publisher signatures, component redistribution review and offline execution of every build action remain open. See the [evidence boundaries](../../VERIFICATION.md).

## Future cross-machine comparison

Both baseline bootstrap slots have been used. Apply this procedure only to a separately authorized candidate with recorded changes to binary inputs.

1. Reserve its source ID, version and exact input manifest. Review the source, locks, host image, toolchains, bootstrap commands and expected outputs before starting. Allocate two independent Linux x86-64 machines with AVX2. Assign one as the candidate producer and keep the other comparison-only.
2. Use clean roots without prior compiler, proof or action caches. Record OS, CPU, kernel, native tools, file hashes, paths, locale, time zone, umask, environment, timestamps, memory limits, job counts and network isolation. Keep absolute workspace paths and controlled inputs equal. List every remaining difference.
3. Run the approved bootstrap once per machine offline. Keep logs, exit codes and stage manifests even for a failed run. Require recursive equality of optimized stages 4 and 5 within each run. Never repair results by rerunning a stage or replacing outputs.
4. Compare the Rattle and AnTT executables by hash and byte comparison across machines. For mismatches retain both originals and report differing ELF sections, build IDs, paths and relevant host differences. A normalized comparison can support diagnosis only. Leave any unexplained divergence open.
5. Review the report independently. Require [fresh verification](../../VERIFICATION.md#required-checks) of changed inputs before adoption. Only the designated candidate may advance. Preserve the earlier baseline and its recovery pins.
