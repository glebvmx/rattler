# RND-03 — Bind a copied theorem to its source tree

Outside Bazel, [the baseline CLI](../../rattle/compiler/cli/rattle/src/inputs.rt)
checks files at the paths recorded when the proof was produced. An absolute
path can still refer to the original tree after a copy. The Go tool
compares the **copy** with a trusted inventory. For the tracked single
program below it can also run a native verdict on a read-only snapshot.

## Record the original

On an isolated Linux stand, prepare a trusted input directory from an
already checked run. Include exactly one nonempty `.theorem`, its complete
Rattle sources, specifications, proofs, sidecars and other local inputs.
Use a clean directory path. Keep the inventory and all future outputs
outside the directory. For an isolated verdict, include the inputs below
before recording the digest. From the fork root, capture the original once.

```sh
set -eu
tool=experiments/03-proof-sources/main.go
go run "$tool" snapshot "$original" > "$records/original.sha256"
sha256sum "$records/original.sha256"
```

Retain that digest independently with the verified run's source revision,
compiler digest and arguments. Set `pin` to the reviewed 64 lowercase hex
digits. Never derive it from the directory being checked.

```sh
set -eu
go run experiments/03-proof-sources/main.go check "$copy" "$pin"
```

Stop on nonzero exit. A successful `check` establishes file equality at
inspection time only. A separate verdict run could see different inputs.

The manifest includes every regular file, even those with unconventional
extensions. Each line contains SHA-256, two spaces, the relative path and
a newline, in Go directory walk order. A new file changes the digest, even
if an unmodified source tree still exists at the old location. Symlinks,
special files and names requiring backslash or newline escaping are refused.
File modes, timestamps and empty directories are outside the comparison.

## Run a tracked verdict with control A

Use the first example from [recorded.sh](../../rattle/tests/prover/recorded.sh)
with relative paths from the input directory. Keep the original checked
pairing, including the exact command lines for contracts and theorem. The
supported layout contains the following files.

| Path | Input |
| --- | --- |
| `rattle` | Retained static executable, independently pinned by SHA-256 |
| `app.rt`, `specs.txt`, `app.contracts*`, `app.theorem` | Program, specifications, contracts and tracked proof with all sidecars |
| `logic.hashes` | Reviewed library list from the same build |
| `logic/NAME/` | All listed AnTT files under each library's name, with their relative paths |
| `core.logic/` | Matching checked logic including `libraries` |

Use an absolute path for `copy`. Reserve `result/` and `proc/` for the tool. Set
`compiler_sha256` from the reviewed control record. The manifest digest
also covers the executable, checked logic and all extra regular files.

```sh
go run experiments/03-proof-sources/main.go verdict "$copy" "$pin" "$compiler_sha256"
```

On Linux the tool uses `unshare`, Bash, `mount` and GNU coreutils. It
requires user, mount, network and PID namespaces plus room for the copy
and output on tmpfs. It copies the inputs to a private filesystem,
remounts it read-only, checks write refusal and rechecks the entire
manifest. The child sees a read-only, PID-only procfs in a new PID
namespace. [AnTT reads its own build ID](../../antt/crates/antt-elab/src/artifact.rs)
via `/proc/self/exe`. A system without support for `subset=pid` must stop.
The original tree is outside the compiler's chroot. Only an
empty output filesystem is writable there. A host edit to the original
after copying cannot change the private files.

The fixed command runs [the native verdict](../../rattle/compiler/cli/rattle/src/proofs.rt)
for crate `app` with `core`, the supplied logic and `--mir`. Success
requires exit zero, nonempty MIR and no axioms sidecar. Outputs and the
fresh verdict cache disappear with the namespace. Any setup failure
stops verification. No unisolated retry is made.

## Checks and trust boundary

Run `go test -count=1 experiments/03-proof-sources/*.go` in CI. The tests
use opaque data for the theorem, an unchanged copy, edits, removals, extra
module candidates, ambiguous inputs, incorrect pins and invalid library
lists. On the isolated stand, also exercise the filesystem with a static
test probe. It must see read-only inputs, an inaccessible host path and
a writable result. Missing output, a failed process and an axioms
sidecar must each cause refusal.

```sh
CGO_ENABLED=0 RATTLER_TEST_ISOLATION=1 go test -count=1 experiments/03-proof-sources/*.go
```

Separately run the real verdict above. Confirm that an unchanged copy
passes and editing its source causes refusal while the original remains
unchanged. No compiler, cache format, kernel or axiom policy changes.

The original pairing and inventory scope, both pins, compiler, checked
logic, Go and host tools, kernel and isolated stand remain trusted.
Keep path ancestors and the tool stable. The copy protects against
source changes, subject to those assumptions. The tool cannot infer
whether an arbitrary theorem was built with tracking or certify the
provenance of a supplied cache. Exclude untracked runs. The experiment
provides no sandbox guarantee for hostile code or a compromised host.

## Isolated copy check

The tracked `app.rt` fixture (`fn main() -> u8 { 7 }`) passed the native
verdict on control A, then passed on a sealed copy. Adding a newline to
the copied source failed the manifest check. In a separate negative
control using the modified inventory, the native verdict independently
reported the theorem out of date. The original inventory still matched.
These results apply to the tracked single-program layout only.

The retained compiler A produced a 1,602,798-byte theorem for the slice
generator experiment. An offline check accepted a copy of that theorem,
its caller, local proofs, BUILD file and candidate patch. A trailing
newline in the source, a missing proof and an extra file each caused
a refusal. Restoring the files restored acceptance. This tests the
selected inventory only. The dependency closure and final verdict are
outside this comparison.

## Origin and decision

AlxcBTW's work in [rattle-foundation/rattle #83](https://github.com/rattle-foundation/rattle/pull/83)
([first change](https://github.com/rattle-foundation/rattle/commit/b1b42db34c1da4d0de50978e32457ce6356448cd),
[relative paths](https://github.com/rattle-foundation/rattle/commit/77df36956434624b54012ab371ca6b4430ae808d),
[recorded folder](https://github.com/rattle-foundation/rattle/commit/0bfe88f944f483eb364c775d2d1c7698a25c44af))
was adapted by raxosiris in [rattlelang/rattle #169](https://github.com/rattlelang/rattle/pull/169)
at [13755a03](https://github.com/rattlelang/rattle/commit/13755a03b6a1e44e51ff1f29d87f1c43ae9efc10).
Both projects use Apache-2.0. This independent Go implementation uses
the fork's [Apache-2.0 license](../../LICENSE). No donor code was imported.

Keep this check experimental. The donor's compiler change extends
`StoredInputs` with the original directory. A future native port should
version that format, retain legacy verification in the original layout,
and refuse relocation of old proofs without a trusted complete pairing.
Never guess an old source root or silently drop a tracked input. Require
a fresh tracked proof when the original inputs cannot be established.
Such a port needs a separate candidate and verification. Control A stays
frozen.
