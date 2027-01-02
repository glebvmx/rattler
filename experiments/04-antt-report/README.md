# RND-04. Compare AnTT process and report results

This experiment uses the idea of [rattlelang's report fixtures](https://github.com/rattlelang/rattle/commit/b9e6c441a16cd209525b50d9feaaaf78601d438f) (Apache-2.0). The Go code and fixtures are local. They follow the [project report format](../../antt/docs/tooling.md#a-projects-check-as-json-as-built) in the Anthropic baseline. No upstream sources change.

Run from this directory. The Go tests use synthetic reports only. Run the second command on the isolated stand with a verified, read-only copy of control A.

```sh
export GOPROXY=off GOTOOLCHAIN=local
go test -count=1 *.go
go run main.go "$CONTROL_A/rattle/build/cargo/release/antt"
```

The runner verifies the AnTT digest against the control A pin and calls both commands with caches disabled and one thread. Keep the fixtures unchanged during the run. For these single-module projects, both process statuses must equal the JSON status and both project and module verdicts must agree.

All four cases matched on the [control A executable](../../ci/stand/compiler.sha256). Each pair below shows the observed `check` and `report` exit statuses.

| Project | Exits | JSON verdict and observation |
|---|---|---|
| identity | 0 / 0 | `accepted` with one declaration checked by the kernel and clean trust |
| wrong | 1 / 1 | `rejected:user` with a type mismatch in `keep` |
| hole | 1 / 1 | `rejected:user` with one declaration containing a hole |
| identity with a one-step limit | 3 / 3 | `step-limit`, proof outcome undetermined |

The runner exits successfully only when all four observations match. It checks the process results, project and module verdicts, caught failures, cache write errors, library scope and non-module files, early stops, module counters, declaration errors and reported trust. A second diagnostic in these fields fails the experiment even when the expected error is present. This comparison assumes the pinned tool produces its documented schema. It does not validate arbitrary JSON producers or recompute summary statistics. Exit zero from AnTT can include holes or axioms. Synthetic cases cover those verdicts without granting any extra assumptions.

The trusted inputs include the reviewed fixtures, the pinned executable, the host and the command environment. Both commands share AnTT's frontend and kernel. Agreement checks the reporting contract and provides no independent kernel assurance.
