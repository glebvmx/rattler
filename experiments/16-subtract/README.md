# RND-16 — subtract a constant across two words

The O3 simplifier can turn subtraction of a constant into addition of its
additive inverse. This obscures the borrow chain. The [patch](candidate.patch)
recognizes that form when the added word has an exact value. A bit from a
comparison can start a chain if a prior test compared the operands of the
next subtraction. The plain-bit counterexample must still yield zero steps.

[Open Rattle #1385](https://github.com/openrattleorg/rattle/pull/1385) by
Dr Alex Mitre (mitre88), [commit 40e51909fc00f570556ab0513e858aeaa8bf5635](https://github.com/openrattleorg/rattle/commit/40e51909fc00f570556ab0513e858aeaa8bf5635).
Copyright 2026 Anthropic PBC and Open Rattle contributors under
[Apache-2.0](../../LICENSE). Retain [NOTICE](../../NOTICE) and the
[Open Rattle notice](https://github.com/openrattleorg/rattle/blob/40e51909fc00f570556ab0513e858aeaa8bf5635/NOTICE).
The seven files under `simplify` carry an added modification notice.
The donor's fork changelog is omitted. The measurement program is local.

## Check the pass

The AnTT relation `Less` describes a word difference by value.
`Less-made` covers direct subtraction. `Less-added` uses exact bounds and
`added_back` to justify replacing addition of `n` by subtraction of
`(2^64 - n) mod 2^64`, including zero. The two updated value lemmas use
that relation. The [trust assumptions](../../VERIFICATION.md) still apply.

Use Bash in an isolated x86-64 Linux sandbox on the offline stand. Start
at the root of a disposable copy of the [RC1 source](../candidate/).
Set `EXP` to this reviewed directory, `CACHE` to the pinned repository
cache and `OUT` to a fresh private output path, all absolute. Supply
`COMPILER_SHA256` from the retained RC1 build record. Use the pinned Bazel
and the existing compiler. Stop on a missing input.

```bash
set -euo pipefail
test "$(git write-tree)" = 38d89cfa37bd69625c386158ae068c137b0a6311
git diff --exit-code
test -z "$(git ls-files --others --exclude-standard)"
test ! -e rattle/build/checked
test ! -e rattle/user.bazelrc
printf '%s  rattle/build/rattle\n' "$COMPILER_SHA256" | sha256sum --strict -c -
git apply --check --index --whitespace=error-all "$EXP/candidate.patch"
git apply --index --whitespace=error-all "$EXP/candidate.patch"
cd rattle
pkg=//compiler/backend/codegen/optimizing/passes/simplify
bazel --batch --nosystem_rc --nohome_rc --output_user_root="$OUT" \
  test --repository_cache="$CACHE" --repository_disable_download \
  --lockfile_mode=error --define checked=off \
  "$pkg:simplify_test" "$pkg/tests/shapes:shapes_test"
```

Require both targets to pass. The manual theorem target checks the pass.
The existing unproved shape harness checks for two steps with a variable,
5, `HELD` and `0x224698fc094cf91b`. For a negative control, in a separate
fresh RC1 copy apply only the two test files by adding
`--include='rattle/compiler/backend/codegen/optimizing/passes/simplify/tests/shapes/*'`
to both apply commands. Expect failure at the new two-step assertion.
A build or infrastructure failure is inconclusive.

## Measure generated code

Use two separate clean scratch trees, one for each retained compiler
and its matching reviewed source. Never bootstrap for this experiment.
A patched checkout still using the RC1 executable measures RC1. Use
`TREE` and `COMPILER_SHA256` from each independent record. Use fresh
`OUT` and `RESULT` paths per tree, the same cache and the same probe.

```bash
set -euo pipefail
test "$(git write-tree)" = "$TREE"
git diff --exit-code
test -z "$(git ls-files --others --exclude-standard)"
cd rattle
test ! -e build/checked
test ! -e user.bazelrc
printf '%s  build/rattle\n' "$COMPILER_SHA256" | sha256sum --strict -c -
mkdir "$RESULT"
test ! -e tests/rnd16
cp -R "$EXP/probe" tests/rnd16
bazel --batch --nosystem_rc --nohome_rc --output_user_root="$OUT" \
  build --repository_cache="$CACHE" --repository_disable_download \
  --lockfile_mode=error --define checked=off //tests/rnd16:subtract
cp bazel-bin/tests/rnd16/subtract "$RESULT/subtract"
cd "$RESULT"
sha256sum subtract > program.sha256
./subtract boundaries > boundaries.out
cmp "$EXP/boundaries.stdout" boundaries.out
./subtract > chain.out
cmp "$EXP/chain.stdout" chain.out
objdump -d -M intel subtract > program.asm
```

The [rule](probe/BUILD.bazel) requests the CLI verdict with
`-O3 --whole-program --no-fallback`. Both modes run the same
[`subtract_many` loop](probe/src/main.rt). Any extra argument selects
[ten boundary cases](boundaries.stdout), including zero iterations,
exact equality, one below and above, and borrow propagation. Each row
gives the high word, low word and number of wraps in decimal. With no
argument the loop starts at zero and subtracts
`C = 0x224698fc094cf91b8000000000000001` 100,000,000 times. For starting
balance `X` and count `N`, divide `X - N*C` by `2^128` with nonnegative
remainder. The words encode the remainder and the wrap count equals the
negated quotient. The [expected line](chain.stdout) is

```text
11396099696188281983 18446744073609551616 13388974
```

Inspect the loop in both disassemblies for duplicate subtraction and
`sbb`. Save the surrounding instructions. Shape counts describe the
intermediate representation, so actual instruction selection needs a
separate check. With `RC1` and `NEXT` pointing to the two result directories,
choose one available logical CPU and record its number in `CPU`. Run from
a new private directory. Preserve all samples, including the three warmups.

```bash
set -euo pipefail
TIMEFORMAT='%3R'
for dir in "$RC1" "$NEXT"; do (cd "$dir" && sha256sum --strict -c program.sha256); done
for i in {1..13}; do
  order=(RC1 NEXT)
  if (( i % 2 == 0 )); then order=(NEXT RC1); fi
  for tag in "${order[@]}"; do
    { time taskset -c "$CPU" "${!tag}/subtract" > "$i.$tag.out" 2> "$i.$tag.err"; } 2> "$i.$tag.seconds"
    cmp "$EXP/chain.stdout" "$i.$tag.out"
  done
done
```

Compare rounds 4–13 in pairs. Elapsed time includes startup, scheduling
and printing. Other changes in a combined candidate can affect layout
and runtime. Keep full compiler verification, independent recheck, LZ4
and ACL results separate from this probe.

## Negative AnTT control

In a disposable copy of the simplifier's
`lemmas/Walking/Words/LimbWords.antt`, change only the conclusion of
`added_back` from `((2 ^ 64 - n) % 2 ^ 64)` to
`((2 ^ 64 - n + 1) % 2 ^ 64)`. Even at n = 0 this subtracts one too much.
Require the rewrite to fail in that lemma in `simplify_test`.

The original target passed and the altered proof was rejected at this
goal in the development check using RC1. Check both cases with the
candidate independently. A timeout, missing input or crash cannot count
as a rejection. Restore the valid source and verify its digest.
