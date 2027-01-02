# RND-05. Direct evidence for Rattle targets

The idea of inventorying proof coverage comes from [papaonlegs/rattle-registry #201](https://github.com/papaonlegs/rattle-registry/pull/201), [merge 916643bc](https://github.com/papaonlegs/rattle-registry/commit/916643bc8a305d47043649c5a8a73d54ef8cbd1a) (MIT). This independent Go implementation uses only the local [Rattle rules](../../rattle/bazel/rules.bzl), [proof attributes](../../rattle/bazel/proofs.bzl) and [test definitions](../../rattle/tests/defs.bzl). No registry code or data is imported.

## Reproduce

Run `GOPROXY=off GOTOOLCHAIN=local go test -count=1 *.go` here for synthetic cases. For a real report use the [control A procedure](../../ci/stand/README.md#attesting-the-frozen-inputs) to verify the retained results and source at `3237c1496bb7566637d2bacf51c67d8c984d4e56`. In a disposable offline QA root with Bazel 9.3.1 and the archived repository cache, enumerate the baseline rules without running any builds or tests.

```sh
cd /work/tree/rattle
/usr/bin/bazel --batch --nosystem_rc --nohome_rc \
  --host_jvm_args=-Xmx4800m --host_jvm_args=-XX:ActiveProcessorCount=8 \
  --output_user_root=/work/bazel query --repository_cache=/opt/bazel-cache \
  --repository_disable_download --lockfile_mode=error \
  --output=streamed_jsonproto --proto:default_values \
  'kind("rule", //compiler/... + //library/... + //tools/...)' > /work/query.jsonl
```

Keep the raw query and logs private. From this experiment directory with `QUERY` pointing to that file, run

```sh
GOPROXY=off GOTOOLCHAIN=local go run main.go "$QUERY" "$CONTROLS/results/proofs.log" > "$OUT/report.json"
```

The tool checks the [proof log digest](../../ci/stand/upstream.sha256) and a SHA-256 of the target declarations and test links. The latter uses Go's JSON encoding before attaching results. It omits workspace paths and orders the keys by label. Neither pin alone establishes the identity of the source tree.

## Interpreting the JSON

Each Rattle library or binary label in the query has its own row, including generated `.tests` libraries. Standalone AnTT libraries, development targets and helper rules lie outside this inventory. The `proved`, `proves_on_build`, `manual`, `axioms` and `unproved` fields describe the declarations on that exact target. An explicit theorem test can cover a manual library with `proves_on_build = False`. A declaration alone provides no evidence of execution.

For each theorem test the join follows its `crate` attribute. For each verdict test it follows `program`. The `tests` map records `passed`, `cached` or `absent` per direct test. Other tests go in `other_tests`. A matching name suffix or a pass on a dependent program never grants a library credit. Counts group labels by the first applicable status.

| Status | Meaning |
|---|---|
| excluded | Hosted binary or proof disabled |
| partial | Direct pass with declared module exclusions, possibly also axioms |
| conditional | Direct pass with declared axioms or a conditional binary |
| direct_pass | Direct pass with neither of these qualifications on this label |
| cached | Only cached passes observed |
| unverified | No direct pass in the retained suite |

The baseline inventory contains **2,849 labels**. There were 303 direct passes, one conditional pass (`//compiler/cli/rattle:rattle`, declaring `antt`), zero partial passes, two cached results, 892 excluded labels and 1,651 unverified labels. The remaining cached result of the 307 suite tests, `//compiler:lemmas_test`, belongs to a [shell check of lemma references](../../rattle/compiler/lemmas_test.sh). For example, `//compiler/antt:antt` has a direct pass. The exclusions on `//library/core:core` remain visible alongside its unverified status.

A pass means the test ran in the recorded suite. Bazel may still have reused underlying actions. A theorem test checks for a nonempty theorem and requests validations. A verdict test checks a nonempty executable for a program declared proved. Both depend on the original Bazel configuration, actions, compiler, kernel, caches and logging. This report trusts the verified tree, stand and retained log. It does not inspect proof terms, transitive dependencies, the set of axioms actually used, or whether the contracts capture the intended behavior. Counts cover labels in this single inventory. They cannot measure the fraction of all code proven correct.
