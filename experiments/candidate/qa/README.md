# Offline QA of the staged compiler candidate

## Diagnostic profile

For Qedran 0.1.1-rc.1 apply [plus.patch](plus.patch) after the two
historical overlays below, before compiling or testing the final driver.
Use the same Git flags and record all three patch digests. The extra
overlay requires tree `2c5a0f9d04ec4736c6e705c6a2e578acd03a5333`
from `candidate -plus` and rejects the RC2 compiler in all three modes.
Use this tree in both checkout checks instead of the RC2 tree.

Before copying either binary, validate both [bootstrap](../boot/README.md)
receipts, log digests and fixed points. Require the two final compilers
to match byte for byte. Supply their common SHA-256 from the independent
receipts and retain the original AnTT pin. The driver rejects known
older compilers, but that alone cannot authenticate the new digest.
Record the CLI diagnostics separately. Keep the baseline statuses tied
to control A throughout.

## Historical RC2 setup

The [profile patch](candidate.patch) applies only to a private copy of
the pinned Rattler stand driver. The original driver and its manifest
remain the baseline. The commands below select RC2. Its additional
[patch](rc2.patch) pins the combined tree and rejects the RC1 compiler
digest. For inspection of the older profile alone, omit this second
patch and check the [RC1 tree](../boot/). Follow its isolation requirements for a fresh,
exclusive workspace, trusted sysroots and private evidence.

## Prepare on the stand

Use absolute paths. The reviewed checkout is `REVIEW`, this directory is
`PROFILE`, and the disposable workspace outside Git is `WORK`. Verify
the profile and its provenance independently before use.

```bash
set -euo pipefail
umask 077
cd "$REVIEW"
sha256sum -c --strict "$PROFILE/inputs.sha256"
mkdir "$WORK/driver"
mkdir -p "$WORK/driver/ci/stand"
cp ci/stand/{main.go,main_test.go,compiler.sha256} "$WORK/driver/ci/stand/"
cd "$WORK/driver"
git apply --unidiff-zero --no-index --check --whitespace=error-all "$PROFILE/candidate.patch"
git apply --unidiff-zero --no-index --whitespace=error-all "$PROFILE/candidate.patch"
git apply --unidiff-zero --no-index --check --whitespace=error-all "$PROFILE/rc2.patch"
git apply --unidiff-zero --no-index --whitespace=error-all "$PROFILE/rc2.patch"
export GOPROXY=off GOTOOLCHAIN=local GOENV=off GOWORK=off
go test -count=1 ci/stand/*.go
go vet ci/stand/*.go
go build -trimpath -o "$WORK/stand" ci/stand/main.go
sha256sum "$PROFILE/candidate.patch" "$PROFILE/rc2.patch" ci/stand/* "$WORK/stand"
```

Stage the reviewed changes in the index at `/work/tree` in each sysroot.
Check both isolated checkouts before any test. Preserve the base commit.

```bash
set -euo pipefail
test "$(git rev-parse HEAD)" = 3237c1496bb7566637d2bacf51c67d8c984d4e56
test "$(git write-tree)" = 0910be818f0d294300395cfba2a0c40d577af4f7
git diff --exit-code --
others=$(git ls-files --others --exclude-standard)
test -z "$others"
```

Each isolated step also reads the pinned tree into a fresh Git index,
independent of the original index's stat cache and skip flags. Only the
build directory and Bazel output links into `/work/bazel/` are expected
outside the tracked tree. Provision the build directory separately as
described below.

* Start each `rattle/build` with only the independently pinned candidate
  `rattle` from its single build. Add two retained executables to replay
  under `rattle/build/cargo/release`. The SHA-256 for `antt` is in
  `ci/stand/compiler.sha256` and the SHA-256 for `antt-core` is
  `610bdd7ae001a945a52f2b4cb34c5cefafabdbf77dacbf0976edfeb58a7dca0a`.
  Exclude previous generated crates, listing, MIR and proof results.
* In QA provide the reviewed Bazel, its private repository cache and
  `/usr/local/bin/cache-plan` built from the Go source named in
  [inputs.sha256](inputs.sha256). The ordinary Bazel tests still include
  Rust test dependencies. The independent replay uses its own pinned
  AnTT and antt-core with no Cargo build.
* Pass both binary SHA-256 values from trusted records. Never derive
  expected values from installed copies during verification. `inspect`
  checks isolation, required files, pins and freshness. Each verification
  step checks the source identity inside its own namespace.

```bash
cd "$WORK"
./stand inspect "$CANDIDATE_SHA256" "$CACHE_PLAN_TOOL_SHA256"
./stand verify "$CANDIDATE_SHA256" "$CACHE_PLAN_TOOL_SHA256"
```

## Optional archive pause

Choose `verify-pause` in place of `verify` before starting the single
run. After a successful `test //...`, the live supervisor writes
`results/archive.ready` with the timestamp and upstream log digest.
Check that step and archive only disposable `bazel-bin/tests/` outputs
if needed. Work within the actual QA sysroot. Its absolute Bazel
symlinks are meaningful only inside that root. Preserve test logs, all
inputs, the rest of the output root and the action cache. In particular,
keep the test dependencies of `//compiler:verdicts`, including
`alignment/realign`, `deep`, `generate`, `random` and `programs/vec`.
Check the configured dependency graph before selecting outputs. Keep
anything whose use is uncertain. Compare the archive with the originals
and record its digest before retiring scratch copies. Allow for the
remaining outputs and the 45 GiB check before each step. The driver performs no
automatic cleanup. Signal the same supervisor atomically after checking
the active run and its marker.

```bash
test ! -e results/archive.continue
cp results/archive.ready results/archive.tmp
mv -T results/archive.tmp results/archive.continue
```

The supervisor checks the marker and rechecks mount separation and tool
pins. It retains all earlier start, log and finish files. A stopped process
or incomplete log requires investigation. The marker cannot restart a job.

## Scope of the replay

Require `test //...`, `test //compiler:proved //compiler:verdicts` and
`build //compiler/cli/verified` on the same QA output root. The configured
`RattleVerdict` query runs there using the same offline flags. QA retains
the raw query privately.

The pinned RND-02 plan contains 566 ordered cache paths for the verified
CLI. The original full CI replay also included the three test logic
directories produced by the test suites. The retained control comparison
identified 5,247 additional items in that scope. Item counts vary with
inputs and cannot replace checking the proof.

Both roots first validate the 566-entry plan, then insert each required
test cache after its base, preserving the original C locale order under
`compiler/`. The pairs are `backend_logic` and `backend_test_logic`,
`front_logic` and `front_test_logic`, then `logic` and `test_logic`.
The other 562 entries follow unchanged. Require 569 directories and
identical ordered QA and replay lists. `TestFullLogic` checks the full
order and rejects missing or redirected directories, reordered bases
and a truncated list. The standalone graph helper remains unchanged.

In the independent replay root, the staged `bootstrap/steps.sh` function
`generate_sources` runs in a subshell with the retained AnTT. It generates
the tables, logic hashes and compiler source hash. `listing.sh` builds
the listing test tool using the reference front end on this source.
`mir.sh` then feeds the same staged source to that listing to produce
`verified.mir`. Neither step sees QA outputs. Only the final step mounts
QA's Bazel output root read-only and compares all three generated files.
Both sides must be distinct regular files at their exact canonical paths.
It requires the configured cache plan, the same listing and MIR, both
kernels and the existing no-axiom checks for the verified CLI claim.

Inspect every exit status, failure, timeout, exclusion, cached result
and axiom report. Keep logs and hashes private for independent review.
A summary alone cannot authorize adoption or a release. The verified CLI
claim does not establish correctness of the candidate executable, the
trusted reference front end, or any downstream consumer.
