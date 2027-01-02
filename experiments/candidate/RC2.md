# Rattler 0.1.0-rc.2 verification

RC2 passed the offline suites, independent replay of the verified CLI
and two private consumer checks on Linux amd64 on 30–31 December 2026.
The [opt-in profile](README.md#open-rattle-integration-010-rc2) combines
the five RC1 patches with [five Open Rattle ports](../../docs/ECOSYSTEM.md#open-rattle-follow-up-30-december-2026).
The [GitHub regression checks](../../ci/stand/) attest to control A on
the [frozen baseline](../../UPSTREAM.md).

## Compiler identity

| Input or output | Identifier |
|---|---|
| Reviewed profile and recovery driver | [`ab71a98d394723b9b836b734167d8d29fb2e0fc4`](https://github.com/glebvmx/rattler/commit/ab71a98d394723b9b836b734167d8d29fb2e0fc4) |
| Upstream commit | `3237c1496bb7566637d2bacf51c67d8c984d4e56` |
| Staged Git tree | `0910be818f0d294300395cfba2a0c40d577af4f7` |
| RC2 SHA-256, 111,904,288 bytes | `5aacba8b1d612a1d63e918c7bc3a2c0ed9b844bd33f535764a06f308b32da1aa` |
| RC1 SHA-256 for comparisons | `d2699f9affc68ac9ec1013098b578db56413570a3526e155bf78ea850892a353` |

The first attempt stopped at Stage 0 when Bash could not use process
substitution. The [single recovery](boot/#single-stage-0-recovery)
checked the failed attempt's records and used a clean root with the
corrected descriptor link and the same compiler inputs. It finished
in 2 h 46 min 12 s. Stages 4 and 5 matched recursively. Both optimized
executables and the copy used for QA matched the RC2 digest above.
This establishes a fixed point on this host.

## Offline QA

The [QA driver](qa/) used Bazel 9.3.1 with downloads disabled and a
locked dependency graph. The following commands exited successfully
in one output root. Times include driver overhead and exclude the
pause between the ordinary suite and the proof suite.

| Step | Result | Elapsed |
|---|---|---:|
| `test //...` | All 4,096 ran and passed | 1 h 31 min 49 s |
| `test //compiler:proved //compiler:verdicts` | 307 passed, 304 executed in this step | 32 min 36 s |
| `build //compiler/cli/verified` | Verified CLI target built | 32 s |
| Configured verdict query | 566 ordered directories, 569 with test logic | 16 s |

The three cached results came from the preceding suite in the same
run. They were `//compiler:lemmas_test`, `//tools/tracer:tracer_verdict_test`
and `//tools/tracer/trace:trace_test`. The configured plan matched RC1.
The full ordered list includes the backend, front end and shared test
logic directories described in the [replay procedure](qa/#scope-of-the-replay).

## Independent replay

An isolated second root generated the tables, logic hashes and compiler
source hash, then built the listing tool in 1 h 31 min 10 s.
The tool produced the verified CLI's MIR in 22 min 12 s. Both steps
ran before the QA output mount became visible to replay.

The [reference front end](../../rattle/reference/stage0/stage0.sh)
reported the same 146 skipped records and 55 filtered paths as RC1.
The ordered list of 11 uncompiled paths matched byte for byte, including
two occurrences of `core::num::_::mul_add`. Deduplication explains the
ten names printed in the log. The last two numerical callee IDs moved
by two. They still identify `nearest` and `float_remainder`.

The claim listing matched RC1 byte for byte. Both AnTT kernels
(`new` and `proved`) checked the final inputs. Their cache reports
differed from RC1 in one count. The elaborator theorem cache had 804
checked modules, up from 803. The extra module was
`ImplWalkAShareLets` from [RND-17](../17-guard-lets/).

| Dependency report | Other items | Items using native answers | Axioms |
|---|---:|---:|---|
| `Listing.claim` | 25,095 | 14,037 | None |
| `Final.is_proved` | 3,572,265 | 2,272,396 | None |

Each kernel reported 571 cache records. The omission counts matched
RC1 in every record. Totals per kernel were zero files with statements
alone, 16,970 second files with the same items and 28 other unread files.
The generated sources matched QA. The final recheck took 43 min 13 s
and confirmed that `build/verified` meets [the CLI claim](../../rattle/bootstrap/recheck/claims/verified.antt).
Its 11 backend stubs matched RC1 byte for byte and overflow on call.

| Replay output | SHA-256 |
|---|---|
| `listing` | `5b8eb6660b68f81eeebaf2659488044c7ad1fcd59002dcd1e517acd08a0280ab` |
| `verified.mir` | `992d5a36d93faa1b2061dc5943441fa95b07f17045afa8738fc0d57db57270ad` |
| `verified` | `e0230bcbb6203251715592457d5df7ac8458f92ea73691227642c2753827b358` |

## Regression evidence

| Port | Observation with RC2 |
|---|---|
| [RND-13](../13-includes/) | Both ordinary and comment-separated `include_str!` calls produced MIR. Removing the file gave the expected error and no MIR. |
| [RND-14](../14-fn-promotion/) | Result promotion worked. The parameter and mixed higher-ranked cases produced the expected diagnostics. |
| [RND-15](../15-specialization/) | Both session backends passed the edit, restore and layout tests with fresh builds as controls. |
| [RND-16](../16-subtract/) | The shape tests passed. Both optimized programs matched the ten boundary cases and the 100-million-iteration result. |
| [RND-17](../17-guard-lets/) | Interpretation returned zero. The unsupported nested alternatives and the configured alternative limit each gave the expected error. |

Three deliberately damaged proofs failed at the intended obligations
in `Promotion.antt`, `LimbWords.antt` and `ImplWalkAShareLets.antt`.
The restored source digests matched. Six library caller theorems
passed and ten false claims failed for their expected reasons.
The [sealed verdict](../03-proof-sources/) accepted the original
copy. Both the snapshot check and the stale-proof check rejected the
edited source.

## Private consumer checks

These tests used isolated, reviewed adaptations of two source snapshots.
The version labels below identify private fixtures. Published consumers
retain their own acceptance policies and toolchain pins.

**LZ4 0.1.9.** The [source snapshot](https://github.com/glebvmx/rattle-rnd/tree/c7f364cad6d2a035d8598826878709864da002af)
initially rejected all three proof digests. Compared with RC1, the
contracts, theorem and typing files differed only in the source hash
header. Both AnTT kernels checked the same 6,353 inputs as RC1. All four
claim reports listed zero axioms. Native answers remain trusted.
The reviewed private profile `4edafe52be0ef19dd2f18547e4bf1faac870eddb`
checked the retained outputs with zero new Bazel actions. It passed
64 strict round trips against liblz4, 5,811 blocks, 85 CLI checks and
5,771 differential cases including 4,096 fuzz inputs.

**ACL 0.0.16-rc.1.** The [source snapshot](https://github.com/glebvmx/rattle-acl-engine/tree/2db62532f3745fd6a5d6f7f42ecd013114816cdd)
used private profile `c778c39e301220fd9ce653027be24f18a431e17d`.
The first dependency lookup stopped before analysis. Correcting the
offline cache location allowed the suite to proceed. All 343 required
offline checks passed. Each of `--go` and `--netns` passed all 407
required checks, including 147 top-level tests and five QEMU power-cut
scenarios. Both reported the live RC2 digest. The classifier and wire
probe matched their verdicts byte for byte.

## Measurements

All three series ran sequentially on logical CPU 14 of a shared
Ryzen 9 5900X host running Debian 13 and Linux 6.12.122. Each used
three warmups and ten measured rounds on 31 December. The paired
series alternated which compiler or program ran first. All reported
times include scheduling. The raw records stay with the private run.

### Incremental builds

For each compiler, each round started a new unproved session using
its own prebuilt core and dependency files. The [session fixture](../15-specialization/)
first returned 6. Four successive edits had to return 16, 26, 6 and
36 in both incremental and fresh builds. Timers covered the request
through the incremental reply or the whole fresh compiler process.
Running the resulting programs was outside both timers.

The first warmup stopped before recording a sample because the harness
expected empty diagnostics. The CLI emits one notice per unproved build.
The corrected harness checked that exact notice, compared the diagnostics
after each edit and cleared them between requests. All 104 edit pairs
in the complete series passed those checks and the exit-code comparison.

| Change | Incremental RC1 / RC2, µs | Fresh RC1 / RC2, µs | Paired incremental difference, µs |
|---|---:|---:|---:|
| Ordinary function body | 13,293 / 13,648.5 | 5,771.5 / 5,730 | +343 |
| Generic body | 4,990 / 5,022 | 5,380 / 5,386.5 | +32 |
| Restore original | 4,845 / 4,848 | 5,425.5 / 5,404.5 | +14.5 |
| Struct layout | 6,575 / 6,679 | 5,194.5 / 5,170 | +107 |

Each entry is a median. The last column pairs RC2 minus RC1 within
each round before taking the median. The first edit took longer with
RC2 in all ten pairs, by 281–486 µs. The other three edits had differences
in both directions. This fixture showed no incremental speedup.

### O3 subtraction

The [100-million-iteration chain](../16-subtract/) ran from process
start through output and exit. Every result matched the expected line.
Both executables were 86,656 bytes. In `subtract_many`, disassembly
showed five `sub` and zero `sbb` instructions for RC1, and zero `sub`
and five `sbb` for RC2.

| Program | Median, ms | Min–max, ms |
|---|---:|---:|
| RC1 | 78.107 | 78.084–78.202 |
| RC2 | 36.548 | 36.504–36.584 |

RC2 finished earlier in all ten pairs. The median reduction within
pairs was 41.5695 ms. Both comparisons cover the combined profile on
one machine. They cannot isolate a single patch or predict other workloads.

### Shared consumer programs

The retained `decompress`, `check_acl` and `wire_probe` executables
were byte-identical across A, RC1 and RC2 and matched their verdicts.
One [process-level series](../12-bench/) therefore covered all three.
Decoding a 4 MiB output took a median 2.285 ms (2.254–2.671 ms).
Launching 100 classifier and wire-probe pairs took a median 30.514 ms
(30.203–30.706 ms). These times include process startup and file I/O.

## What remains trusted

The [recheck](../../rattle/bootstrap/recheck/README.md#what-is-trusted)
connects the verified CLI executable to its specific claim. That claim
applies on success, assumes valid input MIR within its limits and permits
immediate overflow. It excludes the CLI's own MIR production step.
It gives no proof of the linked bootstrap stages, termination, cache
invalidation or general compiler correctness.

The trusted computing base includes the reference front end, the
specifications and their generated types, MIR semantics, x86-64 and
Linux models, the AnTT kernels and their toolchain, native answers,
the staging and replay scripts and the host. The proved kernel's
theorem excludes sealing. The [backend assumptions](../../rattle/bootstrap/BACKEND.md#what-is-trusted)
also apply. The new promotion proof establishes a helper precondition.
The [variance rule](../14-fn-promotion/#higher-ranked-lifetimes-and-proof-scope)
still needs a separate soundness argument.
