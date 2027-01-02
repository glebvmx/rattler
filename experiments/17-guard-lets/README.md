# RND-17 — multiple `let` bindings in a guard after `|`

noler-projects, [Open Rattle #2151](https://github.com/openrattleorg/rattle/pull/2151),
[head 6bb25c7dd9fd737a7731e32867c98787de38aed0](https://github.com/openrattleorg/rattle/commit/6bb25c7dd9fd737a7731e32867c98787de38aed0),
[merge 25bc52fcdc471a47fe8996a0bd3a9431df545ab4](https://github.com/openrattleorg/rattle/commit/25bc52fcdc471a47fe8996a0bd3a9431df545ab4).
Copyright 2026 Anthropic PBC and Open Rattle contributors.
See [Apache-2.0](../../LICENSE), [upstream notice](../../NOTICE)
and [Open Rattle notice](https://github.com/openrattleorg/rattle/blob/25bc52fcdc471a47fe8996a0bd3a9431df545ab4/NOTICE).

The [patch](candidate.patch) targets the RC1 source tree
`38d89cfa37bd69625c386158ae068c137b0a6311`. When a guard can run once
per matching alternative, the elaborator declares the bindings of every
`let` once and reuses their storage on each attempt. It retains the
alternative limit, the guard write checks and the rejection of unordered
choices. The AnTT loop invariant records `Keeps` and membership of each
remaining pattern in the tree. The preservation proof uses the unchanged
tree and `All-pop`. These facts alone do not establish drop order.

The modified `moves/expected.txt` adds the guard cleanup trace. The modified
`patterns.stderr` drops only the obsolete error and changes the count from
16 to 15. The input under `third_party` stays intact, preserving a regression
case and the other diagnostic locations. The donor's changes to CI, driver
tests and `BTreeSet` are outside this patch.

## CLI regression

On the isolated stand, run the following Bash from this directory for
`MODE=rc1` and later `MODE=rc2`. Set `RATTLE` to the retained compiler and
`CORE` to its matching directory with `core.rti` and `core.rtm`. Verify all
three inputs against independent digests before use. Stop on any missing
input, unexpected diagnostic or crash.

[positive.rt](positive.rt) checks first-choice priority, retry after either
binding fails and fallback when both attempts fail. [negative.rt](negative.rt)
uses two independent overlapping choices, still prohibited in both versions.

```bash
set -euo pipefail
out=$(mktemp -d)
mir=("$RATTLE" mir --crate-name guard --interface "$CORE/core.rti")
reject_guard() {
    local name=$1 message=$2 status=0
    shift 2
    "${mir[@]}" --output "$out/$name.rtm" "$@" 2>"$out/$name.err" || status=$?
    test "$status" -eq 1
    test ! -e "$out/$name.rtm"
    grep -Fx "error: $message" "$out/$name.err"
    grep -Fx 'found 1 error' "$out/$name.err"
}
reject_guard unordered "a guard isn't supported where two separate \`|\`s may each match twice" negative.rt
case "$MODE" in
    rc1)
        reject_guard second "a second \`let\` in the guard of this pattern with \`|\` isn't supported yet" positive.rt
        ;;
    rc2)
        "${mir[@]}" --output "$out/pick.rtm" positive.rt
        "$RATTLE" interpret --crate-name guard --output "$out/result" "$CORE/core.rtm" "$out/pick.rtm"
        printf 'returned 0\n' | cmp - "$out/result"
        reject_guard limit 'this pattern has a guard, and more alternatives than `--max-guarded-alternatives` allows' \
            --max-guarded-alternatives 1 positive.rt
        ;;
    *) exit 2 ;;
esac
```

## Combined candidate

Require the following targets in the offline RC2 QA run from `rattle/`
with its pinned Bazel configuration and repository cache. Record results
already covered by the full suite once.

```bash
bazel test --repository_disable_download --repository_cache="$CACHE" --lockfile_mode=error \
    //compiler/elaborate:elaborate_test //compiler/elaborate/tests:cases_test \
    //tests/errors:patterns_test //tests/dialect/moves:moves_test \
    //tests/dialect/moves:moves.baseline_test //tests/dialect/moves:moves_interpreter_test
```

The new trace must be exactly `1 7 then 7 2 6 1 7 then 7 2 lets` on its own
line. Check the elaborator theorem and both AnTT kernels under the full
[verification requirements](../../VERIFICATION.md). The CLI comparison
covers behavior only.

## Negative AnTT control

In a disposable copy of
`compiler/elaborate/proofs/Answers/Walk/Guards/ImplWalkAShareLets.antt`,
replace `split each).0` with `split each).1`. This projects the
wrong component in the pattern loop. Require a type error at `All-pop`
in `//compiler/elaborate:elaborate_test`.

The original target passed and the altered proof was rejected at this
goal in the development check using RC1. Check both cases with the
candidate independently. A timeout, missing input or crash cannot count
as a rejection. Restore the valid source and verify its digest.
