# Rattler 0.1.0 source distribution

Prepared for review. This is a research toolchain for isolated use on
trusted inputs. The source selection is identical to 0.1.0-rc.2. The
frozen compiler remains the default in the fork. No compiled toolchain,
private cache, system image or consumer checkout accompanies the sources.

## Start here

Verify the archive against a separately trusted SHA-256 before extracting
it into an empty directory on Linux. From the extracted package root run

```sh
bash restore.sh ../src
```

Use a new sibling directory. The payload contains three extra modification
notices in recheck.sh, moves/expected.txt and patterns.stderr. The script
checks the notices and restores the exact reviewed bytes in the local
copy, leaving the distributed files intact. Discard an incomplete copy
on failure. Use the original package with notices for redistribution.
Paths below use src for this restored directory.

Expect `0910be818f0d294300395cfba2a0c40d577af4f7`. Verification uses Git,
Bash and GNU coreutils, sed and findutils, requires temporary space for Git objects
and works offline without repository history. Keep symlinks intact.
ORIGIN pins the full fork commit and upstream identity. SOURCES.txt lists
Git modes, objects and paths. Consult the selected compiler's
`src/rattle/README.md` and the fork's BUILD.md at the recorded revision
for the Linux x86-64 environment, bootstrap and audited tool inputs.

For proof replay the new cache selector requires RATTLE_CACHE_PLAN.
Use the configured verdict query in `experiments/02-caches/graph/README.md`
at the fork commit. The package includes its Go generator. From this
directory use `go run cache-plan.go compiler/cli/verified verdict.json`
with the query output and save stdout only on success. Follow the fork's
plan digest and isolation checks before handing it to replay.

## Changes and credits

**Rattler has modified the upstream sources.** CHANGES.tsv identifies
each affected file relative to Anthropic commit
`3237c1496bb7566637d2bacf51c67d8c984d4e56`. A marks additions and
M marks modifications. Preserve this record with the source, including
the diagnostic and trace fixtures. All ten patches in
`experiments/` at the recorded fork commit are under Apache-2.0.

| Patch | Change | Origin or reference |
|---|---|---|
| 01 | Fail closed on either listing producer in recheck.sh | Rattler, after Rishi Jindal, rattlelang/rattle eb7b1d6930d766c59d5d03c401fbb6a3e289d3e5 |
| 02 graph | Replace cache discovery in caches.sh with pinned configured inputs | Rattler, issue also found in Open Rattle 9dec06896709daf11f85987f04a316662f858aa0 |
| 07 | One-element mutable array loan | chigwell/rattlex c3b70316b9c5caad60c69fa3dbeefdf4938b2b82 |
| 08 | Mutable slice conversion contracts | chigwell/rattlex cf5a4b858d98df0bea8b746f70c77821e588f6c5 |
| 09 | Ordered fill_with results | Open Rattle 64d6f76a21989fdd752c70dfad80b2ff19044a5c |
| 13 | Token-aware inclusion | Open Rattle baaacaa7e96cc9c36f55fb147c0e0160cdd92664 |
| 14 | Function result promotion | Open Rattle 9de76fe9f5e1fa0f1fe3c47cad99138f83f6a4c7 |
| 15 | Skip dependency walks without local MIR | Open Rattle f917a7fb8d573a5b54225ad6a01c53bef25f8df3 |
| 16 | O3 subtraction chains | Open Rattle 40e51909fc00f570556ab0513e858aeaa8bf5635 |
| 17 | Successive guard bindings after alternatives | Open Rattle 6bb25c7dd9fd737a7731e32867c98787de38aed0 |

Original work copyright 2026 Anthropic PBC. Rattlex contributions
copyright 2026 Eugene Evstafev. Open Rattle contributions copyright
2026 Open Rattle contributors (openrattleorg/rattle). Retain the common
donor notice in NOTICE.open-rattle. The accompanying Rattler tools use
Apache-2.0. See src/LICENSE, src/NOTICE and the component terms below.

## Distribution inventory

All paths in this table are under src. The distribution keeps complete
components and their original paths, embedded headers and attributions.
NOTICES.sha256 indexes conventional license, notice, attribution and
copyright filenames. Inline references remain part of the sources.

| Scope | Included materials and terms to retain |
|---|---|
| Root, skills and original documentation | Anthropic Apache-2.0, LICENSE and NOTICE |
| rattle | Compiler, libraries, proofs, test data and examples. Keep LICENSE, NOTICE, nested component notices and third_party trees, including the dual-license choices and LLVM exceptions recorded there. |
| rattle/bootstrap | Scripts, reference inputs and notices.md. Preserve LICENSE-MUSL and LICENSE-LIBUNWIND. External Rust, Cargo, Bazel and OS downloads are outside this archive. |
| antt | Checker, libraries, fixtures and diagrams. Keep LICENSE, NOTICE.md and third_party including MIT, BSD and Apache texts. Preserve links to the ported sources. |
| antt/mathlib | Translated and original material. Retain LICENSE, NOTICE.md, third_party headers, bibliography notices and author lists including grh-lean. |
| x86-model | Preserve the individual x86, x86-user and x86-run NOTICE files and third_party terms for the models, constants and test support. |
| Artwork and samples | Retain the original AnTT diagrams, ray tracer renderings and zlib plots with their source documentation. The fork logo and site assets are excluded. |

Three original ELF examples (`echo`, `hello`, `threads`) are preserved
as data in `x86-model/x86-user/examples` alongside their assembly
sources. Neither recovery nor verification runs them. Do not execute
them on the host.

## Evidence and limits

See `experiments/candidate/RC2.md` and `experiments/candidate/AUDIT.md`
at the ORIGIN revision in https://github.com/glebvmx/rattler for exact
inputs and scope. The private RC2 run passed 4,096 tests, 307 proof
and verdict checks, both AnTT kernels for the verified CLI claim and
adapted LZ4 and ACL fixtures. Eleven overflow stubs and native answers
remain in scope. Neither general compiler correctness nor independent
cross-host bootstrap has been demonstrated. Published consumers keep
their own acceptance policies.

The ordinary-body incremental edit was slower by a paired median of
343 microseconds. O3 subtraction improved on one probe. Arbitrary include
aliases can still fail discovery. Parameter lifetimes can conservatively
prevent promotion. Guard limits and restrictions on unordered choices
remain. No new production compatibility or performance guarantee is made.
