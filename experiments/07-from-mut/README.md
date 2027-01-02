# RND-07 — write through a one-element array

The public `array::from_mut` forwards to `slice::array_of_one`, whose proof
already describes the loan. The candidate exposes its two postconditions at
the public boundary. A caller may read the original item and recover the
owner's final value when the single-element loan ends. The length premise
on the final clause is the same as the helper's.

[Source PR](https://github.com/chigwell/rattlex/pull/280) by Eugene Evstafev,
[commit c3b70316b9c5caad60c69fa3dbeefdf4938b2b82](https://github.com/chigwell/rattlex/commit/c3b70316b9c5caad60c69fa3dbeefdf4938b2b82).
The patch adapts the contract to the original Rattle path. The separate
caller covers generic replacement and one concrete byte assignment. The
negative caller writes 41 and claims it wrote 42.

The original Rattle files are Copyright 2026 Anthropic PBC. Rattlex modifications
and additions are Copyright 2026 Eugene Evstafev. Both are licensed under
[Apache-2.0](../../LICENSE). Retain the [upstream notice](../../NOTICE) and
the attribution in the patch.

The function body, existing unsafe helper and compiler are unchanged.
The experiment adds no trusted operation or axiom. It still depends on
the helper's existing proof and the [baseline trust assumptions](../../VERIFICATION.md).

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
exp="$REVIEW/experiments/07-from-mut"
git apply --check "$exp/candidate.patch"
cd rattle
pkg=tests/library/sequences/rnd07
test ! -e "$pkg"
cp -R "$exp/caller" "$pkg"
out=$(mktemp -d)
echo "$out"
prove=(bazel --batch --nosystem_rc --nohome_rc --output_user_root="$out/root"
       build --repository_cache="$CACHE" --repository_disable_download
       --lockfile_mode=error --define checked=off --color=no --curses=no
       "//$pkg:rnd07")
if "${prove[@]}" >"$out/before.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of //$pkg:rnd07 failed" "$out/before.log"
grep -F 'goal returns' "$out/before.log"
git -C .. apply "$exp/candidate.patch"
"${prove[@]}" //library/core/tests/sequences/one_element >"$out/after.log" 2>&1
test -s "bazel-bin/$pkg/rnd07.theorem"
cmp build/rattle bazel-bin/rattle
cp "$exp/negative.rt" "$pkg/src/lib.rt"
if "${prove[@]}" >"$out/negative.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of //$pkg:rnd07 failed" "$out/negative.log"
grep -F 'goal returns' "$out/negative.log"
grep -F 'byte.new ≡ 42' "$out/negative.log"
```

Inspect the baseline's open goals, the positive proof and all diagnostics.
A crash, resource limit, missing input or unrelated error invalidates the
comparison. Reject any new axiom or proof exclusion.

## Stand result and decision

On an isolated checkout with the retained control A compiler, the unpatched
caller left `goal returns` obligations open. After applying the patch, the
caller proofs passed. The verifier rejected the negative caller at the
false postcondition `byte.new ≡ 42` after writing 41. Bazel reported
92.046 s for the successful run. This single observation cannot establish
performance.

## Dependent callers

With the [profile](../candidate/) staged and the original positive
`rnd07` caller restored, copy [dependents](dependents/) to
`rattle/tests/library/sequences/rnd07_dependents`. Run the additional
library target on the same stand.

```bash
dep=tests/library/sequences/rnd07_dependents
label="//$dep:rnd07_dependents"
"${prove[@]}" "$label" //library/core/tests/sequences/one_element
test -s "bazel-bin/$dep/rnd07_dependents.theorem"
git -C .. apply "$exp/dependents-negative.patch"
if "${prove[@]}" "$label" >"$out/dependent.log" 2>&1; then exit 1; else test "$?" = 1; fi
grep -F "Checking the theorem of $label failed" "$out/dependent.log"
grep -F 'goal returns' "$out/dependent.log"
grep -F 'slot.new ≡ true' "$out/dependent.log"
```

The added callers exercise a Boolean, a nested array and two exchanges
of a linear value. On A, with the three library patches together, the
dependent crate and the upstream one-element test library passed. The
changed Boolean claim failed at the final-owner obligation. These cases
do not establish compatibility for arbitrary downstream callers.
