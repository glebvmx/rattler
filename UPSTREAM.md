# Source and attribution

The original repository is [anthropics/rattle](https://github.com/anthropics/rattle) (ID 1500835946). The original GitHub fork (ID 1515572435) was renamed from `glebvmx/rattle` to `glebvmx/rattler` on 2026-12-29. It resumed its first name to preserve the review history and both releases. [Qedran](https://github.com/glebvmx/rattler) (ID 1520372976) is now a standalone GitHub repository with the original history and attribution. See the [migration record](docs/MIGRATION.md).

| Snapshot | Value |
|---|---|
| Upstream branch | main |
| Commit | [3237c1496bb7566637d2bacf51c67d8c984d4e56](https://github.com/anthropics/rattle/commit/3237c1496bb7566637d2bacf51c67d8c984d4e56) |
| Tree | 9493ee9075eac51400db09d3dbdb5c37357a0a0f |
| Upstream tags | None observed at capture |
| Git submodules and Git LFS | No gitlinks or LFS pointers found at capture |

The initial commit is unsigned. Verify the full commit and tree IDs and the separate recovery checksums. The baseline includes AnTT, Rattle, the x86 model, examples, tests, proofs, bootstrap and skills. Pull request refs are outside the upstream branch and tag snapshot.

Keep [LICENSE](LICENSE), [NOTICE](NOTICE) and all nested licenses and notices. Check the conditions of each third-party component before redistributing it separately. Document modifications to upstream files. Preserve independent authorship and never rewrite published upstream history.

## Qedran history

Independent development starts at `d48cf27f3ca194407aef0a5d2ccafff062089e02`.
Its tree is identical to the earlier main tip `f02b5b94df2cc488b106d8b60ede957c153b1c64`.
The snapshot imports existing work and preserves its authorship in the
original history. Sujay Jayakar authored the initial Anthropic release
on `upstream/main`. The preservation tag, licenses and notices remain
unchanged. Use a full clone with the historical branches to audit both
lines. Port reviewed changes by applying their diffs without merging
the old history into the independent branch.

## Update policy

Preserve the initial upstream/main ref and the baseline tag at the captured SHA. Fetch subsequent upstream heads into separate local tracking refs. Record the exact parent and proposed commit, review changed licenses, proof assumptions and build inputs, and use a reviewed pull request for any incorporation. Never merge another fork into the baseline.

## Immutable recovery point

The [preservation release](https://github.com/glebvmx/rattle/releases/tag/upstream-2026-12-17-3237c1496) carries the original bundle and manifests. Its annotated tag object is `32a2a9672a7bb50e914de35bbedc693e7751bb03`. The original code, LICENSE and NOTICE are unchanged. Qedran maintains its own README, documentation and CI. The original README is reproduced below.

## Origins and compatibility

Qedran is an independent research language derived from Anthropic’s Rattle. It has no official affiliation with Anthropic.

Earlier work used the name **Rattler Lang**. The [migration plan](docs/MIGRATION.md#qedran-rename) preserves original filenames, checksums and results. The archive holds the [historical pull requests](https://github.com/glebvmx/rattle/pulls) and [release notes](https://github.com/glebvmx/rattle/releases/tag/v0.1.0).

Use `qedran` in place of the retired `rattler` command. The `rattle` compatibility link points to `qedran`. Both run `rattle/build/rattle`, whose built-in help still says `rattle`. Preserve both relative links when copying the checkout. The [proposed help change](experiments/18-regression/#qedran-usage) remains experimental.

### Restore the v0.1.0 sources

Download [the source archive (130 MiB)](https://github.com/glebvmx/rattle/releases/download/v0.1.0/rattler-0.1.0-source.tar.gz) and [SHA256SUMS](https://github.com/glebvmx/rattle/releases/download/v0.1.0/SHA256SUMS) into an empty directory. This archive includes all ten reviewed changes. GitHub’s automatic source archives contain the preserved compiler and the patches separately.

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
