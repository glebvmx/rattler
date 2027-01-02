# RND-13 — find included files at token boundaries

The RC1 loader scans the text before each `!` for a suffix. It can read a
file mentioned in a comment or raw string. A comment
between the macro name and the bang can also hide a real dependency.

This opt-in [patch](candidate.patch) uses the syntax crate's scanner to
skip trivia and find an identifier followed by a bang. It keeps
the literal parser, path containment, UTF-8 read and expansion rules.
Rattler removes the same preamble as the parser in `.rs` input.
It still discovers dependencies before `cfg` erasure. A call in an
inactive item can supply a file to a differently named macro in the
same module. In Rattle input the driver skips AnTT spans
from the existing contract walker, since a valid AnTT comment can look
like an unterminated block comment to the Rattle scanner.
Dependency discovery is still conservative. In particular, RC1 accepts
`use core::include_str as my_include_str` in a constant initializer.
Resolution follows discovery, so this port keeps RC1's suffix rule on
identifier tokens. A different macro with the same suffix can still cause
an extra read. Unexpanded macro bodies can do so too. Arbitrary aliases
that RC1 could not load remain outside this change. In particular, an
alias that worked only because a comment or literal happened to mention
the file will lose that accidental dependency. Use a direct call in
such code.

Adapted from qsaiwolf's [Open Rattle #2313](https://github.com/openrattleorg/rattle/pull/2313)
at [baaacaa7](https://github.com/openrattleorg/rattle/commit/baaacaa7e96cc9c36f55fb147c0e0160cdd92664)
under [Apache-2.0](../../LICENSE). See the [donor notice](NOTICE). The port uses RC1's `included_paths` and `read_source`.
RC1 has no `include_bytes!` loader. The donor's lint and WebAssembly
changes are outside this patch.

## Regression

In a disposable copy of the [RC1 source tree](../candidate/) apply the
patch from its root. Use the existing compiler for the driver tests.
From `rattle/` run

```sh
bazel test //compiler/driver:driver_test \
  //compiler/driver/tests:driver_tests_test //compiler/driver/tests:driver_tests_run
```

The in-memory cases check paths and contents after loading. They exercise
discovery after a shebang or contract containing `/*`, edits to real and
inert dependencies, missing files, invalid UTF-8 and parent paths. The
in-memory session has no standard prelude. Expansion uses the candidate
and its real core library in `//tests/unproved:sessions_test` and
`//tests/unproved:sessions.baseline_test`. Both compare incremental
and fresh programs, including invalidation and recovery. The sessions
use the unproved build command and do not replace proof checks.
For an end-to-end check use an empty writable directory, the chosen
compiler in `RATTLE` and its matching core interface in `CORE_RTI`.

```sh
printf 4 > digit
printf '%s\n' 'fn main() -> u8 { include_str!("digit").as_bytes()[0] }' > plain.rt
printf '%s\n' 'fn main() -> u8 { include_str /* here */ !("digit").as_bytes()[0] }' > gap.rt
for name in plain gap; do
  "$RATTLE" mir --crate-name probe --interface "$CORE_RTI" \
    --output "$name.rtm" "$name.rt" || exit 1
done
```

RC1 accepts `plain.rt` and reports an unavailable file for `gap.rt`.
The candidate should accept both. A missing file must still fail on
expansion.

## Soundness

The scanner influences compiler inputs. These tests and driver theorem
checks cannot establish completeness of the dependency set. The patch
adds no trusted operation or axiom to the TCB. Run full candidate
verification separately before adopting the change.
