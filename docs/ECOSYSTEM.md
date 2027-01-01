# Ecosystem

<a name="built-with-rattler"></a>

<!-- catalog:begin -->
## Built with Qedran

This catalogue links claims to proofs and public checks for nine projects.
The [inventory](../ci/catalog/projects.tsv) records 18 repositories from
the 30 December 2026 survey and subsequent updates, including Qedran
itself. Each entry retains the revision used for its evidence. The
[account-wide check](../ci/catalog/README.md#refresh-against-github)
reports differences between this selection and the current public account.

**How to read the results.** A status describes the named property and
revision. **Verified** requires a reported successful proof check.
**Partially verified** means that only some obligations of the component
are covered. **Tested** records observed cases. **Implemented** identifies
code without a confirmed check here.

Six projects with verified properties pin **control A**, the preserved
[Anthropic Rattle build](../VERIFICATION.md) used by Qedran. This catalogue
reviews their published results. It does not repeat their builds or
attribute older results to changes in this fork. The trusted base includes
the specifications and contracts, Rattle lowering, the AnTT elaborator,
kernel, enabled native operations and cached inputs. Running the resulting
program also relies on code generation and the runtime. See the
[threat model](../rattle/docs/THREAT_MODEL.md). No entry establishes
end-to-end correctness. Artifact counts, imported declarations and test
cases are never counted as project theorems.

### Networking

#### [ARP](https://github.com/glebvmx/rattler-arp)

[2cd720a1](https://github.com/glebvmx/rattler-arp/commit/2cd720a140da9893985735153d4cb56f3517d16f) · [CI](https://github.com/glebvmx/rattler-arp/actions/runs/52801416687) · [v0.6.0](https://github.com/glebvmx/rattler-arp/releases/tag/v0.6.0)

**Verified** for the fixed Ethernet/IPv4 profile. The [28-byte codec](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/src/lib.rt)
[round trip](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Codec.antt) assumes opcode 1 or 2, 48-bit MAC addresses
and 32-bit IPv4 addresses. In a replay from phase zero,
[address conflict detection](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Acd.antt) requires three credited probes,
a wait of at least two seconds after the last probe and the first announcement
before use. The host supplies time, jitter and polls and sends the packets.
No sender authentication follows.

**Partially verified** for variable-width profiles. The [profile proofs](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Profiles.antt)
bound accepted lengths to 12–1,028 bytes. The general round trip has test
coverage only. For [Dynamic ARP Inspection](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Inspection.antt), a
newer binding update retains exactly the static cache rows in order.
The host supplies the binding data. The [ledger](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/PROOFS.md) records
a source check at `15aa47a1` and rejection controls.
CI confirms the separate stand result against the [artifact digests](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/ci/stand/proofs.sha256).

#### [IPv4 and IPv6](https://github.com/glebvmx/rattler-ip)

[92bffb06](https://github.com/glebvmx/rattler-ip/commit/92bffb065af1026c4607e86fec30a546a857e6f4) · [CI](https://github.com/glebvmx/rattler-ip/actions/runs/52801650395) · [v0.5.0](https://github.com/glebvmx/rattler-ip/releases/tag/v0.5.0)

**Verified** for [batch reassembly](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/src/lib.rt). On success,
[exactly one fragment](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/proofs/Unique.antt) supplies each payload
position. The [transit theorem](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/specs/Transit.antt) covers any
permutation of up to 8,192 fragments from a successful split. Each must
arrive once, unchanged, under the [shape, protocol and length conditions](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/README.md).
The IPv6 source profile starts with a terminal protocol immediately
after the base header. The [prefix proof](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/specs/Upper.antt)
covers first-header requirements including TCP, UDP and ICMPv6.
A [one-hop theorem](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/specs/EndToEnd.antt) compares forwarding the
restored datagram with forwarding each fragment once, assuming eligible
inputs and accounting for congestion marking. This is a conditional byte
comparison. It does not promise network delivery. The
[proof record](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/PROOFS.md) and [stand digests](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/ci/stand/proofs.sha256)
support a separate stand status. Hosted CI covers portable checks.

#### [Spanning Tree Protocol](https://github.com/glebvmx/rattler-stp)

[f26580f9](https://github.com/glebvmx/rattler-stp/commit/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719) · [CI](https://github.com/glebvmx/rattler-stp/actions/runs/52800799688) · [v0.7.0](https://github.com/glebvmx/rattler-stp/releases/tag/v0.7.0)

**Verified** for the classic [local port gate](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/timed/src/lib.rt). If a port is disabled
or blocking at tick `s`, [both-waits](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/gate/proofs/Safety.antt) rules out
forwarding before tick `s + 2d`. Every active Forward Delay
must be at least `d`. Successful steps use monotone time, the previous
returned state and the supplied role. This does not prove convergence or
transient loop freedom. See the [proofs and finite-state experiments](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/PROOFS.md)
and the [digests](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/ci/proofs.sha256) behind the stand status.
A separate [static convergence theorem](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/convergence/proofs/Network.antt)
assumes graph certificates, reliable deliveries and no faults, restarts
or timers. Correspondence of the implementation to those assumptions is
tested. In the separate [Rapid STP profile](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/rapid/proofs/Safety.antt),
Alternate and Backup ports discard. Its handshake can permit earlier
forwarding on a Designated port. Hosted CI runs portable checks.

#### [STP in Lean 4 and AnTT](https://github.com/glebvmx/rattler-lean)

[74405923](https://github.com/glebvmx/rattler-lean/commit/744059234d12c67db95a933be5cd2a589577a6d8) · [CI](https://github.com/glebvmx/rattler-lean/actions/runs/52831812836) · [v0.1.0](https://github.com/glebvmx/rattler-lean/releases/tag/v0.1.0)

**Verified** for a static delivery trace with a graph certificate.
[Lean 4](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/lean/STP/Proof.lean#L97) and
[standalone AnTT](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/antt/src/Proof.antt#L79)
prove empty queues and the certified target rank by the initial potential
bound. Each also excludes a parent cycle within one snapshot.
The [model](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/docs/theorem.md) excludes timers and failures.
It leaves transient forwarding safety open.

Hosted CI checks Lean and the benchmark report. The separate
[AnTT check](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/results/v0.1.0/antt.log)
uses the control A checker and a dual-kernel replay with native natural
arithmetic. The [120 measurements](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/results/v0.1.0/summary.md)
include startup and imports on one host.

### Systems

#### [Managed Ethernet switch](https://github.com/glebvmx/rattler-switch)

[38358e2b](https://github.com/glebvmx/rattler-switch/commit/38358e2b5da18d66b04d6acbf65b1c9848c04977) · [CI](https://github.com/glebvmx/rattler-switch/actions/runs/52804141617) · [v0.1.0](https://github.com/glebvmx/rattler-switch/releases/tag/v0.1.0) at `f7437579`

**Verified** for the [bridge pipeline](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/bridge/src/lib.rt). Every
[eligible port](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/bridge/proofs/Pipeline.antt) appears exactly once in
increasing ID order. Denial of a known unicast does not trigger flooding.
This assumes reachable states, a single writer, valid Ethernet II input and
supplied configuration and STP state. It says nothing about physical delivery.
The [proof ledger](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/PROOFS.md) separates these claims from an
[epoch model](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/model/src/Lib.antt) that trusts the native natural-number
extension. The [stand record](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/evidence/README.md) at checkpoint `3f32bbb7` includes two rejection
controls and 51,000 differential transitions across 1,000 seeds. These are
historical tests. The reviewed head uses a [257-bucket index](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/fdb/specs/Index.antt).
The [lookup proof](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/fdb/proofs/Lib.antt) connects chain search to the
first match in the ordered table, including collisions. Under the state
invariant, an accepted
[port flush](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/bridge/proofs/Trace.antt) removes a hit precisely when
the stored port matches the selected port. The controller chooses that
port. The separate stand status covers the indexed driver. Hosted CI
checks the portable subset.

#### [ACL engine](https://github.com/glebvmx/rattle-acl-engine)

[3da20654](https://github.com/glebvmx/rattle-acl-engine/commit/3da2065494799f745b0a2b53fc3e252cce823a9a) · [CI](https://github.com/glebvmx/rattle-acl-engine/actions/runs/52791351908) · [v0.0.13](https://github.com/glebvmx/rattle-acl-engine/releases/tag/v0.0.13)

**Verified** for valid certificates over normalized IPv4 TCP, UDP and ICMP.
The [generated certificate](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/checks/proofs/Certificate.antt) uses [coverage](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/checks/proofs/Coverage.antt)
over five policy lists to establish no unauthorized expansion, required
access and isolation. A refutation needs a violating packet. The
[verification guide](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/docs/verification.md) places JSON decoding, projection,
tool invocation and reporting outside the proof. It does not establish
kernel enforcement. The [128-rule example](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/docs/review-v0.0.13.md)
exercises shadow analysis. Hosted CI checks Go, the CLI and archives.
The release records the wider test run and the [offline proof requirement](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/docs/roadmap-v0.0.13.md).

### Compression

#### [Raw LZ4 blocks](https://github.com/glebvmx/rattle-rnd)

[c7f364ca](https://github.com/glebvmx/rattle-rnd/commit/c7f364cad6d2a035d8598826878709864da002af) · [CI](https://github.com/glebvmx/rattle-rnd/actions/runs/52685787543) · [v0.1.7](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.7) at `6f380435`

**Verified** for the [decoder contracts](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/src/lib.rt) on return.
[Strict soundness and completeness](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Trace.antt) link success to
a complete parse with a valid ending. Strict success preserves the
permissive output. With a match, the [ending rule](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Strict.antt)
requires at least five terminal literals and the last match to start at
least twelve bytes before the output end. The [window argument](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Window.antt)
covers logical bytes, excluding unused tails. Frames, allocation and
resource limits are outside the claim. See the [verification report](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/docs/VERIFICATION.md).
CI checks the stand status against [retained digests](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/ci/stand/proofs.sha256).

#### [Blood LZ4 comparison](https://github.com/glebvmx/blood-lz4)

[a67d63c8](https://github.com/glebvmx/blood-lz4/commit/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7) · [CI](https://github.com/glebvmx/blood-lz4/actions/runs/52522416038) · [v0.1.2](https://github.com/glebvmx/blood-lz4/releases/tag/v0.1.2)

**Tested** as a cross-language comparison. The [Rattle control](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/bench/rattle/src/main.rt)
uses `rattle-rnd` 0.1.5 with a [historical compiler package](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/cmd/rattlesetup/main.go).
Its [proof file](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/bench/rattle/proofs/Lib.antt) only selects a tactic.
The [differential record](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/results/v0.1.2/differential.txt) reports
2,423 fixtures and 1,235 control differences. The [Blood implementation](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/blood.md)
does not inherit the Rattle proofs. CI tests native code.

### Tooling

#### [Rattle package registry](https://github.com/glebvmx/rattle-registry)

[987fd1ac](https://github.com/glebvmx/rattle-registry/commit/987fd1acf5a665304ed5096c8030ea111ecd7106) · [trust policy](https://github.com/glebvmx/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/TRUST.md)

**Implemented** in this fork of the community Bazel registry. The
[scanner](https://github.com/glebvmx/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/tools/scan/src/lib.rt) includes an [AnTT lemma](https://github.com/glebvmx/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/tools/scan/proofs/VerdictLaws.antt)
relating an empty list of disallowed findings to membership in the allowlist.
Detection heuristics, I/O and other implementations are outside that lemma.
The [workflow](https://github.com/glebvmx/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/.github/workflows/proofs.yml) is source evidence only.
No matching CI run or release was found in this fork. The registry snapshot
does not establish current package availability.

### Checking this catalogue

Follow the [Go verification procedure](../ci/catalog/README.md). It checks
the recorded public inventory, pinned paths, CI runs, stand statuses and
release tags. A green run alone cannot establish what a proof covers.
<!-- catalog:end -->

## Ecosystem survey, 28 December 2026

This is a static comparison with the [original snapshot](../UPSTREAM.md). Git tree IDs, documentation and GitHub Actions runs provide evidence about structure and automation. The original survey did not import or execute external patches. Different IDs can reflect documentation alone. Matching kernels do not guarantee identical elaboration, trust assumptions or proof acceptance.

All five language repositories differ in the AnTT crates, compiler, bootstrap, logic and library trees, allowing for renamed paths in Rattlex. Test the pinned LZ4 and ACL sources before assuming source or ABI compatibility. CI counts below refer to the sampled commit.

| Project | Architecture and maintenance evidence | Trust and compatibility questions |
|---|---|---|
| [Open Rattle](https://github.com/openrattleorg/rattle/tree/2140cf993f1634d09f9cf400884f8d63a1e37439) | Adds a stack and a broad automation matrix. 88 runs include a [failure](https://github.com/openrattleorg/rattle/actions/runs/52362558565) and a [success](https://github.com/openrattleorg/rattle/actions/runs/52362299999). | Kernel and x86 trees differ. Map failures to actual proof jobs and isolate changes in the model and checker. Broad CI increases upkeep. |
| [rattlelang](https://github.com/rattlelang/rattle/tree/b7080eded1908c597dde0c3864d895fbcc1511f5) | Language and verification reporting focus. One [green workflow](https://github.com/rattlelang/rattle/actions/runs/52288506565). | Same kernel tree, changed x86 model. Check interrupted and incomplete results against the original API. Reporting tests look separable. |
| [Guizo](https://github.com/guizo-lang/guizo/tree/5e5ca37feffa5ce532a154e9d6cbeb49d337dd8c) | Retains the original layout and adds guizo. Three successful runs including [guizo-checks](https://github.com/guizo-lang/guizo/actions/runs/52357803426). On 29 December 2026 the GitHub API confirmed the result, but the public run page returned HTTP 404. | Kernel and x86 trees differ. Map proof targets, CLI and module names before extracting portable tests. |
| [Rattlex](https://github.com/chigwell/rattlex/tree/db029b78b3cfa5ab2d464a632f4116f709233bdf) | Renamed paths and Docker packaging. [Release collection passed](https://github.com/chigwell/rattlex/actions/runs/52265194421). | Kernel and x86 trees match. The simplified Docker build uses `--unproved`. Evaluate packaging in isolation and require original proof checks. |
| [papaonlegs/rattle](https://github.com/papaonlegs/rattle/tree/64f8b7b7ac9300b3c28d648a76f287503d69e31f) | Similar structure to Open Rattle, including slow-kernel and trusted-base work. No Actions runs found for the sampled SHA. | Both trees differ. Compare with Open Rattle to isolate unique changes. Maintenance and proof coverage remain uncertain. |
| [rattle-registry](https://github.com/papaonlegs/rattle-registry/tree/09a608b484460ae8ecac1c8de3acf8c121e62eb7) | Static Bazel registry. [Validation passed](https://github.com/papaonlegs/rattle-registry/actions/runs/52259623989). | No compiler or kernel. Resolution order and archive availability affect the supply chain. Retain module bytes separately. |

## Package discovery

Use [Rattle on Legs](https://rattle.onle.gs/m/rattle_lz4_block/) as a first place to look for community packages. Confirm the module name, maintainer, version and checksum against the publisher's release before using any source archive. This recommendation leaves the baseline's registry configuration, dependency pins and proof requirements unchanged.

On 29 December 2026, the [catalogue entry](https://github.com/papaonlegs/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/modules/rattle_lz4_block/metadata.json) listed `rattle_lz4_block` 0.1.2 and 0.1.3. The [0.1.3 source record](https://github.com/papaonlegs/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/modules/rattle_lz4_block/0.1.3/source.json) points to the publisher's GitHub release. The downloaded archive matched the registry digest and its module declaration matched the registry copy. The publisher had also released [0.1.6](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.6), which was absent from that catalogue snapshot. See the [compatibility record](../VERIFICATION.md#compatibility) for the revision used in verification.

Before adopting a Qedran registry, test the same pinned module in an isolated consumer with an empty cache. Compare its source bytes, lockfile, proof results and offline behavior with the original source. Document how to restore the index and permitted source archives independently.

## Selective backlog

See the [adoption plan](ADOPTION.md) for the experiment results and the proposed static registry.

1. Test verification status reporting on true, false and interrupted claims. Compare exit codes and reported outcomes. Inventory assumptions in slow-kernel and trusted-base jobs against both kernels and the original threat model.
2. Evaluate a local registry with identical lockfile and input hashes on a disconnected, empty cache. Evaluate portable Guizo checks and Rattlex packaging separately, requiring the same ABI, proofs and consumer results.
3. Review compiler, kernel and model changes individually. Require a licensed, pinned patch, a statement-level comparison, rejection tests and both consumers before any port. A single sample cannot establish long-term maintenance or soundness.

## Open Rattle follow-up, 30 December 2026

The comparison above describes the earlier survey. For the next review
we pinned [Open Rattle at 3e36b332](https://github.com/openrattleorg/rattle/tree/3e36b33204f26f2aefcc0f8431923b66215c3ecf).
[GitHub's comparison](https://github.com/openrattleorg/rattle/compare/2140cf993f1634d09f9cf400884f8d63a1e37439...3e36b33204f26f2aefcc0f8431923b66215c3ecf)
puts it 625 commits ahead of the surveyed revision. The review below is
selective. It also considers earlier changes, including the incremental
build and subtraction passes. A commit count gives no measure of quality.

The donor's top-level license matches the preserved Apache-2.0 license.
Its [notice](https://github.com/openrattleorg/rattle/blob/3e36b33204f26f2aefcc0f8431923b66215c3ecf/NOTICE)
adds Open Rattle attribution. Each port carries the applicable notice and
records its source. The AnTT, x86-model and compiler trees differ. Keep
Qedran’s pinned kernels, machine model, bootstrap script, verifier
settings and CI. The ported AnTT files are compiler proofs.

| Reviewed change | Decision and risk |
|---|---|
| [Include discovery](../experiments/13-includes/) | Take the token scan for string includes only. Preserve preamble, contract, alias and configuration handling. Lint, WebAssembly and byte includes are outside this port. |
| [Function promotion](../experiments/14-fn-promotion/) | Keep free lifetimes in parameters conservative. The type checker proof covers a helper premise. It cannot rule out every unsound promotion. |
| [Specialization](../experiments/15-specialization/) | Avoid collecting transitive exports for a prebuilt crate while keeping its exports for clients. Compare fresh and incremental callers after a generic edit. |
| [O3 subtraction](../experiments/16-subtract/) | Include the arithmetic lemmas and counterexample. Check the emitted instructions and boundary outputs before interpreting timings. |
| [Guard bindings](../experiments/17-guard-lets/) | Include the elaboration invariant. Check alternative order, failed bindings and rejection limits. |

These are [opt-in changes](../experiments/candidate/). A successful
donor workflow cannot certify the combined tree. A change in a consumer
benchmark cannot be attributed to one pass without further evidence.

## Networking projects

The following repositories describe proposed interfaces and acceptance cases. They have no verified protocol implementation or release. The historical catalogue above keeps the evidence for the revisions it surveyed.

| Project | First boundary | Later integration |
| --- | --- | --- |
| [BGP-4](https://github.com/glebvmx/bgp) | Frame messages from a TCP stream | Validate updates before routing policy |
| [OSPF](https://github.com/glebvmx/ospf) | Admit OSPFv2 Hello events | Check adjacency, SPF and OSPFv3 separately |
| [BFD](https://github.com/glebvmx/bfd) | Validate single-hop control packets | Report liveness to routing clients |
| [RIB](https://github.com/glebvmx/rib) | Select a winner for each exact prefix | Export a versioned forwarding snapshot |
| [IS-IS](https://github.com/glebvmx/isis) | Decode point-to-point Hello fields | Validate reachability and topology |
| [VRRPv3](https://github.com/glebvmx/vrrp) | Isolate advertisements by interface, family and VRID | Test failover under a controlled clock |
| [DHCP](https://github.com/glebvmx/dhcp) | Parse DHCPv4 options | Model DHCPv6 and relay handling separately |

The [NOS roadmap](https://github.com/glebvmx/rattler-nos/blob/main/ROADMAP.md) keeps these features outside the static router. Transit traffic through the router does not demonstrate protocol interoperability.
