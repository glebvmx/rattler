# RC2 source audit, 31 December 2026

Scope: the [ten patches](README.md) yielding tree
`0910be818f0d294300395cfba2a0c40d577af4f7`. On Linux amd64 the
[boundary checks](boundaries.sh) passed using the retained [RC2](RC2.md)
and the five library inputs pinned in the script. Run with Bash in an
isolated disposable sandbox with absolute RATTLE and LIB paths, as in the
[promotion setup](../14-fn-promotion/README.md). No bootstrap is needed.

## Promotion under lifetime shortening

Both the shared borrow and method-result paths in
[promotion.rt](../../rattle/compiler/typeck/src/checker/constants/promotion.rt)
require covariance. Promotion gives free lifetimes their longest value.
A use may shorten them. The required direction is from the promoted type
to the type at the use. Assume well-formed signatures, correct binder
classification and the existing variance information for named types.

The [patch](../14-fn-promotion/candidate.patch) maintains this invariant
on the pending stack. Each pending type occurs in a covariant position.
The root is positive. Existing covariant constructors pass that position
to their children. For a function the [signature](../../rattle/compiler/types/src/handles/shapes.rt)
stores the result first. A caller accepting a shorter-lived result can
consume a longer-lived one, so that child stays positive. Argument types
reverse the direction. A function requiring static input could otherwise
be called on a local reference after shortening. The entire argument
forest must therefore contain no free lifetime, including in tuples,
nested functions and arguments after the first. Its substitution is the
identity. The walk then pushes only the result. This deliberately rejects
some safe double reversals.

Bound occurrences keep their binder through the substitution. At a node
with a higher-ranked lifetime the fallback checks the entire subtree
for free occurrences. It can reject extra cases, even on non-function
nodes. Other opaque or noncovariant positions use the same conservative
test. Thus every accepted free occurrence reached by the new rule has
positive polarity. This argument relies on the existing traversal and
promotion eligibility checks. The AnTT tail lemma establishes well-formed
parameters only. It does not prove subtyping or the whole borrow checker.

The script accepted a static result, a nested static result and a bound
identity signature. It required one borrow-lifetime error at the use for
a static parameter, a later tuple containing one, a returned function
with one, a function parameter returning a static reference and a mixed
bound/free pair. The empty slice isolates eligibility from runtime calls.

## Incremental specialization

In the [patch](../15-specialization/candidate.patch), missing specialization
state already returned no turn. With state but no local MIR, the original
`may_be_stale` returned false regardless of dependencies. With MIR, the
old guard reduces to changed exports or a missing object or missing
reachability information. That is exactly the new guard. The same
`exports_below` and staleness predicate then decide whether to enqueue.
Export collection still precedes filtering so other crates see prebuilt
exports. This explains why the change can skip work without changing
the specialization decision.

The [session comparison](RC2.md#incremental-builds) checked fresh and
incremental diagnostics and results (6, 16, 26, 6, 36). Reanalysis of
the retained CSV (SHA-256 `128f132af301b3191e92fa27b14bb69163e61f438d5b44a946c769551020a5ab`)
gives the following ordinary-body differences in microseconds.

| First compiler | RC2 minus RC1, rounds 4–13 in order within group | Median |
|---|---|---:|
| RC2 | 281, 338, 394, 320, 348 | 338 |
| RC1 | 320, 486, 472, 465, 322 | 465 |

Both orders show the slowdown. Alternation alone cannot explain the
sign. The measured interval includes the entire session request. It
does not time the dependency walk in isolation. Retain the 343 µs
paired median regression as a known limitation of this workload.
Do not attribute it to one port or claim general incremental speedup.

## Other boundaries

- RND-13 ignored missing names in a comment and a raw string, found
  a comment-separated real call and refused missing input without MIR.
  [Suffix discovery](../13-includes/README.md) can still over-read or
  miss arbitrary aliases.
- RND-16 replayed the retained O3 probe (SHA-256
  `6ca63c07528a609030db35c51807bd2ae78c53d3753583d0b57af9c1d622daac`).
  All ten [boundary rows](../16-subtract/boundaries.stdout) and the
  [long chain](../16-subtract/chain.stdout) matched. The zero constant
  maps to zero modulo the word size. The one-below case borrows into
  the high word. Keep the negative shape and proof controls in [QA](RC2.md).
- RND-17 accepted the two-choice [fixture](../17-guard-lets/positive.rt)
  at limit two, returned zero under interpretation and refused it at
  limit one without MIR. The proof of pattern membership does not
  establish general drop order.
