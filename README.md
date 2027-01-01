<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/qedran/svg/vertical-dark.svg">
    <img src="docs/brand/qedran/svg/vertical-light.svg" width="224" alt="QEDRAN — Quod Erat Demonstrandum.">
  </picture>
</p>

<h1 align="center">Designed for AI. Verified by mathematics.</h1>

<p align="center">
  <a href="https://github.com/glebvmx/rattler/actions/workflows/baseline.yml?query=branch%3Amain"><img src="https://github.com/glebvmx/rattler/actions/workflows/baseline.yml/badge.svg?branch=main&amp;event=push" alt="Baseline CI on main"></a>
</p>

Qedran is an independent research language for systems programming with AI agents.
An agent can propose code and a contract. [AnTT](antt/README.md) checks a proof against that contract.
Each result depends on its specification, model and assumptions. **Full compiler correctness remains open.**

[qedran.dev](https://qedran.dev/) · [Brand guide](BRAND.md) · [Quick start](#quick-start) · [Language guide](rattle/docs/GUIDE.md) · [Verification evidence](VERIFICATION.md) · [Networking projects](#projects-and-verified-properties)

## When does a packet expire?

[IP Prefix](https://github.com/glebvmx/rattler-ip/blob/397571a1da4f6f0c2d7cf5c7e5502a5d9ded92d0/forward/src/lib.rt#L8-L12) models a single hop. If a packet has one hop left, forwarding it would exhaust its budget. The function returns `None` in that case.

```text
pub fn decrement(hops: u8) -> Option<u8>
    ensures { result ≡ specs.next hops }
{
    if hops <= 1 { None } else { Some(hops - 1) }
}
```

With two hops left, `decrement(2)` returns `Some(1)`. Both zero and one give `None`.
The `ensures` clause ties the result to the [AnTT specification](https://github.com/glebvmx/rattler-ip/blob/397571a1da4f6f0c2d7cf5c7e5502a5d9ded92d0/forward/specs/Lib.antt#L9-L10).
The contract covers the counter alone. It says nothing about route selection or packet delivery.

<!-- catalog:begin -->
## Projects and verified properties

Contracts and AnTT proofs specify which packets a switch may send
and which blocks a decoder may accept. Six projects below report verified
properties using the preserved upstream compiler (control A).
A seventh checks the same STP theorem in standalone AnTT and Lean 4.

| Project | Domain | Verified properties | Status |
| --- | --- | --- | --- |
| [ARP](https://github.com/glebvmx/rattler-arp) | LAN | [Codec round trip](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Codec.antt) | Verified |
| [IP Prefix](https://github.com/glebvmx/rattler-ip) | IPv4/IPv6 | [One fragment per byte](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/proofs/Unique.antt) | Verified |
| [STP](https://github.com/glebvmx/rattler-stp) | Ports | [Classic delay bound](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/gate/proofs/Safety.antt) | Verified |
| [STP in Lean 4 and AnTT](https://github.com/glebvmx/rattler-lean) | Static STP | Conditional convergence in [AnTT](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/antt/src/Proof.antt#L79) and [Lean 4](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/lean/STP/Proof.lean#L97) | Verified |
| [Switch](https://github.com/glebvmx/rattler-switch) | Bridge | [One copy per eligible port](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/bridge/proofs/Pipeline.antt) | Verified |
| [ACL Engine](https://github.com/glebvmx/rattle-acl-engine) | Policy | [Policy coverage](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/checks/proofs/Coverage.antt) | Verified |
| [LZ4](https://github.com/glebvmx/rattle-rnd) | Codec | [Strict block endings](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Trace.antt) | Verified |

**Verified** applies only to the linked property. See the
[full catalogue](docs/ECOSYSTEM.md#built-with-qedran) for assumptions,
checked commits, tests and tools. No result establishes end-to-end correctness.

### Verification highlights

- **ARP** replay from phase zero requires the model to credit [three probe actions](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Acd.antt)
  before activation. The first announcement must wait at least 2 seconds
  after the last probe.
- **IP Prefix** reassembles [up to 8,192 fragments in any order](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/specs/Transit.antt)
  after a successful split under the [documented restrictions](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/README.md).
  Each fragment must arrive once, unchanged.
- **LZ4** strict mode requires [at least 5 final literals](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Strict.antt)
  and a last match starting at least 12 bytes before the output ends.
  Literal-only blocks are exempt.
<!-- catalog:end -->

[Language guide](rattle/docs/GUIDE.md) · [Compiler](rattle/compiler/) · [Quick Start](#quick-start) · [FAQ](#faq) · [Project Status](#project-status) · [Roadmap](#roadmap) · [Contributing](#contributing)

**Research use only.** Run the compiler, build scripts and proof tools in isolation on trusted inputs. There is no end-to-end correctness or production safety guarantee. See [Security](SECURITY.md).

## Quick Start

Clone [the repository](https://github.com/glebvmx/rattler) into a directory named `qedran` on Linux x86-64. With Git and GNU coreutils available, run the following from its parent directory.

```sh
cd qedran
sha256sum --strict -c ci/build-inputs.sha256
```

This checks eight files against the manifest in the checkout. For an independent check, select a trusted revision first and follow the [public verification steps](BUILD.md#public-checks). The repository does not ship a compiler binary.

To build a compiler from source, read the [requirements and limitations](BUILD.md#building-outside-the-project) and the [upstream bootstrap instructions](rattle/README.md#building-from-source). After the build, run the compiler from the repository root.

```sh
./bin/qedran --help
```

Add the checkout's `bin` directory to your `PATH` to run `qedran` from anywhere.

## FAQ

### What can I do with Qedran?

Specify how your code should behave and prove that it meets those contracts. Explore [parallel operations on slices](rattle/examples/chunks/) or follow a [small expression compiler](rattle/examples/exprc/) from its input to an x86 Linux executable.

### How does Qedran differ from Rust?

Qedran shares Rust’s ownership and borrowing syntax. In Qedran, a verified array access such as `a[i]` requires a proof that the index is in bounds. The compiler also supports a [Rust dialect](rattle/tests/dialect/README.md) with different rules for operations such as indexing and arithmetic.

### What is AnTT?

[AnTT](antt/README.md) is the proof assistant used for Qedran contracts and proofs. A `requires` clause states what a verified caller must establish. An `ensures` clause describes what holds when the function returns. The [guide to contracts](rattle/docs/GUIDE.md#contracts) explains how these clauses refer to program values.

### How do I build the Qedran compiler?

Check the [Linux x86-64 requirements](BUILD.md#building-outside-the-project). Follow the [baseline build instructions](rattle/README.md#building-from-source). Use an isolated environment for either build.

## Project Status

<a name="origins-and-compatibility"></a>

**Compiler baseline.** The [source and attribution record](UPSTREAM.md) identifies the compiler, standard library, AnTT proof assistant, x86 model, examples and bootstrap. The compiler and proof sources still match that snapshot. Qedran is independently maintained.

<a name="restore-the-v010-sources"></a>

**Source release.** [Download and restore v0.1.0](UPSTREAM.md#restore-the-v010-sources). The first source release ships the [RC2 profile](experiments/candidate/README.md) with changes to proof replay, library contracts, compilation and match guards. The [RC2 verification results](experiments/candidate/RC2.md) and [audit](experiments/candidate/AUDIT.md) cover that profile. The baseline remains unchanged.

### Bootstrap A/B

Two cold offline runs used separate workspaces on the same Linux x86-64 host. Each compared its last two optimized stages. The resulting compiler and AnTT executables matched across the two runs.

| Run | Elapsed | Compiler bytes |
| --- | ---: | ---: |
| A | 2:31:49.54 | 111,865,824 |
| B | 2:35:07.53 | 111,865,824 |

A is the retained reference. B is for comparison only. Cross-machine reproducibility remains unverified. See the [run record](ci/stand/README.md#offline-controls), [executable hashes](ci/stand/compiler.sha256) and [build inputs](BUILD.md#audited-inputs).

### Verification

The badge shows GitHub Actions on `main`. Actions checks the source, restores the upstream bundle and requires maintainer attestations for the exact commit. The heavier tests run separately. A green badge alone cannot establish the correctness of the compiler.

The [reference run](ci/stand/README.md#attesting-the-frozen-inputs) recorded 4,092 standard tests and 307 proof and verdict tests, including three cached results. The dual-kernel check covers the verified CLI claim. See the [proof log hashes](ci/stand/upstream.sha256), [coverage analysis](experiments/05-proof-coverage/), [trusted base](antt/README.md#trusted-base) and [limits of verification](VERIFICATION.md).

## Ecosystem

The [project catalogue](docs/ECOSYSTEM.md#built-with-qedran) follows current evidence. The baseline keeps separate manifests for [LZ4](ci/stand/lz4.sha256) and [ACL](ci/stand/acl.sha256).

Check the [package catalogue and release versions](docs/ECOSYSTEM.md#package-discovery) before selecting a dependency.

[Compatibility checks](VERIFICATION.md#compatibility) use pinned revisions. Later changes in either dependency require separate evaluation.

## Roadmap

The [compiler roadmap](ROADMAP.md#compiler-development) tracks selective Bazel tests, incremental compilation performance and proof coverage.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request against `develop`. Include a regression case and describe any effect on proofs, assumptions and compatibility. Retain the [license](LICENSE) and [notices](NOTICE).
