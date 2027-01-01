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
It is derived from [Anthropic’s Rattle](UPSTREAM.md) and has no official affiliation with Anthropic.
An agent can propose code and a contract. [AnTT](antt/README.md) checks a proof against that contract.
Each result depends on its specification, model and assumptions. **Full compiler correctness remains open.**

[Brand guide](BRAND.md) · [Quick start](#quick-start) · [Language guide](rattle/docs/GUIDE.md) · [Verification evidence](VERIFICATION.md) · [Networking projects](#projects-and-verified-properties)

Earlier releases and research use the name **Rattler Lang**. The [migration plan](docs/MIGRATION.md#qedran-rename) preserves their original filenames, checksums and results.

[Historical pull requests](https://github.com/glebvmx/rattle/pulls) and the original releases remain in the [archive](UPSTREAM.md). Open new contributions here.

**[Download v0.1.0 sources (130 MiB)](https://github.com/glebvmx/rattle/releases/download/v0.1.0/rattler-0.1.0-source.tar.gz)** · [SHA256SUMS](https://github.com/glebvmx/rattle/releases/download/v0.1.0/SHA256SUMS) · [Release notes](https://github.com/glebvmx/rattle/releases/tag/v0.1.0) · [Verify and restore](#quick-start)

This [example from the Rattle test suite](rattle/tests/programs/separate/a/src/lib.rt#L23-L29) finds the larger of two bytes. The `ensures` clause expresses that promise in AnTT.

```rattle
#[inline]
#[total]
pub fn max(x: u8, y: u8) -> u8
    ensures { result ≡ specs.larger x y }
{
    if x < y { y } else { x }
}
```

For `max(3, 7)`, the result is `7`. The [proof](rattle/tests/programs/separate/a/proofs/Lib.antt#L21-L22) checks both branches against the [specification](rattle/tests/programs/separate/a/specs/Lib.antt#L8-L9) for every pair of bytes, including equal inputs.

<!-- catalog:begin -->
## Projects and verified properties

Rattle contracts and AnTT proofs specify which packets a switch may send
and which blocks a decoder may accept. Six projects below report verified
properties using the preserved Anthropic Rattle compiler (control A).
A seventh checks the same STP theorem in standalone AnTT and Lean 4.

| Project | Domain | Verified properties | Status |
| --- | --- | --- | --- |
| [ARP](https://github.com/glebvmx/rattler-arp) | LAN | [Codec round trip](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Codec.antt) | Verified |
| [IP](https://github.com/glebvmx/rattler-ip) | IPv4/IPv6 | [One fragment per byte](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/proofs/Unique.antt) | Verified |
| [STP](https://github.com/glebvmx/rattler-stp) | Ports | [Classic delay bound](https://github.com/glebvmx/rattler-stp/blob/f26580f99f8ba3ce3cca2ad1e11f0ebc706ab719/gate/proofs/Safety.antt) | Verified |
| [rattler-lean](https://github.com/glebvmx/rattler-lean) | Static STP | Conditional convergence in [AnTT](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/antt/src/Proof.antt#L79) and [Lean 4](https://github.com/glebvmx/rattler-lean/blob/744059234d12c67db95a933be5cd2a589577a6d8/lean/STP/Proof.lean#L97) | Verified |
| [Switch](https://github.com/glebvmx/rattler-switch) | Bridge | [One copy per eligible port](https://github.com/glebvmx/rattler-switch/blob/38358e2b5da18d66b04d6acbf65b1c9848c04977/bridge/proofs/Pipeline.antt) | Verified |
| [ACL](https://github.com/glebvmx/rattle-acl-engine) | Policy | [Policy coverage](https://github.com/glebvmx/rattle-acl-engine/blob/3da2065494799f745b0a2b53fc3e252cce823a9a/checks/proofs/Coverage.antt) | Verified |
| [LZ4](https://github.com/glebvmx/rattle-rnd) | Codec | [Strict block endings](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Trace.antt) | Verified |

**Verified** applies only to the linked property. See the
[full catalogue](docs/ECOSYSTEM.md#built-with-qedran) for assumptions,
checked commits, tests and tools. No result establishes end-to-end correctness.

### Verification highlights

- **ARP** replay from phase zero requires the model to credit [three probe actions](https://github.com/glebvmx/rattler-arp/blob/2cd720a140da9893985735153d4cb56f3517d16f/proofs/Acd.antt)
  before activation. The first announcement must wait at least 2 seconds
  after the last probe.
- **IP** reassembles [up to 8,192 fragments in any order](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/specs/Transit.antt)
  after a successful split under the [documented restrictions](https://github.com/glebvmx/rattler-ip/blob/92bffb065af1026c4607e86fec30a546a857e6f4/datagram/README.md).
  Each fragment must arrive once, unchanged.
- **LZ4** strict mode requires [at least 5 final literals](https://github.com/glebvmx/rattle-rnd/blob/c7f364cad6d2a035d8598826878709864da002af/specs/Strict.antt)
  and a last match starting at least 12 bytes before the output ends.
  Literal-only blocks are exempt.
<!-- catalog:end -->

[Language guide](rattle/docs/GUIDE.md) · [Compiler](rattle/compiler/) · [Quick Start](#quick-start) · [FAQ](#faq) · [Project Status](#project-status) · [Roadmap](#roadmap) · [Contributing](#contributing)

**Research use only.** Run the compiler, build scripts and proof tools in isolation on trusted inputs. There is no end-to-end correctness or production safety guarantee. See [Security](SECURITY.md).

## Quick Start

### Restore the v0.1.0 sources

Download [rattler-0.1.0-source.tar.gz](https://github.com/glebvmx/rattle/releases/download/v0.1.0/rattler-0.1.0-source.tar.gz) and [SHA256SUMS](https://github.com/glebvmx/rattle/releases/download/v0.1.0/SHA256SUMS) into an empty directory. This archive includes all ten reviewed changes. GitHub’s automatic source archives contain the preserved compiler and the patches separately.

On Linux, compare the archive digest in `SHA256SUMS` with the value below. Then verify the download and restore the sources using Bash, Git and GNU tools.

```text
7e319bab236f8d59e5236bad1b1f0a20f28a824913b22e6fbbc530f86fc69783  rattler-0.1.0-source.tar.gz
```

```bash
set -euo pipefail
sha256sum --strict -c SHA256SUMS
mkdir unpack
tar -xzf rattler-0.1.0-source.tar.gz -C unpack --no-same-owner
bash unpack/rattler-0.1.0/restore.sh ./src
```

The script checks the notices and reconstructs the reviewed tree in `./src`. Expect `0910be818f0d294300395cfba2a0c40d577af4f7`. See `src/rattle/README.md` for build instructions and the [recovery procedure](release/README.md) for comparison with a full clone. The release includes no prebuilt compiler.

### Check the preserved baseline

Use a full Git clone on Linux x86-64. To check the captured build inputs, run these commands from a trusted checkout with Git and GNU coreutils.

```sh
repo=glebvmx/rattler.git
git clone \
  "https://github.com/$repo"
cd rattler
sha256sum --strict -c \
  ci/build-inputs.sha256
```

This checks eight files against the manifest in the checkout. For an independent check, select a trusted revision first and follow the [public verification steps](BUILD.md#public-checks). The repository does not ship a compiler binary.

To build a compiler from source, read the [requirements and limitations](BUILD.md#building-outside-the-project) and the [upstream bootstrap instructions](rattle/README.md#building-from-source). Once `rattle/build/rattle` exists, try either command from the repository root.

```sh
./bin/qedran --help
./bin/rattle --help
```

Add the checkout's `bin` directory to your `PATH` to run `qedran`.
Update scripts that invoke the retired `rattler` command to use `qedran`.
The compatibility symlink `rattle` points to `qedran`. Both run the same
`rattle/build/rattle` executable, whose built-in help still says `rattle`.
Preserve both relative links when copying the checkout. The
[proposed help change](experiments/18-regression/#qedran-usage) remains experimental.

## FAQ

### What can I do with Qedran?

Specify how your code should behave and prove that it meets those contracts. Explore [parallel operations on slices](rattle/examples/chunks/) or follow a [small expression compiler](rattle/examples/exprc/) from its input to an x86 Linux executable.

### How is Qedran related to Anthropic’s Rattle?

Anthropic developed Rattle and released its compiler, standard library and proof tools. This fork preserves that [source snapshot](UPSTREAM.md) and maintains its own recovery procedures, compatibility checks and [experiments](experiments/). The baseline still uses the original language and compiler.

### How does Qedran differ from Rust?

Rattle shares Rust’s ownership and borrowing syntax. In plain Rattle, a verified array access such as `a[i]` requires a proof that the index is in bounds. The compiler also supports a [Rust dialect](rattle/tests/dialect/README.md) with different rules for operations such as indexing and arithmetic.

### What is AnTT?

[AnTT](antt/README.md) is the proof assistant used for Rattle contracts and proofs. A `requires` clause states what a verified caller must establish. An `ensures` clause describes what holds when the function returns. The [guide to contracts](rattle/docs/GUIDE.md#contracts) explains how these clauses refer to program values.

### Why do older links mention Rattler?

Rattler Lang was the previous name of Qedran. [Conda’s Rattler](https://github.com/conda/rattler) is an unrelated package management project.

### How do I build the Qedran compiler?

Check the [Linux x86-64 requirements](BUILD.md#building-outside-the-project). For v0.1.0, [restore the release](#quick-start) and follow the bootstrap instructions in `src/rattle/README.md`. For the preserved baseline, follow the [source bootstrap procedure](rattle/README.md#building-from-source) in a full clone. Use an isolated environment for either build.

## Project Status

**From Anthropic.** The [preserved snapshot](UPSTREAM.md) includes the Rattle compiler, standard library, AnTT proof assistant, x86 model, examples and bootstrap. The compiler and proof sources still match that snapshot.

**From Rattler.** [v0.1.0](https://github.com/glebvmx/rattle/releases/tag/v0.1.0) is the first source release. It ships the [RC2 profile](experiments/candidate/README.md) with changes to proof replay, library contracts, compilation and match guards. The [RC2 verification results](experiments/candidate/RC2.md) and [audit](experiments/candidate/AUDIT.md) cover that profile. The baseline remains unchanged.

### Bootstrap A/B

Two cold offline runs used separate workspaces on the same Linux x86-64 host. Each compared its last two optimized stages. The resulting Rattle and AnTT executables matched across the two runs.

| Run | Elapsed | Rattle bytes |
| --- | ---: | ---: |
| A | 2:31:49.54 | 111,865,824 |
| B | 2:35:07.53 | 111,865,824 |

A is the retained reference. B is for comparison only. Cross-machine reproducibility remains unverified. See the [run record](ci/stand/README.md#offline-controls), [executable hashes](ci/stand/compiler.sha256) and [build inputs](BUILD.md#audited-inputs).

### Verification

The badge shows GitHub Actions on `main`. Actions checks the source, restores the upstream bundle and requires maintainer attestations for the exact commit. The heavier tests run separately. A green badge alone cannot establish the correctness of the compiler.

The [reference run](ci/stand/README.md#attesting-the-frozen-inputs) recorded 4,092 standard tests and 307 proof and verdict tests, including three cached results. The dual-kernel check covers the verified CLI claim. See the [proof log hashes](ci/stand/upstream.sha256), [coverage analysis](experiments/05-proof-coverage/), [trusted base](antt/README.md#trusted-base) and [limits of verification](VERIFICATION.md).

## Ecosystem

The [project catalogue](docs/ECOSYSTEM.md#built-with-qedran) follows current evidence. The baseline keeps separate manifests for [LZ4](ci/stand/lz4.sha256) and [ACL](ci/stand/acl.sha256).

[Rattle on Legs](https://rattle.onle.gs/m/rattle_lz4_block/) lists the LZ4 module `rattle_lz4_block`. Check the [catalogue and release versions](docs/ECOSYSTEM.md#package-discovery) before selecting a dependency.

[Compatibility checks](VERIFICATION.md#compatibility) use pinned revisions. Later changes in either dependency require separate evaluation.

## Roadmap

The [roadmap](ROADMAP.md) records the v0.1.0 release and tracks independent public builds, cross-machine reproducibility and a diagnostic fix.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request against `develop`. Include a regression case and describe any effect on proofs, assumptions and compatibility. Retain the [license](LICENSE) and [notices](NOTICE).

## Original release notes

The original README below describes Anthropic’s [research release](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56). Its maintenance policy, performance targets and verification claims refer to that release.

<details>
<summary>Original README by Anthropic</summary>

# Rattle

Research preview. Not maintained and not accepting contributions.

> [!WARNING]
> Rattle is not security audited, so it should not be used for deployment or verification of untrusted or malicious code.

Rattle is a Rust-like, dependently-typed language with the following goals:

- **Correctness**: Rattle enables end-to-end verification of general-purpose programs, all the way down to their executable's bytes running on the target processor. It includes memory safety by default but scales up to functional correctness proofs of large systems, and it clearly states its assumptions on its environment.
- **Fast compilation**: Rattle aims for 10x faster debug builds than Rust and fast incremental builds, with less than 100ms from an edit to a binary in incremental mode.
- **Fast binaries**: Rattle is as expressive as Rust and is suitable for low-level systems programming, from OS kernels and drivers to language runtimes to distributed systems. It has a fully verified, self-hosted O3 backend that is competitive with LLVM O3.

We built Rattle to enable the development of high-performance, general-purpose programs with strong correctness guarantees and a relatively small trusted codebase. Our design of Rattle is intended to scale to large codebases and with increasing model intelligence, where smarter models can assist with mechanizing the proofs for increasingly complex implementations. We believe formal verification of programs is a critical technology for enabling the correct and secure development of software when LLMs write most code.

This repository contains several major artifacts:

| Folder | Contents |
|---|---|
| [`rattle/`](rattle/README.md) | The Rattle language: its compiler, program logic, standard library and examples |
| [`antt/`](antt/README.md) | AnTT, the dependent type theory and proof assistant in which contracts and proofs are written |
| [`x86-model/`](x86-model/README.md) | A formal model of x86 processors and Linux processes, in both Lean and AnTT |

## Overview

Rattle functions are annotated with `requires` and `ensures` contracts, which are expressed in AnTT. For example, this accessor of [a `Vec`](rattle/tests/programs/vec/vec/src/lib.rt) has no bounds check, since each caller proves that the index is in bounds.

```rattle
#[total]
pub fn at(&self, index: usize) -> &T
    requires { index < length self.now }
    ensures { specs.IsAt self.now index result.now }
{
    unsafe { &*self.buffer.as_ptr().add(index) }
}
```

Rattle has fully defined formal semantics on its MIR, the compiler's intermediate representation, and a function's contracts are lifted into proof obligations over its MIR. The compiler then lowers MIR into an x86 Linux executable via its verified backends, and each backend has to prove that it preserves the original program's semantics. Because the surface language does not currently have defined semantics, the frontend's compilation of Rattle source to MIR is trusted. 

The compiler itself is [bootstrapped directly from AnTT](rattle/README.md#bootstrapping). See [the threat model](rattle/docs/THREAT_MODEL.md) for more details.

## Demos

### Rattle

- [A verified compiler](rattle/examples/exprc/README.md) from a small expression language to x86 executables. Its specification is just an interpreter, and its theorem is one line: when Linux loads and runs the bytes it emits, they print what the interpreter returns.
- [A verified zlib](rattle/examples/zlib/README.md) that decompresses whole files about 1.5x as fast as libdeflate, the fastest unverified library in our preliminary benchmark. Three implementations meet the same 500-line specification, and even the inline AVX-512 assembly is proved.
- [A verified ray tracer](rattle/examples/ray_tracer/README.md), proved from the physics over real numbers down to floating point, SIMD and threads. Its specification is proven to converge to the rendering equation, and the implementation is competitive with industry ray tracers on millions of shapes (preliminary).

### AnTT

- [Nearly all of Lean's Mathlib](antt/mathlib/README.md), as an AnTT library: over 230,000 theorems, translated and checked.
- [An existing Lean proof of the Generalized Riemann Hypothesis](antt/mathlib/README.md), based on Levent Alpöge's proof with Claude, and translated into 1.4 GB of AnTT proof terms and checked. The same checker that verifies your Rattle programs scales to research mathematics. Note that this proof has not been peer-reviewed yet.

### The formal x86 processor model

- [Linux boots on the model](x86-model/x86-examples/README.md), from reset to a shell on four processors. It can also boot a second Linux inside a virtual machine. The model is executable (in Lean) and complete enough to run a real kernel.
- [Full user-space applications](x86-model/x86-examples/README.md), such as GCC, Python, Java with its JIT, nginx and Doom run. Even Lean runs on the model, where it checks a proof about the model while running on the model.
- [A verified compiler for a small expression language in Lean](x86-model/x86-demo/README.md), the counterpart of the Rattle one, shows how to prove programs against the model.

## Getting Started

- To write Rattle programs, [build the compiler](rattle/README.md#building-from-source) and read [the guide](rattle/docs/GUIDE.md).
- To learn AnTT, read [the primer](antt/docs/primer.md).
- To work with an AI model, give it [the two skills](skills). They follow the Agent Skills format, so you can copy them into your tool's folder of skills.
- To run binaries on the x86 processor model, follow [its build instructions](x86-model/README.md#building) and look at [the demo applications](x86-model/x86-examples/README.md).

## Security considerations

[The threat model](rattle/docs/THREAT_MODEL.md) enumerates the trusted base, and lists known holes. [AnTT's README](antt/README.md#trusted-base) describes the proof checker's trusted base.

- AnTT and Rattle both have known holes, and there may be more. Please do not use either for production use cases.
- Bootstrapping the Rattle toolchain depends on AnTT, which is currently unverified, which then uses the Rust toolchain. Theorems about Rattle's compiler do not strictly carry over to the `rattle` executable since it statically links AnTT and musl.
- Our proofs end at a model of x86 and Linux, whose match with the real ones is tested, not proved. It makes assumptions about its environment, and nothing checks them at run time. For example, it assumes the processor and kernel have no bugs, no debugger is attached, and nobody (including the program itself) writes to its memory through `/proc`. See [the threat model summary](rattle/docs/THREAT_MODEL.md#the-machine) and the full lists of assumptions for [Linux](x86-model/x86-user/docs/CLAIM.md) and [the processor](x86-model/x86/docs/CLAIM.md).
- A check does not defend against hostile build files or forged caches. Do not share AnTT's or Bazel's cache with people or jobs that you do not trust.
- Rattle makes no guarantees for a program that's built without proofs.
- The scripts under `tools` and `tests` folders are for trusted input only.

## Open questions

- **Effects**: Contracts can say which system calls a function makes and whether it may panic or fail to terminate, but each statement has its own mechanism. Can we unify these with an effect system in the surface language?
- **Contract legibility**: How can we make contracts legible to human readers that aren't familiar with AnTT? And how can we design the "pit of success" for adopting formal methods?
- **Proving abort-freedom with stack and heap overflows**: Rattle's semantics model stack and heap overflows but currently don't provide a mechanism to rule them out. How should resource bounds look in contracts and get passed to the optimizing backend?
- **Proving liveness and constant time**: We can prove termination but can't show liveness or security properties around timing or side channels.
- **Proving FFI**: Calls to C take their declared contract as an axiom, and no theorem covers the resulting executable. Is there a way we can easily compose theorems across languages?
- **Rattle for kernel development**: Rattle is ideal for high assurance kernel development but needs a freestanding target, model of the hardware, and assembly stubs that don't conform to the calling convention.
- **More targets**: How should library crates be proven across multiple target architectures and operating systems? We currently only support x86-64 Linux with no glibc.
- **Scaling verification**: Rattle currently verifies a single userspace Linux process. How can it scale up to theorems for large distributed systems?
- **Incremental adoption**: How can we make it easy to incrementally adopt Rattle within an existing Rust crate graph as well as from other language ecosystems, like JavaScript, the JVM, and .NET?
- **Toolchain and package management**: Rattle currently assumes a monorepo-like setup driven by Bazel and doesn't provide any package registry.

## Acknowledgments

Rattle builds on decades of work from the programming languages community. We owe the most to:

- **Rust**: Rattle's syntax, type system, MIR, and standard library all follow Rust's, and our borrow checker follows Polonius. Our design for pinning comes from withoutboats's articles, especially Pinned Places (withoutboats, 2024).
- **RustBelt and its successors**: Our program logic builds on Iris (Jung et al., JFP 2018), RustBelt (Jung et al., POPL 2018), RustBelt Meets Relaxed Memory (Dang et al., POPL 2020), RustHornBelt (Matsushita et al., PLDI 2022), RefinedRust (Gäher et al., PLDI 2024) and its follow-up (Gäher et al., OOPSLA 2026), and Nola (Matsushita et al., PLDI 2025).
- **Semantics**: MIR's semantics draw on MiniRust, Miri (Jung et al., POPL 2026), Interaction Trees (Xia et al., POPL 2020), Choice Trees (Chappe et al., POPL 2023), and VIP (Lepigre et al., POPL 2022).
- **Termination and deadlock freedom**: We follow Deadlock-Free Channels and Locks (Leino et al., ESOP 2010), Modular Termination Verification (Jacobs et al., ECOOP 2015), and Ghost Signals (Reinhard et al., CAV 2021).
- **Verified compilation**: Our backend's proofs follow the papers on CompCert (Leroy, CACM 2009) and Concurrent CompCert (Cuellar et al., Princeton TR 2020), along with Sequential Reasoning for Optimizing Compilers under Weak Memory Concurrency (Cho et al., PLDI 2022).
- **Compilers and runtimes**: We take our approach to generics from Swift, many optimizations from LLVM, our compiler's data-oriented design from Zig, and our allocator's design from Mimalloc (Leijen et al., APLAS 2019).
- **Type theory**: AnTT implements Cartesian cubical type theory (Angiuli et al., MSCS 2021) with higher inductive types (Cavallo et al., POPL 2019). It draws on cooltt, redtt, Agda, and András Kovács's cctt and smalltt, and its libraries follow Lean and Mathlib.
- **Processor and memory modeling**: We implement a standard non-deterministic operational semantics that describe x86 processors. The instruction semantics are based on the Intel and AMD manuals, as well as on synthesis of observed experimental data, similar to Stratified Synthesis (Heule et al., PLDI 2016). We implement an x86-TSO memory model (Sewell et al., CACM 2010).

See [Rattle's related work](rattle/RELATED_WORK.md), [AnTT's sources](antt/docs/sources.md), and [the notices](NOTICE) for the full lists.

## License

Copyright 2026 Anthropic PBC

The code is under the [Apache License 2.0](LICENSE), except where a folder's `NOTICE` or license file says otherwise. [`NOTICE`](NOTICE) lists the notices for the work of others.

</details>
