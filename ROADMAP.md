# Roadmap

<a name="rattler-v010"></a>

## Source release v0.1.0

**RATTLER-05 completed.** [v0.1.0](https://github.com/glebvmx/rattle/releases/tag/v0.1.0) was published on 31 December 2026 as the first source release. The [tag](https://github.com/glebvmx/qedran/tree/v0.1.0) pins the preserved compiler and patch series. The release archive supplies the ten reviewed changes together.

[Download the source archive](https://github.com/glebvmx/rattle/releases/download/v0.1.0/rattler-0.1.0-source.tar.gz) · [SHA256SUMS](https://github.com/glebvmx/rattle/releases/download/v0.1.0/SHA256SUMS) · [Verify and restore](UPSTREAM.md#restore-the-v010-sources)

Archive SHA-256

```text
7e319bab236f8d59e5236bad1b1f0a20f28a824913b22e6fbbc530f86fc69783
```

Offline recovery matched all 59,156 entries from a clean checkout with the RC2 profile applied. The restored Git tree is `0910be818f0d294300395cfba2a0c40d577af4f7`. The [distribution inventory](release/RELEASE.md) records origins, licenses and modifications. The [recovery procedure](release/README.md) covers checksums, notices and comparison with a full clone.

Independent compilation from public inputs and cross-machine reproducibility remain open under [RATTLER-02](#public-independent-verification) and [RATTLER-01](#cross-machine-reproducible-bootstrap).

## Preserve the research release

The first milestone covers provenance, attribution, independent backup, restoration, protected refs and release integrity. Compiler behavior stays unchanged. The original Git tree and the existing compiler package have been restored and checked locally.

## Establish evidence

The two authorized [offline controls](ci/stand/README.md#offline-controls) are complete. Preserve the dependency archive, control A and the [verification records](VERIFICATION.md#ci-scope) for upstream, LZ4 and ACL. Keep B for comparison. Cross-machine reproducibility and broader independent proof coverage remain open. No further bootstrap is authorized for this baseline.

## Evaluate future changes

Compare the compiler, AnTT, assurance boundaries and CI of related projects. Review candidate improvements one at a time with pinned origins, licenses, compatibility tests and independent review. No third-party change enters the preserved snapshot.

See the [ecosystem comparison and backlog](docs/ECOSYSTEM.md). See the [adoption order, registry proposal and proof coverage](docs/ADOPTION.md). Keep a separate pull request per candidate. Each proposal needs provenance, compatibility evidence, a description of changed trust assumptions and independent review.

## Development process

Keep `main` stable. Integrate topic branches through `develop` and promote reviewed snapshots to `main`. The baseline source paths are frozen for this milestone. Require CI on the exact head and resolve review threads before merging. The maintainer records the independent review result against that revision. A status entered by the maintainer is not a separate GitHub approval. Withhold it on failed or incomplete required regressions.

## Compiler development

Use the [preserved compiler and RC2](experiments/candidate/RC2.md) for fast regression checks. Keep results for each compiler separate. A new candidate needs its own [verification evidence](VERIFICATION.md), including proof checks and both consumers.

| Priority | Item | Acceptance criteria |
|---|---|---|
| P0 | RATTLER-06 · Command names | Check the primary command `qedran` and its relative alias `rattle` in CI. The former `rattler` command belongs to earlier checkouts. |
| P0 | [RATTLER-07](experiments/18-regression/) · Compiler regressions | Run pinned A and RC2 in isolation. Cover positive and negative diagnostics, guard bindings and interpreted results without a bootstrap. |
| P0 | [RATTLER-08](experiments/18-regression/#backward-compatibility) · Backward compatibility | Compare both command names and old programs on both compilers. Check output, exit codes, diagnostics and a native ABI example. Document any intentional differences. Run the [source and package matrix](experiments/18-regression/CONSUMERS.md) on both profiles. |
| P1 | [RATTLER-03](#first-compiler-fix) · Missing plus | Check the proposed wording on a separately approved candidate. |
| P1 | RATTLER-09 · Selective Bazel tests | Select affected configured targets and run them with their dependencies. Distinguish analysis from executed tests. [Seven of ten candidates ran](experiments/19-selective/MATRIX.md) using forward paths. [A separate pool](experiments/19-selective/SHARED.md) selected ten tests for one library and zero for an unrelated input. Wider coverage remains open. |
| P1 | RATTLER-10 · Incremental performance | Investigate the [343 µs paired slowdown](experiments/candidate/AUDIT.md#incremental-specialization) with the same edits, alternating order and fresh builds as controls. |
| P1 | RATTLER-11 · Proof coverage | Trace the [seven library dependencies](docs/ADOPTION.md#what-the-retained-proof-suite-covers) without a linked direct pass before proposing new theorems. |
| P1 | [QEDRAN-03](#parallel-mir-generation) · Parallel MIR generation | Investigate whether the independent replay can generate the verified CLI’s MIR faster while preserving its exact bytes and both kernel checks. |
| P2 | RATTLER-12 · Further ports | Evaluate [other forks](docs/ECOSYSTEM.md) one change at a time, with provenance, licensing, rejection cases and compatibility evidence. |

## Backlog

The following items are proposals. They do not authorize another bootstrap of the preserved version, changes to protected paths or the publication of binaries. The [project plan](docs/ctx/project.yaml) also records RATTLER-01 through RATTLER-04.

### Cross-machine reproducible bootstrap

**RATTLER-01.** For a future authorized candidate with changed build inputs, compare isolated cold builds on two independently provisioned Linux x86-64 machines. Preserve the identity of the toolchain, source, dependencies and environment on each host. Record paths, timestamps and parallelism. Compare stages 4 and 5 within each build and compare the final Rattle and AnTT bytes across hosts. Publish the comparison method and any unexplained differences. Keep the existing A/B record as a same-host measurement. Follow the [comparison procedure](docs/inputs/PUBLIC.md#future-cross-machine-comparison).

### Public independent verification

**RATTLER-02.** The [inventory](docs/inputs/) and [public resolution record](docs/inputs/PUBLIC.md) identify source pins, the consumer lock, licensing evidence and the cache preparation steps. A [second host](docs/inputs/PUBLIC.md#second-host-recovery) verified all 170 packages against signed indexes, ran public checks in an isolated root and recovered v0.1.0 offline. Complete the redistribution review and document the remaining host dependencies for a full OS reconstruction.

Have an external reviewer start from a clean public checkout with no project credentials. Record which source, offline, dual-kernel, negative and consumer checks can be repeated, which inputs remain unavailable and how results differ. Publish a sanitized record. Keep maintainer attestations and private executables out of this path. See [current limits](BUILD.md#building-outside-the-project).

### First compiler fix

**RATTLER-03.** The [missing plus diagnostic](experiments/11-compiler-fix/) has a minimal reproducer, a one-line candidate outside the frozen paths and an isolated failing-before, passing-after test. The running compiler still has the original diagnostic. Compare proof obligations, diagnostics, CLI and ABI compatibility and both pinned consumers. Require independent review and a separately approved development path before adopting the fix.

### Parallel MIR generation

**QEDRAN-03.** Keep the [single-threaded replay](rattle/bootstrap/recheck/mir.sh) as the default and reference. [Stage 0](rattle/reference/README.md#known-faults) can store computed constants in thread-local memory. Before testing parallel execution, establish that references cannot outlive their threads in [`listing mir`](rattle/compiler/cli/listing/src/main.rt). Identify work the [front end](rattle/compiler/cli/verified/src/front.rt) can safely run concurrently while preserving crate dependencies and output order. If the runtime cannot support this, record the limitation and stop.

Compare one and multiple threads in isolation with the same pinned executable, source archive and crate order. Measure elapsed time, CPU time and peak memory for MIR generation separately from building `listing` and checking proofs. Require byte-identical `verified.mir` across repeated trials and matching diagnostics and exit codes on invalid inputs.

Recheck the same CLI claim with both AnTT kernels (`new` and `proved`) under unchanged assumptions. The [claim excludes MIR generation](rattle/bootstrap/recheck/README.md#what-a-compilers-claim-leaves-out), so report these checks separately from the byte comparisons.

### Automated documentation checks

**RATTLER-04.** The [offline checker](ci/docs/README.md) runs in Baseline inputs. It checks relative links, fragments, images, the badge, the original README blob and the former fork path. Run the external audit separately on reviewed URLs and investigate missing or inconclusive responses. Continue visual review for layout and unsupported Markdown.

### Short-lived credentials for GitHub Actions

**RATTLER-13.** Keep the current GitHub-hosted runners and read-only workflow permissions. Evaluate OpenID Connect (OIDC) with Vault HA for future jobs that need private inputs. Grant token issuance only to the approved job. Bind each Vault role to the intended audience, repository ID, trusted workflow and protected ref or environment. Keep public pull request checks independent of Vault.

Before adoption, demonstrate a short-lived, least-privilege grant on an approved revision. Show that forks, untrusted refs, a different repository and expired credentials are rejected. Verify that audit records identify the run without exposing secrets in logs or artifacts. Document revocation and rollback to the current workflow. Evaluate an isolated runner for trusted workloads separately.

### Repository continuity

The [standalone repository](docs/MIGRATION.md) keeps its GitHub identity during the Qedran rename. The [draft task plan](docs/ctx/project.yaml) preserves the RATTLER task IDs. The archived fork retains the RATTLE-FORK history and the original release assets.

See the [networking projects](docs/ECOSYSTEM.md#networking-projects) for the scope of the seven new designs.

#### Public repository names

**QEDRAN ∎ — Quod Erat Demonstrandum.**

Designed for AI. Verified by mathematics.

These public repositories moved in place under `glebvmx`. The checks compared repository IDs, branches, tags, releases and visibility before and after the move. Keep the former names reserved for redirects. The links below record the migration PRs and their push checks. They do not imply new protocol or compiler proofs.

| Project | Migration PR | Main revision and CI |
| --- | --- | --- |
| [IP Prefix](https://github.com/glebvmx/ip-prefix) | [#16](https://github.com/glebvmx/ip-prefix/pull/16) | [0d5ec034](https://github.com/glebvmx/ip-prefix/actions/runs/53196658069) |
| [ICMP](https://github.com/glebvmx/icmp) | [#3](https://github.com/glebvmx/icmp/pull/3) | [b6402cab](https://github.com/glebvmx/icmp/actions/runs/53194981372) |
| [NDP](https://github.com/glebvmx/ndp) | [#3](https://github.com/glebvmx/ndp/pull/3) | [4d680c71](https://github.com/glebvmx/ndp/actions/runs/53195851611) |
| [TCP](https://github.com/glebvmx/tcp) | [#3](https://github.com/glebvmx/tcp/pull/3) | [0560a805](https://github.com/glebvmx/tcp/actions/runs/53195263749) |
| [UDP](https://github.com/glebvmx/udp) | [#3](https://github.com/glebvmx/udp/pull/3) | [cc8d2407](https://github.com/glebvmx/udp/actions/runs/53195653401) |
| [STP Lean](https://github.com/glebvmx/stp-lean) | [#3](https://github.com/glebvmx/stp-lean/pull/3) | [ca3889a6](https://github.com/glebvmx/stp-lean/actions/runs/53197124413) |
| [Qedran NOS](https://github.com/glebvmx/qedran-nos) | [#9](https://github.com/glebvmx/qedran-nos/pull/9) | [595056da](https://github.com/glebvmx/qedran-nos/actions/runs/53197059603) |
| [ACL Engine](https://github.com/glebvmx/acl-engine) | [#2](https://github.com/glebvmx/acl-engine/pull/2) | [7ba31ffc](https://github.com/glebvmx/acl-engine/actions/runs/53197272803) |
| [ARP](https://github.com/glebvmx/arp) | [#19](https://github.com/glebvmx/arp/pull/19) | [207578b9](https://github.com/glebvmx/arp/actions/runs/53212062021) |
| [STP](https://github.com/glebvmx/stp) | [#20](https://github.com/glebvmx/stp/pull/20) | [d5ce9694](https://github.com/glebvmx/stp/actions/runs/53206431081) |
| [Switch](https://github.com/glebvmx/l2-switch) | [#87](https://github.com/glebvmx/l2-switch/pull/87) | [6da2efe0](https://github.com/glebvmx/l2-switch/actions/runs/53207474434) |

[BGP-4](https://github.com/glebvmx/bgp/blob/main/ROADMAP.md) starts independently from an empty implementation. Its first [fixtures](https://github.com/glebvmx/bgp/blob/main/HANDOFF.md) specify expected KEEPALIVE results. No implementation or proof is claimed.

**Network stand checks.** The reviewed [STP revision](https://github.com/glebvmx/stp/commit/cb9d72beb25509bc149538867b9b48455dc2b7d6) matched 44 pinned outputs and rejected 14 negative controls. The [switch revision](https://github.com/glebvmx/l2-switch/commit/f4f4547ed1c4f3defc967c92796155643cfb2a6c) matched 104 pinned outputs. Its QEMU check compared 31 frames, ten dynamic entries and one port flush. The driver used a mix of cached and executed actions.

The [ARP review head](https://github.com/glebvmx/arp/commit/e6da7770ec3c35db5a8709aa0ca30ec209e0f50a) and [merge commit](https://github.com/glebvmx/arp/commit/207578b9dc8f9c0bcddc80f9f9c5dedacdb0f519) each rejected 58 negative controls and passed the race and isolated Linux peer tests. The two runs produced 148 identical records and matching CLI output. Both checked six previously prepared Bazel outputs against their pins without rebuilding them. These checks cover the named fixtures and revisions. They do not establish interoperability with a live deployment or correctness of the compiler.

All 56 published assets across these three repositories matched their recorded sizes and SHA-256 digests through both the old and new download URLs. The [project catalogue](docs/ECOSYSTEM.md) retains its original proof and release revisions.

**Consumer check.** In an isolated directory, the old and new GitHub download paths yielded the same pinned SHA-256 for each archive below. The tar entries shared the expected extraction prefix. The root `MODULE.bazel` declared the original name and version. This checks archive continuity only. It does not run a consumer or repeat earlier performance measurements.

| Consumer | Module and extraction prefix | Archive SHA-256 |
| --- | --- | --- |
| NOS | [`rattler_ip-0.6.5`](https://github.com/glebvmx/ip-prefix/releases/tag/v0.6.5) | `95e4d678c6e27926494e03a623d90a91e8c10f31054d3e8ecf230a23c4e6872c` |
| Switch and NOS | [`rattle_net_acl-0.0.2`](https://github.com/glebvmx/acl-engine/releases/tag/v0.0.2) | `8738a584b22b9077d59ccbe0b8c04f67481fe67a147facd7d8fc88274c47f805` |

**Compiler repository renamed on 2 January 2027.** [Qedran](https://github.com/glebvmx/qedran)
retained its repository ID, branches and tags. The [migration record](docs/MIGRATION.md#qedran-rename)
documents the change during candidate regression. The [independent history](UPSTREAM.md#qedran-history)
preserves the previous branch tips for auditing. Candidate regression
remains a separate check. Keep published Go imports, Bazel modules and
archived filenames stable.

Give each repository an English description and relevant GitHub topics. State whether the work is a design, an experiment or an implementation. Link the README to its documentation and evidence. Keep historical names in release and research records.

See [Contributing](CONTRIBUTING.md) for how to propose and verify one item.
