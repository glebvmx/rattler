# Configured forward paths and test execution

On 1 January 2027, Bazel 9.3.1 selected seven of ten candidates on the
isolated Linux x86-64 stand. All seven ran once and passed. Three inputs
were treated as changed without editing the source.

| Input | Selected tests | Results |
| --- | --- | --- |
| [checked.sh](../../rattle/tests/config/checked.sh) | Archive handling in `checked_test` | 1/1 |
| [lexical](../../rattle/tests/language/lexical/src/main.rt) | Comments, raw strings and float syntax | 3/3 |
| [patterns](../../rattle/tests/language/patterns/src/main.rt) | Slice and string patterns and guards | 3/3 |

Each language program ran as a native executable, a baseline-generator
executable and an interpreter test. Both use `proved = False` in their
original BUILD files. These are behavior checks. No proof claim follows.
The controls `tags_test`, `//tests/files/same_file:run_test` and
`//compiler:lemmas_test` had no matching path or execution event.
The [earlier one-test experiment](README.md) is separate.

## Reproducing the reverse-query warning

With the same batch, cache, locking, checked and test flags as
[matrix.sh](matrix.sh), compare the following `cquery` expressions.
For the depth sweep, substitute the indicated integer for N.

| Expression | No warning | Missing-target warning |
| --- | --- | --- |
| `rdeps(deps(//tests/config:checked_test), //bazel:checked.sh, N)` | 0 | 1 and 2 |
| `rdeps(deps(//compiler:lemmas_test), //compiler/antt:specs/Panics.antt, N)` | 1 | 2 and 3 |

The test label was printed even when Bazel reported it missing. The
warning started at the depth that reached the test. The following
controls kept the expression fixed and varied only the loaded universe.

| Expression | Extra universe containing a consumer |
| --- | --- |
| `rdeps(//bazel:checked.sh, //bazel:checked.sh)` | `--universe_scope=//tests/config:checked_test` |
| `rdeps(//compiler/antt:antt_files, //compiler/antt:antt_files)` | `--universe_scope=//compiler:lemmas_test` |

Both controls warned with the default universe. Adding the consumer
removed the warning while preserving each query's output byte for byte.
All ten probes ran zero actions. This isolates a boundary condition in
these graphs. It does not establish the exact internal cause in Bazel
or justify ignoring the warning on other graphs.

## Forward selection

The new query takes the union of one `somepath(candidate, set(inputs))`
per candidate. This asks whether any input is reachable. One path is
enough for membership. It cannot enumerate every affected edge.
The experiment expects a fixed set of seven labels, rejects Bazel query
warnings and passes only the selected labels to `bazel test`. Both stages
use `--nocache_test_results` and the same output root.

* Query took 6.492 s, configured 26,301 targets, issued no Bazel graph
  warning and executed zero actions. The JVM logged a deprecation warning.
* Test took 7.378 s, configured 8,182 targets and executed 95 actions,
  including seven TestRunner actions. Bazel also reported oversized test
  timeouts. Timings are single observations.
* The [checker](selective.go) matched full configuration IDs across
  selection, results and summaries. The test configuration was
  `870fbbda4c91d4a833d8adc255989b88f389dda1e6257b97aef34f42c7d12f5e`.
  The four program labels used a different configuration.
* The checker requires one successful local `processwrapper-sandbox`
  result and summary per label and a successful build exit. The fixed
  fixture excludes sharding, retries, remote execution and multiple
  configurations of one test. The rule-class suffix is specific to this
  pool. Do not use the experiment to skip repository-wide CI.

## Replay and limits

From this directory with Go 1.22 or newer, run the following offline.

```sh
go test -count=1 .
go vet .
go run selective.go testdata/paths.json testdata/events.jsonl
```

The [query projection](testdata/paths.json) keeps label, rule class
where applicable and configuration checksum from each result.
The [event extract](testdata/events.jsonl) contains seven original
results, seven summaries and the build exit. Replay checks consistency.
Only the full retained stream can establish that no other tests ran.

For a stand run, use a clean disposable checkout of the preserved
source at `3237c1496bb7566637d2bacf51c67d8c984d4e56`, a private
populated repository cache, the pinned control A executable at
`rattle/build/rattle`, and the pinned Bazel on PATH. The source
subtree matches `7fd7f1b073e55071fdd07660c09919dd5b6899e0`.
From the disposable `rattle` directory, set WORK to a new absolute
directory outside the checkout, CACHE to the private cache and
EXPERIMENT to the absolute directory containing the checker.

```sh
WORK="$WORK" CACHE="$CACHE" bash "$EXPERIMENT/matrix.sh"
```

The script combines the two stages used on the stand. They ran
separately for inspection before execution. The combined script passed
a Bash syntax check. Go 1.27.5 verified the original stream again
without rerunning the targets. The Bazel compiler copy matched the
input byte for byte. This depends on retained inputs and does not
establish a clean public bootstrap, RC2 parity or full-suite coverage.

| Stand file | SHA-256 |
| --- | --- |
| Full query JSON | `1555c0af2a7e758730f4d08b76e4729789e4dcf19d108ea5f17fe5617be1fa46` |
| Sorted labels | `11a77e6c614d7a1f6be2d45a31c8df915492542b78f922721e7755f1a15c105a` |
| Full event stream | `39c76b33395fdb7ce69b6ce5e3d3d768bfaab942d670218b56b6f975cf9e0e6b` |
| Test stage log | `4c57249d58f79db451a07d6ba969e713e466053360671d81a9d479b9ae7703d1` |
