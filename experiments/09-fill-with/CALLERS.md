# RND-09 caller coverage

Use the [candidate and control procedure](README.md#isolated-comparison)
on the same disposable overlay. Keep the original core-only caller and
its negative case. The second crate adds `std` as a dependency.

## Compatibility checks

[The second caller](compat/src/lib.rt) passes the `fill_with` result
through the old `Rattle.alloc.specs.Vec.Makes` path. It takes both
`resize_with` results through `Rattle.core.specs.Traits.Calls.Makes`.
[The proofs](compat/proofs/Lib.antt) check definitional equality for
an arbitrary state, element type, postcondition and output list. They
also name the generated `elements` and `len` fields. The original caller
checks `same`. These are source compatibility checks. The experiment
makes no claim about serialized proof or cache compatibility.

In `rattle/` after applying the candidate, use the positive source of
the first caller and the same `exp`, `pkg`, `out` and `prove` as in the
control procedure. Keep generated outputs and logs outside the inputs.

```bash
set -euo pipefail
cp "$exp/caller/src/lib.rt" "$pkg/src/lib.rt"
compat=tests/library/sequences/rnd09_compat
target="//$compat:rnd09_compat"
test ! -e "$compat"
cp -R "$exp/compat" "$compat"
positive="$exp/compat/src/lib.rt"
source_file="$compat/src/lib.rt"
"${prove[@]}" "$target" //library/alloc //library/std \
  //library/std/tests/collections/elements >"$out/compat.log" 2>&1
test -s "bazel-bin/$compat/rnd09_compat.theorem"
cmp build/rattle bazel-bin/rattle
```

The queue starts with 9. Its generator increments a byte from 254,
so the two new elements must be 255 and 0, in that order. Change only
the claim. Then restore it and add a separate claim that a call to the
partial `fill_with` is total. Keep the closure trivial to isolate the
termination obligation.

```bash
sed 's/\[ 9, 255, 0 \]/[ 9, 0, 255 ]/' "$positive" > "$source_file"
if "${prove[@]}" "$target" >"$out/queue.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of $target failed" "$out/queue.log"
grep -F 'goal returns' "$out/queue.log"
grep -F 'result ≡ [ 9, 0, 255 ]' "$out/queue.log"

cat "$positive" "$exp/claims-total.rt" > "$source_file"
if "${prove[@]}" "$target" >"$out/total.log" 2>&1; then exit 1; fi
grep -F "Checking the theorem of $target failed" "$out/total.log"
grep -F 'claims_total' "$out/total.log"
grep -E 'fill_with.*lets it run forever' "$out/total.log"
cp "$positive" "$source_file"
cmp "$source_file" "$positive"
```

Inspect the actual goals. A crash, timeout, missing dependency, unrelated
error, extra axiom or additional proof exclusion invalidates the run.

## Upstream inventory

At `3237c1496bb7566637d2bacf51c67d8c984d4e56` the two uses of
`specs.vec.Makes` are the contracts of
[Vec](../../rattle/library/alloc/src/vec/editing.rt) and
[VecDeque](../../rattle/library/std/src/collections/vec_deque/editing.rt).
Their imports of the predicate are in the
[Vec invariant](../../rattle/library/alloc/proofs/Invariants/Vec.antt),
[Vec proof](../../rattle/library/alloc/proofs/Vec/Editing.antt),
[deque invariant](../../rattle/library/std/proofs/Invariants/Deque.antt)
and [deque proof](../../rattle/library/std/proofs/Collections/Deque/Editing.antt).
The source files under `library/third_party/rust` also appear through
symlinks. Count each physical file once. Other definitions named `Makes`
and the local async function `fill_with` in `large_buffer.rt` are unrelated.

| Consumer under `rattle/` | Coverage to retain |
| --- | --- |
| `tests/library/sequences/methods.rt` | `//tests/library/sequences:methods_test` and `methods_interpreter_test` call `fill_with` on a vector of strings. |
| `library/std/tests/collections/elements/src/vectors.rt` | `//library/std/tests/collections/elements` proves vector growth with a constant closure. |
| `compiler/backend/passes/optimize/src/heuristics/plan.rt` | `//compiler/backend/passes/optimize:mir_optimizer_test` checks the theorem including vector growth in `by_wave`. |
| `library/std/tests/collections/vectors/src/main.rt` | `//library/std/tests/collections/vectors:vectors_test` and `vectors_interpreter_test` exercise shrinking. Upstream marks this program unproved. |
| `compiler/backend/passes/quick-specialize/tests/apart/src/generated.rt` | `//compiler/backend/passes/quick-specialize/tests/apart:specialized_apart_test` compares printed output. Upstream marks the program unproved. Use the isolated sandbox. |
| `compiler/elaborate/tests/errors/recycled.rt` | `//compiler/elaborate/tests/errors:recycled_test` checks diagnostics of a file that also calls `resize_with`. The intended error is a moved value. |
| `tests/random/src/topics/library.rt` | `//tests/random:random_program.proved` covers the generator. Its templates mention both methods. This does not exercise every generated program. |

There was no direct deque `resize_with` caller in that tree. Run the
normal stand suites `//...`, `//compiler:proved` and `//compiler:verdicts`
after restoring both positive callers. Retain all standard CI and
verification requirements. Record proof checks separately from execution
tests and diagnostic comparisons.
