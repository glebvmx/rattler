# RND-14 — promote borrows of function pointers with covariant results

The [RC1 profile](../candidate/) checks a function pointer as one unit.
A free lifetime anywhere in its signature can prevent a borrowed constant
from being promoted to a static. The smallest case from the regression is

```rattle
#![dialect(Rust)]
fn take_result(more: &'static [fn(u8) -> &'static str]) -> usize {
    more.len()
}
fn fn_return_promotion() {
    take_result(&[]);
}
```

The [patch](candidate.patch) visits the result, the first child of the
[signature](../../rattle/compiler/types/src/handles/shapes.rt), under the
usual covariance rules. A free lifetime anywhere in the remaining children
blocks promotion. In particular, `fn(&'static u8)` must still fail here.

## Higher-ranked lifetimes and proof scope

A `for<'a>` binder on a function does not by itself block the result walk.
Bound occurrences of `'a` do not count as free. On a node carrying a
`HigherRanked` lifetime, the walk switches to a conservative check of the
whole subtree. This can also affect non-function nodes. The parameter
check searches nested types, including parameters after a bound one.
A missed free lifetime could admit a borrow with an invalid lifetime.

The new AnTT goal asks for `HasTys` on the parameter slice after splitting
off the result. The answer uses `All-tail` for this helper precondition.
Soundness of the variance rule remains a separate review question.
The patch adds no axiom, trusted operation or proof exemption.

## Reproduction on the isolated stand

Use Bash in a fresh scratch directory outside Git for each compiler.
Set `REVIEW` to the reviewed checkout, `RATTLE` to the retained compiler
and `LIB` to its matching `bazel-bin/library`, all absolute. Check the
compiler and library digests against independent records first. Use the
already built RC1 and then the single combined candidate. Only extract
the fixtures for this comparison. As in the [borrow-checker harness](../../rattle/tests/defs.bzl),
`--baseline` selects the code generator within the chosen compiler.

```bash
set -euo pipefail
git apply --no-index --whitespace=error-all \
  --include='rattle/compiler/borrowck/tests/*' \
  --include='rattle/tests/dialect/accepted/*' \
  "$REVIEW/experiments/14-fn-promotion/candidate.patch"
cd rattle/compiler/borrowck/tests
check=("$RATTLE" object --baseline --crate-name app --output /dev/null
       --interface "$LIB/core/core.rti" --interface "$LIB/std/std.rti"
       --codegen-interface "$LIB/core/core.rtc" --codegen-interface "$LIB/std/std.rtc")
if "${check[@]}" fn_param_promotion.rt 2>actual; then exit 1; else test "$?" = 1; fi
cat actual
```

RC1 should report both borrows at lines 14 and 22. The candidate must
report exactly one error at 14:19 with the borrow at 14:16. Continue
only with the candidate, including a mixed bound and free parameter case.

```bash
cmp fn_param_promotion.stderr actual
mkdir mixed
sed "s/fn(&'static u8)/for<'a> fn(\&'a u8, \&'static u8) -> \&'a u8/" \
  fn_param_promotion.rt > mixed/fn_param_promotion.rt
cd mixed
grep -F "for<'a> fn(&'a u8, &'static u8) -> &'a u8" fn_param_promotion.rt
if "${check[@]}" fn_param_promotion.rt 2>actual; then exit 1; else test "$?" = 1; fi
cmp ../fn_param_promotion.stderr actual
```

In the full candidate QA run, require the following targets under
`rattle/` with the [offline QA settings](../candidate/qa/).

```text
//compiler/borrowck/tests:fn_param_promotion_test
//compiler/borrowck/tests:pointers_test
//tests/dialect/accepted/fn_return_dyn_promotion:fn_return_dyn_promotion_test
//tests/dialect/accepted/fn_return_dyn_promotion:fn_return_dyn_promotion.baseline_test
//tests/dialect/accepted/fn_return_dyn_promotion:fn_return_dyn_promotion_interpreter_test
//compiler/typeck:typeck_test
```

The accepted program checks four empty slices, covering `Box<dyn Kernel>`,
`&'static str`, a bound result and a bound input with a boxed result.
Require exit zero and the original compiler proof suite with both kernels.
These are expected outcomes pending candidate verification.

## Origin

Adapted from qsaiwolf's [Open Rattle #2311](https://github.com/openrattleorg/rattle/pull/2311)
and the [expected diagnostic](https://github.com/openrattleorg/rattle/commit/9de76fe9f5e1fa0f1fe3c47cad99138f83f6a4c7)
from the [audited tree](https://github.com/openrattleorg/rattle/tree/3e36b33204f26f2aefcc0f8431923b66215c3ecf).
The fixture uses RC1's [existing format](../../rattle/compiler/borrowck/tests/drops.stderr)
with `error:` in place of `error[short-lived-value]:`. All other diagnostic
bytes are preserved. Both edited source files carry modification notices.
Original source copyright 2026 Anthropic PBC. Changes and tests copyright
2026 Open Rattle contributors. Retain [Apache-2.0](../../LICENSE) and
[NOTICE](../../NOTICE).

## Negative AnTT control

For a deliberately invalid proof in a disposable copy of
`compiler/typeck/proofs/Answers/Checker/Constants/Promotion.antt`,
replace `≡ result ∷ parameters = grind in` in the added split equality
with `≡ parameters = grind in`. This loses the result element.
Require a failure at the split equality in `//compiler/typeck:typeck_test`.

The original target passed and the altered proof was rejected at this
goal in the development check using RC1. Check both cases with the
candidate independently. A timeout, missing input or crash cannot count
as a rejection. Restore the valid source and verify its digest.
