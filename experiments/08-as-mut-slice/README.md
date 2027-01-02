# RND-08 — mutable views and reborrowing

The candidate gives `AsMutSlice` an implementation-specific ghost relation
between four values, the owner and the view at each end of the loan. Arrays
and mutable slices expose all elements. Forwarding through `&mut S` retains
the underlying relation and the outer loan. The default relation is trivial
because a custom implementation may expose only part of its owner.

[Source PR](https://github.com/chigwell/rattlex/pull/281) by Eugene Evstafev,
[commit cf5a4b858d98df0bea8b746f70c77821e588f6c5](https://github.com/chigwell/rattlex/commit/cf5a4b858d98df0bea8b746f70c77821e588f6c5),
[merge 8de4c4c662a7b05de9630f6854177e13cc0d7dd0](https://github.com/chigwell/rattlex/commit/8de4c4c662a7b05de9630f6854177e13cc0d7dd0).
The adaptation uses Rattle's original trait location. The tests explicitly
dispatch through the trait for a generic indexed replacement, a whole
array and a reborrow. The negative case falsely claims that copying byte
one over byte zero leaves two distinct bytes unchanged.

The original Rattle files are Copyright 2026 Anthropic PBC. Rattlex modifications
and additions are Copyright 2026 Eugene Evstafev. Both are licensed under
[Apache-2.0](../../LICENSE). Retain the [upstream notice](../../NOTICE) and
the attribution in the patch.

This changes a public proof interface. Any eventual integration must check
downstream implementations and dynamic dispatch. Method bodies, proof
kernels and axiom lists stay unchanged. The [baseline trust assumptions](../../VERIFICATION.md)
still apply.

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
exp="$REVIEW/experiments/08-as-mut-slice"
git apply --check "$exp/candidate.patch"
cd rattle
pkg=tests/library/sequences/rnd08
test ! -e "$pkg"
cp -R "$exp/caller" "$pkg"
out=$(mktemp -d)
echo "$out"
prove=(bazel --batch --nosystem_rc --nohome_rc --output_user_root="$out/root"
       build --repository_cache="$CACHE" --repository_disable_download
       --lockfile_mode=error --define checked=off --color=no --curses=no
       "//$pkg:rnd08")
if "${prove[@]}" >"$out/before.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of //$pkg:rnd08 failed" "$out/before.log"
grep -F 'goal returns' "$out/before.log"
git -C .. apply "$exp/candidate.patch"
"${prove[@]}" //library/core/tests/sequences/slice_rows >"$out/after.log" 2>&1
test -s "bazel-bin/$pkg/rnd08.theorem"
cmp build/rattle bazel-bin/rattle
cp "$exp/negative.rt" "$pkg/src/lib.rt"
if "${prove[@]}" >"$out/negative.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of //$pkg:rnd08 failed" "$out/negative.log"
grep -F 'goal returns' "$out/negative.log"
grep -F 'row.new ≡ [ 3, 9 ]' "$out/negative.log"
```

Inspect the baseline's open goals, the positive proof and all diagnostics.
A crash, resource limit, missing input or unrelated error invalidates the
comparison. Reject any new axiom or proof exclusion.

## Stand result and decision

On an isolated checkout with the retained control A compiler, the unpatched
caller left `goal returns` obligations open. After applying the patch, the
caller proofs passed. The verifier rejected the negative caller at the
false postcondition `row.new ≡ [ 3, 9 ]` after copying the second byte
over the first. Bazel reported 96.572 s for the successful run. This
single observation cannot establish performance.

## Partial views and dynamic receivers

On A with all three library patches, the [additional callers](views/)
passed together with the original caller, alloc and std. The negative
variants failed at the requested postconditions for the forwarded
payload, default guard, dynamic length and implementation relation.
The [candidate profile](../candidate/) retains the default relation.
A caller cannot assume every implementation returns the whole owner.
