# Qedran candidate source

## Diagnostic candidate 0.1.1-rc.1

Use `go run ./candidate -plus "$dst"` from `experiments` in the fresh
checkout procedure below. This stages all ten RC2 patches followed by the
[missing plus diagnostic](../11-compiler-fix/). The resulting tree is
`2c5a0f9d04ec4736c6e705c6a2e578acd03a5333`. Its only difference
from the RC2 tree is one token name in the CLI. The expected change is the
wording of errors that request a plus sign. Check the location, exit status
and a valid control separately. The [paired bootstrap](boot/README.md)
uses this profile outside the frozen source. It does not publish a release.

## Original profile

This opt-in profile stages the following changes in a separate checkout. It leaves the fork's frozen source and original build path intact. No candidate executable is distributed.

1. [RND-01](../01-recheck/) checks both listing producers before comparing their output.
2. [RND-02](../02-caches/graph/) requires a pinned plan from the configured verdict action.
3. [RND-07](../07-from-mut/) connects a one-element loan to its final owner.
4. [RND-08](../08-as-mut-slice/) states implementation-specific mutable slice relations.
5. [RND-09](../09-fill-with/) relates generator calls to the ordered slice result.

Use a trusted full checkout and a new directory on the isolated stand. Review the patch and the [expected Git tree](main.go) together. From the fork root, run

```sh
set -eu
dst=$(mktemp -d)/candidate
git clone --no-local --no-checkout . "$dst"
git -C "$dst" checkout --detach 3237c1496bb7566637d2bacf51c67d8c984d4e56
cd experiments
GOPROXY=off GOTOOLCHAIN=local go run ./candidate "$dst"
git -C "$dst" diff --cached --stat
```

The command requires a fresh checkout at the original revision. It applies each patch to the working tree and index and verifies the complete tracked tree after each step. It prints only the final tree on success. On error the disposable directory may be partially staged. Discard it. Never resume from a partial tree.

## Soundness

The source selection TCB includes the reviewed profile, Git, Go and the host. Use a normal full checkout with trusted Git configuration, no sparse paths and no concurrent writers. A matching tree identifies the staged sources only. It cannot authenticate a compiler, a cache or a proof. The [full verification requirements](../../VERIFICATION.md#required-checks) still apply. A baseline status covers control A only.

## Copied program verification

For the supported tracked program and core logic, require the
[RND-03 sealed verdict](../03-proof-sources/) with independently
recorded snapshot and compiler digests. Do not accept a successful
inventory check alone. Keep the original layout for older artifacts.
This external check makes no change to the compiler or proof format.

## Open Rattle integration, 0.1.0-rc.2

The default command stages RC1 for inspection. To stage RC2, use
`go run ./candidate -rc2 "$dst"` **instead** in the fresh checkout
procedure above. It applies the five RC1 patches first and then these
additional changes in order. The Git tree must be
`0910be818f0d294300395cfba2a0c40d577af4f7`.

| Step | Change | Verification focus |
|---|---|---|
| [RND-13](../13-includes/) | Token-based file discovery | AnTT comments, shebangs, configuration and renamed imports |
| [RND-14](../14-fn-promotion/) | Function pointer promotion | Result lifetimes, static and higher-ranked parameters |
| [RND-15](../15-specialization/) | Skip walks for prebuilt dependencies | Incremental vs fresh program behavior on export changes |
| [RND-16](../16-subtract/) | O3 subtraction chains | Word arithmetic, negative IR case and executable output |
| [RND-17](../17-guard-lets/) | Guard bindings after alternatives | Order, storage reuse, rejection and limits |

The [RC2 verification report](RC2.md) records the completed bootstrap,
the private consumer profiles and the limits of the evidence. The
[bootstrap procedure](boot/) and [QA overlay](qa/) describe the run. Require
the original QA scope including both independent kernels, the caller
and sealed-verdict checks described below, the positive and negative
checks in each port, and LZ4 and ACL on the exact candidate. Preserve
the results separately from those of A and RC1. Do not rebuild either.

## Internal candidate 0.1.0-rc.1

The [bootstrap procedure](boot/) reserves a single private attempt on
`38d89cfa37bd69625c386158ae068c137b0a6311`. The binary inputs change
because the standard library sources participate in the compiler
[source hash](../../rattle/bootstrap/steps.sh). The replay scripts and
the external copied-proof check alone do not justify a new build.

After a successful bootstrap, record the compiler digest independently.
Use the [QA procedure](qa/) with that digest. Recheck the six additional
caller targets and all ten deliberately invalid claims with the same
compiler. Exercise the sealed verdict on a newly produced tracked proof.

Treat the [pinned consumers](../../VERIFICATION.md#compatibility)
separately. A policy pinned to A can refuse the new source or executable
before reaching the tests. Record the refusal, keep the pin and leave
that gate open. A direct library test cannot replace consumer acceptance.
Do not publish a binary or change the default compiler.

See the [RC2 audit](AUDIT.md) for the variance argument, additional boundary tests and timing analysis.
