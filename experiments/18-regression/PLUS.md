# Qedran 0.1.1-rc.1 compatibility procedure

Use only after reviewing the [candidate QA receipts](../candidate/qa/)
and both matching bootstrap outputs. This is a procedure, not a result.
Keep the original builds, Git objects and input snapshots read-only. Use a
clean offline Linux amd64 environment with no credentials, a private home,
Go 1.27.5, Bazel 9.3.1 and the exclusive stand lock. Record the exact
driver commit and candidate pins, one intent per step, stdout, stderr,
exit status and artifact hashes outside the disposable checkout. Inspect
each result before the next step. Never retry an existing intent blindly.

Bind the same persistent candidate ledger at `/evidence` on each run.
Provision its compiler SHA-256 directory once. Verify the mount against
the original reservation before every step. Each test exclusively creates
one subdirectory (`cli`, `network`, `nos` or `benchmark`) under that digest.
Reconcile any existing directory with the operator's intent, exact SHA,
processes and logs. Do not change the mount or delete a receipt to retry.
Require both a fresh named pass with exit zero and a finish receipt.
Never infer success from a receipt alone.

For each candidate build the [driver](plus_consumers_test.go) overrides
the AnTT source repository with a copy of the verified executable. It
queries the configured dependencies before building, rejects Rust or
Cargo actions and checks for the compiler copy rule. Review the saved
`aquery.log` and `build.log`, command arguments and `execution.json` per
target group. Match action owners and outputs against the graph and
inspect cache hits before attributing execution. An analyzed dependency
alone provides no execution evidence.

Use the [candidate binary pin and tree](plus_test.go). Set these absolute
paths before running individual commands from the reviewed checkout.

- `CANDIDATE_PLUS` contains `rattle/build/rattle` and
  `rattle/build/cargo/release/antt` from the matching pair.
- `SOURCE_GIT_DIR` contains the staged Git tree
  `2c5a0f9d04ec4736c6e705c6a2e578acd03a5333`. Verify it with
  `git --git-dir="$SOURCE_GIT_DIR" cat-file -t 2c5a0f9d04ec4736c6e705c6a2e578acd03a5333`.
  Require `tree`. Keep the checkout free of previous proof artifacts.
- `CONSUMER_DIR` holds the retained [matrix inputs](CONSUMERS.md) for
  ARP, IP Prefix, STP, ACL and Switch, the common lock and both Switch
  dependency archives. Use only existing offline copies. Give each step
  a private writable `BAZEL_REPO_CACHE` copied from the verified snapshot.
- `TMPDIR` is private, canonical and outside `/tmp`. Use fresh Go caches.

```sh
cd experiments
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS=''
```

## Disposable installation and commands

```sh
go test -count=1 -v -tags=stand,plus -run '^TestCandidatePlusCLI$' ./18-regression
```

Require the named pass. The test copies the pinned executable to an empty
layout, recreates the checkout links, resolves both links to that copy and
checks its digest before and after all 16 CLI invocations. It never writes
a system prefix. This covers an unpacked executable and its links only.

## Network libraries

```sh
go test -count=1 -v -timeout=2h -tags=stand,plus,consumers -run '^TestCandidatePlusConsumers$' ./18-regression
```

Require all ten source and package subtests and 43 output records.
The [selection](matrix_test.go) covers 33 source targets, five released
entry points and five new clients. These are code builds. Separate action
cache hits from actual execution and keep the older A and RC2 measurements
unchanged. No LZ4 repository or full consumer proof suite is selected.
The two pinned [compatibility checks](../../VERIFICATION.md#compatibility)
still require their own candidate evidence.

## NOS replay

Set `NOS_GIT_DIR` to a read-only copy containing
[the reviewed NOS input](https://github.com/glebvmx/qedran-nos/tree/595056dac116afce12a01086a051eee498b93810/replay).
The persistent `nos` reservation retains its graph and execution log.

```sh
go test -count=1 -v -timeout=75m -tags=stand,plus,consumers -run '^TestCandidatePlusNOS$' ./18-regression
```

Inspect the retained Bazel log and outputs, the executable and verdict
comparison, the absence of a verdict axiom list and all five named trace
comparisons. Compare all 15 recorded library digests to their archive
manifests separately. Investigate any difference before acceptance. The
candidate changes the compiler input. No historical digest is replaced.
The [test](plus_nos_test.go) uses the pinned AnTT override to prevent a
rebuild. It does not establish independent kernel replay, a queue theorem,
a new packet engine, an image build or guest networking.

## Candidate benchmark

Use the [generated code fixture](../16-subtract/README.md#measure-generated-code)
only on the candidate. Set `BENCH_CPU` to one allowed logical CPU. The
[driver](plus_bench_test.go) checks ten boundaries and the output of each
100-million-iteration run. Inspect the retained executable and disassembly
with `objdump -d -M intel` before interpreting any performance effect.

```sh
go test -count=1 -v -timeout=75m -tags=stand,plus,consumers -run '^TestCandidatePlusBenchmark$' ./18-regression
```

Retain the first three warmups separately. Report elapsed nanoseconds and
peak child RSS in KiB for rounds 4–13. The figures include taskset,
startup, scheduling and output. They cannot establish a cross-host speedup.
