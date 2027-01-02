# RND-09 — ordered calls to a slice generator

The candidate specifies the length of the final slice and the sequence of
results that the closure can produce from its initial state. A separate
clause and induction lemma cover a closure that always returns one value.
The claim is conditional on return. The method's existing termination
contract and runtime body stay unchanged.

[Source PR](https://github.com/openrattleorg/rattle/pull/2302) by JaytheEternal,
[commit 64d6f76a21989fdd752c70dfad80b2ff19044a5c](https://github.com/openrattleorg/rattle/commit/64d6f76a21989fdd752c70dfad80b2ff19044a5c),
[merge cf9143e901407f39f98038fc8e513f5ddfb1123d](https://github.com/openrattleorg/rattle/commit/cf9143e901407f39f98038fc8e513f5ddfb1123d).
The original files are Copyright 2026 Anthropic PBC. The contract study
adapts contributions Copyright 2026 Open Rattle contributors under
[Apache-2.0](../../LICENSE). Retain the [upstream notice](../../NOTICE)
and [Open Rattle notice](https://github.com/openrattleorg/rattle/blob/cf9143e901407f39f98038fc8e513f5ddfb1123d/NOTICE).

The patch moves the existing `Makes` predicate from `alloc` into `core`
and re-exports it from `alloc` for callers of the original API. The
adaptation places the induction lemma and return proof in the existing
slice filling module. A loop invariant connects the pending suffix to
the whole output. No additional axiom or trusted operation is required.
The [baseline trust assumptions](../../VERIFICATION.md) still apply.

The separate caller checks zeroing for arbitrary lengths, including zero,
and a stateful generator producing 41, 42, 43. The negative case swaps
the first two results in its claim. The baseline uses the default tactic
alone because its generated proof interface lacks the new `same` clause.

## Isolated comparison

Use a disposable Linux checkout of the original source on the offline
stand. Start at its root with the retained control A executable installed.
Set `REVIEW` to the absolute path of a separate reviewed fork checkout and
`CACHE` to the pinned Bazel repository cache. Use the stand's pinned Bazel
and Bash. Keep the outputs private and stop if any input is missing.

```bash
set -euo pipefail
test "$(git rev-parse HEAD)" = 3237c1496bb7566637d2bacf51c67d8c984d4e56
test -z "$(git status --porcelain)"
test ! -e rattle/build/checked
test ! -e rattle/user.bazelrc
echo 'd1f3a4fe775e090cf5aea9930d5a35e694679372661772f3e90e0321d9f6937f  rattle/build/rattle' | sha256sum --strict -c -
exp="$REVIEW/experiments/09-fill-with"
git apply --check "$exp/candidate.patch"
cd rattle
pkg=tests/library/sequences/rnd09
test ! -e "$pkg"
cp -R "$exp/caller" "$pkg"
cp "$exp/baseline.antt" "$pkg/proofs/Lib.antt"
out=$(mktemp -d)
echo "$out"
prove=(bazel --batch --nosystem_rc --nohome_rc --output_user_root="$out/root"
       build --repository_cache="$CACHE" --repository_disable_download
       --lockfile_mode=error --define checked=off --color=no --curses=no
       "//$pkg:rnd09")
if "${prove[@]}" >"$out/before.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of //$pkg:rnd09 failed" "$out/before.log"
grep -F 'goal returns' "$out/before.log"
git -C .. apply "$exp/candidate.patch"
cp "$exp/caller/proofs/Lib.antt" "$pkg/proofs/Lib.antt"
"${prove[@]}" //library/alloc >"$out/after.log" 2>&1
test -s "bazel-bin/$pkg/rnd09.theorem"
cmp build/rattle bazel-bin/rattle
cp "$exp/negative.rt" "$pkg/src/lib.rt"
if "${prove[@]}" >"$out/negative.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of //$pkg:rnd09 failed" "$out/negative.log"
grep -F 'goal returns' "$out/negative.log"
grep -F 'result ≡ [ 42, 41, 43 ]' "$out/negative.log"
```

Inspect the baseline's open goals, the positive proof and all diagnostics.
A crash, resource limit, missing input or unrelated error invalidates the
comparison. Reject any new axiom or proof exclusion.

## Decision

On the isolated Linux stand with the pinned compiler A, the unmodified
library left the caller’s return goals open. With the patch the caller
and `//library/alloc` passed in a single Bazel invocation (97.127 s).
The negative run failed at the swapped return goal `[42, 41, 43]`.
These observations cover only the named targets. This run is not a
performance benchmark.

## Predicate compatibility

With all three library patches staged and control A, the [compatibility
caller](CALLERS.md), alloc, std and the collections elements library
passed. The queue permutation failed its ordering goal. The independent
totality claim failed because the function may diverge or panic.
See the [caller inventory](CALLERS.md#upstream-inventory) for additional
runtime and proof coverage required of the combined candidate.
