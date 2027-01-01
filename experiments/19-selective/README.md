# Qedran selective Bazel tests

See the [ten-candidate follow-up](MATRIX.md) for the reverse-query
warning, forward selection and full configuration checks.

The [shared input experiment](SHARED.md) traces ten new test results
to one library and checks a separate query with no matching tests.

On 1 January 2027, one source input selected one test out of two on an
isolated Linux x86-64 host. Bazel actually ran the selected test. The
result only covers this pair and this input.

## Inputs

The [preserved source](../../UPSTREAM.md) at
`3237c1496bb7566637d2bacf51c67d8c984d4e56` supplied the
`rattle`, `antt` and `x86-model` directories. Their Git trees match
`737b89aa6d308e03fb97986aecc89b33857f2754`. The input was
[Panics.antt](../../rattle/compiler/antt/specs/Panics.antt).
We treated it as potentially changed without modifying it. The test
uses [a shell check](../../rattle/compiler/lemmas_test.sh) for conventions
on imports and trusted declarations. It does not invoke either proof
kernel or compile a new compiler.

The host had Bazel 9.3.1, an isolated output directory, a private copy
of the verified repository cache and no external network. The cache
is a prerequisite. This was not a public bootstrap or an RC2 run.

## Selection and execution

[run.sh](run.sh) is the exact script used for the initial query and
the only test invocation. From a fresh disposable copy of the source,
with Bazel on PATH, set CACHE to the absolute path of the populated
private cache and WORK to a new absolute path outside the source tree.
Set EXPERIMENT to the absolute path of this directory.

```sh
cd rattle
export WORK CACHE
bash "$EXPERIMENT/run.sh"
```

The query intersects the candidate tests with the reverse dependencies
of the input inside their configured dependency graph. It fails closed
unless it returns just the expected test. Bazel resolves the runfiles
for that target. No other test is passed to the test command.

| Stage | Observation |
| --- | --- |
| Initial cquery | 26,288 configured targets, zero actions. Only `//compiler:lemmas_test (3c1365e)` selected. |
| Test with cached results disabled | 19,133 configured targets, seven actions. One test executed and passed in 1.530 s under `processwrapper-sandbox`. |
| Configuration check | Repeating the selection with the test flags and explicit universe returned `//compiler:lemmas_test (870fbbd)`. Zero actions. |
| Dependency check | The positive path went through `//compiler/antt:antt_files (0714b40)`. The control query returned an empty result. Neither query ran tests. |

Both reverse queries warned that the selected target was missing from
the graph despite printing it. The first query also omitted
`--nocache_test_results`, so its configuration ID differs from the test.
We checked both dependency paths independently with the test flags.
The second selection and positive path match the short prefix of the
test configuration. This is evidence for the observed pair only.
Investigate the graph warning before relying on reverse queries for
wider selection.

### Analysis checks after execution

Run from the same directory with the same environment. These queries
do not execute the test again.

```bash
query() {
  bazel --batch --nosystem_rc --nohome_rc --output_user_root="$WORK/out" cquery \
    --repository_disable_download --repository_cache="$CACHE" --lockfile_mode=error \
    --jobs=6 --define checked=off --nocache_test_results --output=label "$@"
}
query --universe_scope=//compiler:lemmas_test,//tools/float-constants/tests:listed_test \
  'let pool = set(//compiler:lemmas_test //tools/float-constants/tests:listed_test) in $pool intersect rdeps(deps($pool), //compiler/antt:specs/Panics.antt)'
query 'somepath(//compiler:lemmas_test, //compiler/antt:specs/Panics.antt)'
query 'somepath(//tools/float-constants/tests:listed_test, //compiler/antt:specs/Panics.antt)'
```

```text
//compiler:lemmas_test (870fbbd)
//compiler/antt:antt_files (0714b40)
//compiler/antt:specs/Panics.antt (null)
```

## Execution evidence

[Three original Build Event Protocol records](events.jsonl) contain
the sole test result, summary and build exit. Compare the label and
configuration in the top-level event IDs. References in a parent
event's children only announce future events. The result records
one run, one shard, one attempt, local sandbox execution and PASSED.
The summary agrees and the build finished successfully. The control
`//tools/float-constants/tests:listed_test` has no result. This says
nothing about whether it would pass.

| Original file | SHA-256 |
| --- | --- |
| run.sh | `07d14360612abb8045c591b4cc1b9638470831f2075187c57987d1bc3a0a6860` |
| Initial selection | `bb4bee9dda5c1ca8eb8a76160b3162f6e5f12f676ac93282fd1e0f0c3e18c18e` |
| Combined initial query and test log | `72e9fa8405405ba097b48d59b6bb62bb51de3a55cddab59bbce312df9ada3144` |
| Full event stream before extraction | `a4c5869cef76472ea9426fbb68ea3a757813fc27739098528bd0a5e85867a028` |
| Selection with test flags | `48c2c94a190a107008bc766b9f17ac82cf4047278cc179679a39e1f794e19d53` |
| Positive path | `11dde95a73e6023aab1f81e919847dbf2affce39f1f63eb7b59e7fa6d0b516dc` |

The full event stream and log remain on the stand. The hashes identify
this run. A later run will have different timestamps. Neither the old
full-suite result nor the separate RC2 driver query counts toward this
test total.
