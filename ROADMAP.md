# Roadmap

<a name="rattler-v010"></a>

## Source release v0.1.0

**RATTLER-05 completed.** [v0.1.0](https://github.com/glebvmx/rattle/releases/tag/v0.1.0) was published on 31 December 2026 as the first source release. The [tag](https://github.com/glebvmx/rattler/tree/v0.1.0) pins the preserved compiler and patch series. The release archive supplies the ten reviewed changes together.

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

A systems programming language with formal verification.

These are planned GitHub paths under `glebvmx`. Check the repository ID and the destination immediately before each rename. Keep the old path reserved for redirects.

| Current repository | Planned name | Subject |
| --- | --- | --- |
| `rattler` | `qedran` | Systems programming language with formal verification |
| `rattler-ip` | `ip-prefix` | IPv4 and IPv6 addresses and prefixes |
| `rattler-arp` | `arp` | Ethernet address resolution |
| `rattler-icmp` | `icmp` | ICMPv4 and ICMPv6 design |
| `rattler-ndp` | `ndp` | IPv6 Neighbor Discovery design |
| `rattler-tcp` | `tcp` | TCP segment and option design |
| `rattler-udp` | `udp` | UDP datagram and checksum design |
| `rattler-stp` | `stp` | Spanning Tree Protocol elections |
| `rattler-switch` | `l2-switch` | Ethernet switching and VLAN forwarding |
| `rattler-lean` | `stp-lean` | STP proofs in Lean 4 and AnTT |
| `rattler-nos` | `qedran-nos` | Experimental network operating system |

Preserve Go import paths, Bazel module names and published archives. For example, the IP repository can move to `ip-prefix` while NOS keeps its dependency on `rattler_ip` version `0.6.5`. Verify the pinned archive digest and extraction path from a clean consumer.

Give each repository an English description and relevant GitHub topics. State whether the work is a design, an experiment or an implementation. Link the README to its documentation and evidence. Keep historical names in release and research records.

See [Contributing](CONTRIBUTING.md) for how to propose and verify one item.
