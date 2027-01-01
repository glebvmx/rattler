# A shared futures input and a zero-match control

On 1 January 2027 the isolated Linux x86-64 stand ran
[shared.sh](shared.sh) against a fixed pool of 13 configured tests.
The same pool received two queries. The sources were treated as
potentially changed without editing them.

| Input | Matching tests | Executed tests | Bazel elapsed time |
| --- | ---: | ---: | --- |
| [Unrelated tags program](../../rattle/tests/language/tags/src/main.rt) | 0 | 0 | 11.003 s query |
| [Shared tasks library](../../rattle/tests/language/futures/tasks/src/lib.rt) | 10 | 10 passed | 3.663 s query, 7.549 s test |

Both queries completed with zero actions and no Bazel graph warning.
The first query started with a new output root. The second used the
same root. These timings describe one run.

## What the graph selected

The script includes the source itself in the union of forward paths
from the candidates. For the unrelated input the entire output had
to equal this one line, including the final newline.

```text
//tests/language/tags:src/main.rt (null)
```

A query error, empty output or extra label stops the script. The
control never invokes `bazel test`. The live query then passes only
the selected labels to Bazel after checking the exact expected set.

| Consumer of `tasks` | Checks |
| --- | --- |
| [app](../../rattle/tests/language/futures/app/BUILD.bazel) | Generic futures in native, baseline-generator and interpreter modes |
| [returned](../../rattle/tests/language/futures/returned/BUILD.bazel) | Returned futures in the same three modes |
| [sizes](../../rattle/tests/language/futures/sizes/BUILD.bazel) | Future sizes and behavior in the same three modes |
| [no_allocator_test](../../rattle/tests/language/futures/tasks/BUILD.bazel) | Checks for `core::mem::swap` and absence of `allocate` in the inspected object |

All three modes of `matches` stayed outside the selection and the test
events. The objects and programs were built as test dependencies.
The import check says nothing about allocation throughout an application.
The programs and library declare `proved = False`. This run adds no
formal proof, RC2 comparison or full-suite coverage.

## Replay

From this directory, run `go test -count=1 -run '^TestSharedInput$' .`.
The [test](shared_test.go) checks the dependency links from every test
through the library to its source, then matches full test configuration
IDs to ten results and ten summaries and requires a successful exit.
Every result records one local sandbox execution with no cache hit.
The full build metrics reported ten TestRunner actions out of 126 actions.

The [query projection](testdata/shared-paths.json) retains each result's
label, configuration checksum, rule class where applicable and
`ruleInput` labels under `//tests/language/futures/`. Edges have labels
only. This graph has one configuration per label. The
[event extract](testdata/shared-events.jsonl) contains the original
result, summary and build exit records. Both extracts were cross-checked
against their full counterparts on the stand with Go 1.27.5. Offline
replay cannot independently establish completeness of an extract.

For a new authorized run use the [matrix prerequisites](MATRIX.md#replay-and-limits)
and invoke `bash "$EXPERIMENT/shared.sh"` instead of `matrix.sh`.
Export WORK and CACHE first. The preserved compiler source tree matches
`353aa96bb98a28afac33c4eff4adbc4528471c05`. Bazel 9.3.1
used a pinned control A executable. The [bootstrapped rule](../../rattle/BUILD.bazel)
copies that input. Its output matched the input byte for byte. No
bootstrap ran. These tests are distinct from the earlier seven.

| Retained file | SHA-256 |
| --- | --- |
| Control output | `f5e881bf1ffb4ca7a22f5d01c2363e3358aa2756aca5934d535aef316b4c6c87` |
| Full shared query | `ac599d6628c974d15e5b556cc717b1e2cb1bc21aef7c8152b9453ee6dc2eabc9` |
| Sorted selected labels | `cf3048f3118e56b56e62d97a2a9584e61291ab4ad3fb026a959ff5d05b2d9cd1` |
| Full event stream | `7bec1cffbf8cd653deb4f0a63960464f23bacc1910946783490717deefd0a62b` |
| Combined log | `fb1bc754dbfcdf419848f0d3d5823c64cb1e319cf8772fe4ed03980d2f8d2333` |
