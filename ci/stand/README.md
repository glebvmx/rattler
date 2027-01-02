# Fork compiler CI

The source of record for fork compiler work is [glebvmx/rattler](https://github.com/glebvmx/rattler). The first baseline uses the unchanged [source](https://github.com/glebvmx/rattler/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56) and the executables identified by [compiler.sha256](compiler.sha256). [Recover control A](../../RECOVERY.md#restore-control-a) by digest from the private archive. Stop if an input is missing or mismatched. No job may bootstrap a replacement.

## Offline controls

Two sequential cold runs of the upstream bootstrap on Linux amd64 with AVX2 used separate filesystems and network namespaces on one machine. Both used Rust nightly-2026-08-15, vendored dependencies, the same source path and 11 bootstrap jobs. The private input archive SHA-256 is `cd6af40ba8763724de548f7827ae896cb4ffd9d06abe7352412994da299ca46a`.

| Control | Elapsed | Max RSS in KiB per process | Final bytes |
|---|---:|---:|---:|
| A | 2 h 31 min 49.54 s | 7,648,272 | 111,865,824 |
| B | 2 h 35 min 7.53 s | 7,647,268 | 111,865,824 |

The AnTT and first-stage executables matched across runs. Recursive comparisons of stages 2 through 5 matched across runs (630, 837, 837 and 837 files respectively). Each run also matched stages 4 and 5. The final files matched byte for byte. This demonstrates repeatability on this host. The historical package has a different digest. Cross-machine reproducibility, release equivalence and compiler correctness remain open. Keep B as comparison evidence only.

## Two execution boundaries

* GitHub Actions checks ancestry, immutable inputs, the manifest format and Go driver tests. It restores the pinned source bundle, checks the consumer snapshots and reads the latest maintainer status per suite on the exact commit. It never downloads a compiler.
* An operator checks independently reviewed inputs in isolation without GitHub credentials. GitHub does not send jobs or scripts to the stand. Heavy tests and log inspection stay on the stand.

## Attesting the frozen inputs

Confirm the full GitHub head independently. Compare the frozen paths with
the upstream commit and verify the two files in [compiler.sha256](compiler.sha256)
in the retained control A root. With the reviewed checkout at REVIEW, use
the original evidence directories outside Git.

```sh
set -eu
(cd "$CONTROL_A" && sha256sum -c --strict "$REVIEW/ci/stand/compiler.sha256")
(cd "$CONTROLS" && sha256sum -c --strict "$REVIEW/ci/stand/upstream.sha256")
(cd "$LZ4" && sha256sum -c --strict "$REVIEW/ci/stand/lz4.sha256")
(cd "$ACL" && sha256sum -c --strict "$REVIEW/ci/stand/acl.sha256" && sha256sum -c --strict .work/full-e2e.sha256)
```

The [upstream record](upstream.sha256) covers the original pinned compiler,
4,092 standard tests, 307 proof and verdict tests including three cached
results, and the dual-kernel recheck of the verified CLI claim. Inspect the
exit records and axiom reports. The [LZ4 record](lz4.sha256) binds the
[0.1.6 consumer revision](https://github.com/glebvmx/rattle-rnd/tree/cf87893c62ecd02e38afd547baee3639db9272f0),
its stand log, retained test output, external consumer evidence and AnTT
logs. Require all three proof digests, both migration goals, native tests
and differential checks. The external consumer log is historical. Do not
rebuild the release. Neither record proves a fresh bootstrap on this head.

After checking the actual inputs, logs and declared limits, the maintainer
records a commit status outside the stand on that exact SHA. Use context
`rattle/upstream`, `rattle/lz4` or `rattle/acl` and description
`evidence=<SHA-256 of ci/stand/SUITE.sha256>`. Use the appropriate suite
name in place of SUITE. Review new inputs and manifests together. Never
reuse a status on another commit. An absent result, wrong owner, changed digest, rejection or
pending status cannot authorize a merge. Actions considers the most recent
100 statuses and waits up to 45 minutes for a missing or pending result.
Only the final job polls. Each poll checks all three latest verdicts
together. The public matrix uses `inputs-upstream`, `inputs-lz4` and
`inputs-acl` without status access. The original suite commands still
require their own confirmation. Use `final` for a single snapshot or
`await` for the same bounded wait as the protected workflow. Before merging,
require these three contexts directly in the branch rules, in addition
to Baseline integrity and Independent review. A successful workflow by
itself cannot detect a later revocation. Recheck each latest author,
state and evidence hash against the approved head at merge time.

The [ACL record](acl.sha256) covers the [published consumer](https://github.com/glebvmx/rattle-acl-engine/tree/c013d7827a6eb3a6ec6624c62dda8d66d32caed7).
The consumer ran its unmodified `scripts/verify.sh` with no arguments, with
`--go` and with `--netns` before publication. All 187 input files matched
the published tree. GitHub checks the digests of the toolchain policy and
verifier. Inspect the original logs under ACL for the [required outcomes](../../VERIFICATION.md#ci-scope),
including all five expected rejections. Confirm the live compiler digest
in `TestCompilerProvenance`. The historical compiler failed the digest check.

In the retained consumer workspace, verify `.work/e2e.sha256` and
`.work/proofs.sha256` from the ACL evidence directory against the source
and seven generated artifacts. Compare the classifier and wire executables
with their verdicts and reject nonempty axiom lists. Both the compiler
under RATTLE_ROOT and the Bazel copy must match control A byte for byte.
Never override the consumer's digest check or accept classification alone.

## Stand procedure

Use an unprivileged account on a disposable Linux machine with user and network namespaces, Bash, GNU coreutils, util-linux, iproute2 and Go. From the reviewed fork checkout, prepare a new work directory outside Git. Keep the driver outside both roots.

```sh
work=$(mktemp -d)
GOPROXY=off GOTOOLCHAIN=local go test -count=1 ci/stand/*.go
GOPROXY=off GOTOOLCHAIN=local go build -o "$work/stand" ci/stand/main.go
```

Provision two separate trusted Debian amd64 roots at `$work/qa/sysroot` and `$work/replay/sysroot` with the [archived build tools](../../BUILD.md). Use regular directories under the workspace with no nested mounts or hard links across roots. Give the driver exclusive access for the entire run. In each root put a clean Git checkout of the source above in `/work/tree` and the pinned executable in `/work/tree/rattle/build/rattle`. Provide an empty home, writable tmp, proc and mount points for the four devices listed in the driver. Exclude user rc files, prior proof results and shared writable caches.

* QA needs Bazel 9.3.1 at `/usr/bin/bazel`, a private copy of the archived repository cache in `/opt/bazel-cache` and no prior `/work/bazel`.
* Replay needs the retained control A bootstrap workspace with its generated crates, pinned AnTT, Cargo inputs, vendored configuration and Rust under `/opt/rust`. Use an isolated copy. The compact executable archive alone cannot supply the generated crates. Keep QA outputs separate. Only the final recheck mounts the QA output root read-only.

```sh
cd "$work"
./stand inspect
./stand verify
```

Inspection hashes the two compiler copies, AnTT and Bazel. Verification reserves the results directory once. It runs the [upstream commands](../../rattle/README.md) for all ordinary tests, the manual proof and verdict targets, and the verified CLI. It then runs the [independent backend procedure](../../rattle/bootstrap/recheck/README.md) with listing, MIR and both kernels. The listing, AnTT core and proof artifacts are test tools and outputs. The driver never rebuilds the fork compiler. Isolation assumes trusted inputs and a trusted host. A writable chroot does not defend against a hostile compiler.

Record the exact reviewed Git head, source, manifest and driver hashes, timestamps, exit status, test counts and log hashes. Inspect every start, log and finish file under `results/` and the final summary. Resolve missing, skipped, timed-out or failed required tests, unexplained axioms and compiler mismatches before accepting a run. An incomplete run must stay open. Check the existing logs before considering another test. Never restart a bootstrap.

The first control A run used a one-shot supervisor before this reusable driver was extracted. Reuse evidence only for identical verified inputs and commands. Distinguish that run from a run of this driver. The maintainer records the outcome against the reviewed head after independent review. Never publish private logs, paths or credentials. A backend result applies only to its specific claim and trusted assumptions.
