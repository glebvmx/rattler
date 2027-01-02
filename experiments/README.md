# Verification experiments

The experiments below were evaluated against [the preserved source](../UPSTREAM.md) with the [control A evidence](../ci/stand/README.md). A candidate patch changes a disposable copy only. The experiments do not authorize replacing the compiler, editing the kernels or updating a consumer.

The [candidate profile](candidate/) lists the changes selected for combined verification and stages them in a separate checkout. Keep its results separate from control A.

The [retained regression suite](18-regression/) exercises both compilers.
See the [six-library experiment](18-regression/CONSUMERS.md) for source
builds, downstream package clients, execution and proof checks.

| Area | Result on the isolated stand | Remaining work before adoption |
|---|---|---|
| [Proof listing comparison](01-recheck/) | Both producers must succeed even when their output matches. | Exercise the changed script with the complete dual-kernel workload. |
| [Cache selection](02-caches/) | The candidate includes separate typing caches for arena and bump. | The [configured plan](02-caches/graph/) covers three programs. Review any new layout separately. |
| [Copied proof inputs](03-proof-sources/) | A sealed copy of a tracked single program passed the native verdict. A source edit failed the inventory and native checks. | Broader layouts and untracked artifacts remain outside this profile. |
| [AnTT reports](04-antt-report/) | The four fixtures distinguish acceptance, two types of refusal and an inconclusive limit. | Review any schema change against the pinned tool and its real reports. |
| [Direct proof evidence](05-proof-coverage/) | The inventory distinguishes direct tests, conditional checks, cached results, exclusions and missing evidence. | Investigate uncovered labels and model transitive dependencies. |
| [Trusted base review](06-trusted-base/) | CI checks for an explicit soundness argument on relevant PRs. | Independent review evaluates the argument on the exact head. |
| [Single-element borrow](07-from-mut/) | The owner recovers the written value. A false value fails. | [Additional owners](07-from-mut/dependents/) passed on A. Repeat with the candidate compiler. |
| [Mutable slice view](08-as-mut-slice/) | The caller can recover the changed array. A false final view fails. | [Partial and dynamic views](08-as-mut-slice/views/) passed on A. Recheck callers with the candidate compiler. |
| [Ordered generation](09-fill-with/) | The ordered result passes. Swapping two results fails. | Both predicate paths passed on A. Retain the [caller checks](09-fill-with/CALLERS.md) for the candidate. |
| [Recheck failures](10-recheck-failures/) | Both drivers reject ten simulated failures. The candidate also rejects two failed extractions that the original accepted. | Preserve the real kernel checks alongside these simulations. |
| [Missing plus diagnostic](11-compiler-fix/) | An isolated renderer probe fails on the original and passes with the one-line candidate. | Verify a separately approved compiler end to end before adoption. |
| [Control A measurements](12-bench/) | Retained LZ4 and ACL programs were timed with output checks. | Keep startup costs separate from algorithm benchmarks. |

Run the Go tests on Linux from this directory with `GOPROXY=off GOTOOLCHAIN=local go test -count=1 ./...`. These tests do not run the full proof suite. See the individual notes for provenance, pinned inputs, diagnostics and limits. For a change to the live compiler or standard library, follow the [roadmap](../ROADMAP.md) and perform fresh verification of the changed inputs.

## Open Rattle ports

The [follow-up survey](../docs/ECOSYSTEM.md#open-rattle-follow-up-30-december-2026)
records the pinned donor and selection. The [RC2 profile](candidate/)
combines [include discovery](13-includes/), [function promotion](14-fn-promotion/),
[specialization](15-specialization/), [O3 subtraction](16-subtract/) and
[guard bindings](17-guard-lets/). Check those changes on the staged source
tree before drawing conclusions about compiler behavior.
