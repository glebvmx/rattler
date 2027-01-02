# From experiments to reviewed changes

Keep [the baseline](../UPSTREAM.md) frozen. The [experiment notes](../experiments/) identify the sources, licenses, tested revisions and limits of each result. The [opt-in profile](../experiments/candidate/) stages selected changes outside the frozen tree. The default compiler, AnTT and package resolution remain unchanged.

## Adoption order

Keep the existing review and failure tests. Use the reports to choose which verification gaps to investigate first. Evaluate changes to the recheck scripts before considering library contracts.

| Experiment | Recommendation | Evidence to require |
|---|---|---|
| [RND-06](../experiments/06-trusted-base/) | Keep the CI check for a soundness explanation. | An independent reviewer checks the argument, the exact head and the workflow that actually ran. |
| [RND-10](../experiments/10-recheck-failures/) | Keep simulated failures as driver regressions. | Every refusal must leave no published output. Retain real kernel checks separately. |
| [RND-04](../experiments/04-antt-report/) | Use AnTT reports for diagnostics. | Compare both commands, their exit codes and trust fields on the pinned tool. Treat exhausted limits as inconclusive. |
| [RND-05](../experiments/05-proof-coverage/) | Use direct evidence to select targets for investigation. | Trace transitive dependencies separately. Keep exclusions, conditions and cached results visible. |
| [RND-01](../experiments/01-recheck/) | Prioritize the failed-producer fix. Equal empty streams can conceal a failure. | Exercise the candidate in a full dual-kernel recheck and reject failed extraction even with identical output. |
| [RND-02](../experiments/02-caches/) | Use the configured verdict plan for three targets. Full replay includes the three additional test logic directories. | Verify typing caches for sliced and unsliced targets, computed attributes and missing required logic. |
| [RND-03](../experiments/03-proof-sources/) | Require a pinned, sealed copy for the supported tracked program. | Review the original pairing and both digests. Require separate format review for any native migration. |
| [RND-07](../experiments/07-from-mut/) | Evaluate the one-element borrow contract first among library candidates. | Check additional owner types and dependent callers. Reject a false final owner value. |
| [RND-08](../experiments/08-as-mut-slice/) | Exercise partial views and dynamic receivers with each proposed compiler. | Test custom implementations, forwarding, dynamic dispatch and false claims about unchanged elements. |
| [RND-09](../experiments/09-fill-with/) | Evaluate generator ordering separately. | Check all callers of the moved predicate and generated API. Reject swapped results and preserve termination assumptions. |

Use [one PR per candidate](../CONTRIBUTING.md#review-and-merge). Record the original failure, changed assumptions and a nearby negative case. Before adoption, require separate approval for protected paths and [fresh verification](../VERIFICATION.md#required-checks) of changed inputs, including both [pinned consumers](../VERIFICATION.md#compatibility). Keep the original control artifacts for comparison.

## Proposed static Bazel registry

1. **Discover.** Start with [papaonlegs’ Rattle on Legs catalogue](ECOSYSTEM.md#package-discovery). Pilot `rattle_lz4_block` in a disposable consumer. A catalogue entry alone grants no authority to publish or update a module.
2. **Verify.** Confirm the publisher and release revision at the source repository. Check the archive against an independently reviewed SHA-256, compare the archived `MODULE.bazel` with the publisher’s declaration and verify the module name, version and archive prefix. Stop on conflicts or missing evidence.
3. **Index.** Review a Git change containing module metadata and a version directory with `MODULE.bazel` and `source.json`. Record the publisher URL, integrity digest and extraction prefix. Pin the index revision and registry search order. Reject duplicate ownership and attempts to replace an existing version’s bytes.
4. **Test.** Compare source bytes, resolved dependencies, lockfile changes and proof outcomes with a direct-source control. Restore the pinned index and permitted archives with networking disabled and an empty consumer cache. Require rejection of a modified archive or missing input. Record any dependency that prevents offline recovery.
5. **Recover.** Retain prior reviewed index snapshots, lockfiles and archives where licenses permit. For a faulty update, restore the last known-good set together and repeat the offline checks. Withdraw the faulty version from new resolutions without rewriting published objects. Record the reason and affected pins.

## What the retained proof suite covers

Re-running [RND-05](../experiments/05-proof-coverage/) on the saved query and proof log reproduced the original JSON byte for byte. Its SHA-256 was `87628420c73f5c6b5afbdb395fb63f04f81c50e41acbff55cba24cda85e630b4`. For this breakdown group the report's `targets` by the first component of each label and by `status`. No row had a partial pass.

| Labels | Direct pass | Conditional | Cached only | Excluded | No direct pass |
| --- | ---: | ---: | ---: | ---: | ---: |
| compiler | 299 | 1 | 0 | 777 | 1,111 |
| library | 0 | 0 | 0 | 88 | 526 |
| tools | 4 | 0 | 2 | 27 | 14 |

The last column is the report's `unverified` category. All 1,651 rows lack a linked direct test in this inventory, including 912 library rules with a `.tests` suffix. Among the 892 excluded labels, eight are hosted and 884 have proof disabled. The conditional CLI binary declares `antt`. Both cached labels belong to tracer tools. A label count cannot measure the proportion of code proved correct.

**First follow-up.** Inspect the library assumptions behind `//compiler/antt:antt`, which has its own direct pass. From that rule, follow only the query's `deps` label lists recursively, counting each distinct label once and excluding the starting label. Join the result with the RND-05 report. Eight of its 15 reachable labels have a direct pass. The other seven are the library targets for access, alloc, core, global, heap, os and std. The declarations for [alloc](../rattle/library/alloc/BUILD.bazel), [core](../rattle/library/core/BUILD.bazel) and [std](../rattle/library/std/BUILD.bazel) list three, four and five excluded modules respectively.

This walk ignores implicit inputs, other attributes and configured action selection. It identifies code to audit. It cannot show that a particular theorem uses an assumption. Trace the actual validation actions and proof terms for those libraries before proposing new direct theorem tests. Preserve each exclusion explicitly until a reviewed proof discharges it.
