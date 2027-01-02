# Six libraries on Control A and RC2

The [Go suite](consumers_test.go) asks two independent questions. Can each
compiler generate code from all the selected source targets? Can an external
client use the library as its publisher shipped it?

| Library | Source | Targets | Release | Tag commit | Package files |
|---|---|---:|---|---|---:|
| ARP | [e361ca91](https://github.com/glebvmx/arp/tree/e361ca91321cf959c46e15acbadce9c2321b52b6) | 1 | [v1.4.0](https://github.com/glebvmx/arp/releases/tag/v1.4.0) | [e361ca91](https://github.com/glebvmx/arp/tree/e361ca91321cf959c46e15acbadce9c2321b52b6) | 173 |
| IP Prefix | [e4432efd](https://github.com/glebvmx/ip-prefix/tree/e4432efdfe799a2938c18789167c57cde35edbb0) | 6 | [v0.6.5](https://github.com/glebvmx/ip-prefix/releases/tag/v0.6.5) | [e4432efd](https://github.com/glebvmx/ip-prefix/tree/e4432efdfe799a2938c18789167c57cde35edbb0) | 181 |
| STP | [b8472dd3](https://github.com/glebvmx/stp/tree/b8472dd37f224a334d40cd59d39e02beace81ec2) | 14 | [v0.10.0](https://github.com/glebvmx/stp/releases/tag/v0.10.0) | [d36007bd](https://github.com/glebvmx/stp/tree/d36007bd3e5a797e890fcc9c6672adee6c872787) | 192 |
| ACL | [9576cb7e](https://github.com/glebvmx/acl-engine/tree/9576cb7ea1ffe3f1bb0ff7f697ac4f4aa600e678) | 1 | [core-v0.0.4](https://github.com/glebvmx/acl-engine/releases/tag/core-v0.0.4) | [9576cb7e](https://github.com/glebvmx/acl-engine/tree/9576cb7ea1ffe3f1bb0ff7f697ac4f4aa600e678) | 13 |
| Switch | [a5383bb1](https://github.com/glebvmx/l2-switch/tree/a5383bb13274c3e40dfbdfea77b8f4fa2404b382) | 11 | [v0.1.11](https://github.com/glebvmx/l2-switch/releases/tag/v0.1.11) | [fc489b89](https://github.com/glebvmx/l2-switch/tree/fc489b89c1743c26d6d8993af1f19496a25aa110) | 144 |
| LZ4 | [c7f364ca](https://github.com/glebvmx/rattle-rnd/tree/c7f364cad6d2a035d8598826878709864da002af) | 3 | [v0.1.7](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.7) | [6f380435](https://github.com/glebvmx/rattle-rnd/tree/6f380435b3feea960158384f89211cbb3f9a83fe) | 16 |

The [matrix](matrix_test.go) pins each full revision, tag, archive name,
SHA-256, target list and client body. These are dated selections. STP,
Switch and LZ4 have distinct source and release revisions. Review each
update against the publisher's source and release separately.

## Recorded run

The [tested driver](https://github.com/glebvmx/rattler/tree/50652c1d3a79a99937b92a1385098ba2b9c5fc8b/experiments/18-regression)
ran on 31 December 2026 UTC in a fresh, disconnected Linux x86-64 guest
with 6 vCPUs, 48 GiB of RAM, an 80 GiB root disk, Go 1.27.5 and Bazel 9.3.1.
The input image was identical to attempt 4. Only the guest disk capacity
changed. The full `TestConsumers` run passed in 907.54 seconds.

| Result | A | RC2 |
|---|---:|---:|
| Source library targets | 36/36 | 36/36 |
| Published library entry points | 6/6 | 6/6 |
| Fresh client modules compiled against those entry points | 6/6 | 6/6 |
| LZ4 decoder tests executed | 1/1 | 1/1 |
| LZ4 migration proof targets built | 1/1 | 1/1 |

The [output table](outputs.tsv) records one interface and one object
digest per target. Each compiler has 36 source, six package and six
client rows. The client label is local to its repository's test module.
Package labels use the module names declared by those clients.

* All 94 pairs of digests captured before attempt 4 stopped matched the
  corresponding pairs in this run. These are same-host observations.
* Within each compiler, five of six source entry points matched their
  packaged counterparts for both files. Switch differed. The
  [source revision](https://github.com/glebvmx/l2-switch/blob/a5383bb13274c3e40dfbdfea77b8f4fa2404b382/bridge/src/lib.rt#L218)
  adds bridge operations including `flush_commands` beyond release v0.1.11.
* Across compilers, all 36 source interfaces and all 36 source objects
  differed in bytes. Each consumer used its own profile's compiler and
  dependencies throughout. No test exchanged intermediates between
  profiles or measured general ABI compatibility.

### LZ4 migration evidence

Both builds of `//migration:proofs` succeeded. These are SHA-256 digests
of the resulting `bazel-bin/migration/compat.*` files.

| Compiler | Output | SHA-256 |
|---|---|---|
| A | `contracts` | `f2597f19ddbf153dbc28d807793d1376befd55557e01665054cb0f253f50be82` |
| A | `theorem` | `4ea08b8805671dd0c89f7f68ef8fcf98890429e1c4aa3f30a9ebb8948261dcdf` |
| RC2 | `contracts` | `a1bf6f0ad4e027a7e1553a31f6a6fb40a39287c22d6edbcdade9047d035c9992` |
| RC2 | `theorem` | `4696093a7efe548c09c94040ea1e67aae8f6022257d6ef5349e4540b1be9103d` |

The selected proof target checks the migration model. No independent
dual-kernel replay or full proof run for all six libraries was performed
as part of this experiment.

## What runs

* **Source** checks out each full Git tree with a temporary index. It
  builds 36 library targets per compiler with `--output_groups=code`.
  Two of the three LZ4 targets are test-only libraries. Code generation
  alone gives no proof or execution result.
* **Package** verifies the archive SHA-256, resolves its tag to the
  pinned commit and compares the extracted file names and bytes with
  `git archive`. ACL publishes a core subset, so its comparison selects
  only the two Bazel files, license, source, specifications and proofs.
  Each fresh root module declares its dependency, overrides the module
  path with the extracted package and builds a client against the public
  target. This checks visibility and type checking for the selected API.
  The clients generate code without running it. This path exercises
  local module consumption, leaving live registry resolution untested.
* **LZ4** runs `//ci:decode_test` with cached test results disabled and
  builds `//migration:proofs` separately. The latter checks compatibility
  with the 0.1.4 model. Both steps use the source checkout. The
  [publisher's export rules](https://github.com/glebvmx/rattle-rnd/blob/6f380435b3feea960158384f89211cbb3f9a83fe/.gitattributes)
  deliberately omit the lock, CI and migration code. The
  [registry provenance check](https://github.com/papaonlegs/rattle-registry/blob/09a608b484460ae8ecac1c8de3acf8c121e62eb7/SECURITY.md#L26)
  compares the package with the upstream export. Never add files to that
  package to make a source test run.

Require successful Bazel exits and unchanged lock and compiler bytes.
All six code outputs per target must be nonempty. Record SHA-256 for
interfaces and objects, and for the migration contracts and theorem.
Matching outputs describe these inputs only. The experiment makes no
general ABI or interchangeability claim. Keep [baseline evidence](../../VERIFICATION.md#ci-scope)
and the full consumer proof suites separate.

## Prepare the inputs

Use a trusted preparation host and a disposable Linux x86-64 VM without
network access or credentials. Provision Git, GNU tar, diffutils, coreutils,
Bazel 9.3.1, Go and a C toolchain. Allow 80 GiB of guest disk for the
OS, compiler trees, Bazel action cache and proof outputs. Start with the [native setup](README.md#native-programs-and-c-abi)
and the same six compiler and core pins. Preserve the sibling AnTT tree.
Do not bootstrap a compiler to fill a missing input.

The [matrix](matrix_test.go) fixes the local filenames used by the
[driver](consumers_test.go). Keep them when fetching from a renamed project.

| GitHub repository under `glebvmx` | Bare repository in `CONSUMER_DIR` |
| --- | --- |
| `arp` | `rattler-arp.git` |
| `ip-prefix` | `rattler-ip.git` |
| `stp` | `rattler-stp.git` |
| `acl-engine` | `rattle-acl-engine.git` |
| `l2-switch` | `rattler-switch.git` |
| `rattle-rnd` | `rattle-rnd.git` |

1. Start with an empty `CONSUMER_DIR`. For each row, create the bare
   repository in the right column. Fetch the source SHA and release tag
   from `https://github.com/glebvmx/<name>.git` using the name in the
   left column. Keep the tag under
   `refs/tags/<tag>`. Obtain each named asset from the publisher's
   release. Place the original archives next to the bare repositories.
2. Include the pinned Switch dependencies
   [STP 0.1.0](https://github.com/glebvmx/stp/releases/tag/v0.1.0)
   and [ACL 0.0.2](https://github.com/glebvmx/acl-engine/releases/tag/v0.0.2),
   plus the [LZ4 0.1.4 model](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.4).
   The driver validates the three asset digests before use.
3. Export the common consumer lock from the pinned LZ4 **source** as
   shown below. Only the ACL source checkout lacks its own lock. Use
   the common lock there and in the temporary client roots. Leave
   every release module untouched.
4. Copy the [portable Bazel cache](../../docs/inputs/PUBLIC.md#resolve-both-consumers-offline)
   with its 248 payloads and 16 empty identity markers. Verify the
   contents before the VM starts. Keep the input snapshot read-only
   and give the VM a private writable cache copy.

```sh
cd "$CONSUMER_DIR"
git --git-dir=rattle-rnd.git show c7f364cad6d2a035d8598826878709864da002af:MODULE.bazel.lock > MODULE.bazel.lock
echo 'd27c0baad0207070a6e24a86d7eca7ea514d02cc7938c37bd2981ca037b10665  MODULE.bazel.lock' | sha256sum --strict -c -
```

For a fresh copy, verify the digest of the sorted payload names and
marker paths, then verify every payload against its own name. Run the
following from the cache root with Bash and GNU tools.

```sh
set -euo pipefail
cd content_addressable/sha256
test "$(find . -type f | wc -l)" = 264
test "$(find . -name file -type f | wc -l)" = 248
find . -mindepth 2 -maxdepth 2 -name file -type f -printf '%h\n' |
  cut -c3- | LC_ALL=C sort | sha256sum |
  grep -F '300b5a9359db2091a38908b74ba4d498729bcddca829d0fe1f0b4a06c98c4738'
find . -type f -empty -name 'id-*' -printf '%P\n' | LC_ALL=C sort |
  sha256sum | grep -F '354f8b67e297d4eddb3a3afd4677df652bf10313b910234c89fec368c74424e4'
for path in */file; do printf '%s  %s\n' "${path%/file}" "$path"; done |
  sha256sum --quiet --strict -c -
```

## Run offline

Use absolute paths. Keep the temporary root outside `/tmp` because the
Linux sandbox mounts a private `/tmp` over external module paths.
Use a fresh writable working directory and one unprivileged process.
Run from the fork checkout with the four control directories,
`CONSUMER_DIR`, `SOURCE_GIT_DIR` and `BAZEL_REPO_CACHE` exported.

```sh
cd experiments
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off
export TMPDIR=/work/tmp
mkdir -p "$TMPDIR"
go vet -tags=stand,nativeabi,consumers ./18-regression
go test -count=1 -v -timeout 58m -tags=stand,nativeabi,consumers ./18-regression
```

The native ABI tests use independent output roots. The consumer cases
share a fresh Bazel disk cache only within one compiler profile. Downloads
are disabled and lockfile changes fail. The default public Go suite checks
the inventory shape and rejection of missing, altered and empty files
without needing private executables.

## Setup experiments

| Attempt | Evidence | Outcome |
|---|---|---|
| 1 | [Checkout](https://github.com/glebvmx/rattler/tree/2fb34c0914155c6b0a4514b81f1b94e686847625), exploratory shell driver | All 12 source builds stopped before code generation. Ten stopped on a missing registry descriptor. In both LZ4 cases, exporting the module omitted the lock and test trees. |
| 2 | [First Go driver](https://github.com/glebvmx/rattler/tree/ff270a23aa1afade4e2bba3f0b4a952a7a235583/experiments/18-regression) | The full Git trees and portable cache resolved the earlier input errors. Seven cases failed to copy the compiler from an external module under the sandbox's private `/tmp`. Stopped during the eighth case. |
| 3 | Same Go driver, `TMPDIR=/work/tmp` | A generated code for all 36 source targets. Stopped during decode to replace the direct package checks with actual downstream clients and reject empty artifacts. No complete matrix result. |
| 4 | [Client checks](https://github.com/glebvmx/rattler/tree/50652c1d3a79a99937b92a1385098ba2b9c5fc8b/experiments/18-regression), 16 GiB guest disk | Generated code for 72 source targets across both compilers and 11 client results. The disk filled during the standard library proof for A's LZ4 decoder. Migration could not start successfully. Stopped during RC2 decode. No execution or proof pass. |

The first run used the 240-payload Rattle cache. Of 198 consumer registry
entries, only `bazel_registry.json` was absent. Its pinned SHA-256 is
`8a28e4aff06ee60aed2a8c281907fb8bcbf3b753c91fb5a5c57da3215d5b3497`.
The corrected input is the portable consumer cache. No package was
repacked and no compiler was rebuilt.
