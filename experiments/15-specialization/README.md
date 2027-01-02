# RND-15 — skip dependency walks for prebuilt crates

A prebuilt crate exports bodies that its clients can use. It has no local
MIR for the incremental compiler to specialize. When an export changes,
RC1 still constructs a list of dependencies for each such crate before
discarding it.

The [patch](candidate.patch) asks whether a crate owns MIR before building
that list. For an owner with unchanged exports, the list is needed only
when the object or the recorded reachability information is missing.
The existing staleness check still decides whether to specialize. Prebuilt
exports remain visible to all dependents. This is a reduction in work on
one path. No timing improvement is assumed.

## Regression

Apply the patch in a disposable [RC1 source tree](../candidate/).
With the combined candidate as the selected compiler, from `rattle/` run

```sh
bazel test //tests/unproved:sessions_test //tests/unproved:sessions.baseline_test
```

The fixture changes a generic body in a prebuilt dependency and then
restores it without changing the layout. The expected sequence of exit
codes for the affected section is 6, 16, 26, 6, 36. Each edit compares
incremental output and diagnostics with a fresh program build. Both
backends must agree. A stale caller can return 26 instead of 6.

## Soundness

These existing sessions exercise the unproved build command. They give
no proof of cache invalidation or of the resulting machine code.
Full verification of the candidate remains separate. No part of the
TCB, theorem, axiom set or fallback policy is changed.

Adapted under [Apache-2.0](../../LICENSE) from vincentkoc's change in
[Open Rattle #1615](https://github.com/openrattleorg/rattle/pull/1615),
[commit f917a7fb](https://github.com/openrattleorg/rattle/commit/f917a7fb8d573a5b54225ad6a01c53bef25f8df3)
submitted separately as [Anthropic #61](https://github.com/anthropics/rattle/pull/61).
The session hunk is applied to RC1's own script.
Original copyright Anthropic PBC. See the [original notice](../../NOTICE) and [donor notice](NOTICE).
