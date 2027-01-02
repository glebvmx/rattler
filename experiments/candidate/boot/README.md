# Internal compiler bootstrap

## Qedran 0.1.1-rc.1

Use the [diagnostic profile](../README.md#diagnostic-candidate-011-rc1)
with `-plus` for both staging and the supervisor. Its final patch SHA-256 is
`6c851326b866c152708fb792f8482a8ae6c40ecb7edc93c276c67e6dc7accbbd`.
The supervisor pins the dedicated stand's Cargo source replacement for
`/opt/vendor` separately from RC1 and RC2. The Rust, Cargo, AnTT, generated
lock and bootstrap script pins are unchanged.

Reserve two fresh workspaces, `first` and `second`, under one operator-owned
parent. Keep one audit directory per workspace and one shared exclusive
stand lock. The supervisor enforces one start per workspace. The operator
must guard the pair across workspaces. Never allocate a replacement.
Inspect both with `./boot -plus inspect "$REV"` before either start.
Run `./boot -plus start "$REV"` sequentially, in each workspace, with
the same reviewed supervisor. Stop on an incomplete or failed attempt.
Keep every receipt and verify the log digests and fixed points before
comparing final compiler and AnTT bytes. Both runs use the same host.
This cannot establish cross-machine reproducibility or compiler correctness.
Do not apply the historical recovery procedure to this candidate.

## Historical RC2 procedure

Use one private, operator-controlled workspace on the approved offline Linux
amd64 stand. Both upstream controls and RC1 have already been built.
The procedure below selects RC2. There is no general retry, release,
upload or automatic acceptance. Keep the compiler and logs private.

| Input | Git object |
|---|---|
| Detached upstream commit | `3237c1496bb7566637d2bacf51c67d8c984d4e56` |
| RC1 tree, retained only | `38d89cfa37bd69625c386158ae068c137b0a6311` |
| RC2 tree, 0.1.0-rc.2 | `0910be818f0d294300395cfba2a0c40d577af4f7` |

## Before reserving the version

Check the registry, running jobs and prior audit records. An existing or
ambiguous attempt consumes the slot. Keep one durable `audit/` directory
outside `sysroot/` for this version, accessible only to the operator.
The exclusive file protects that directory. Moving or deleting it or using
another directory would defeat the guard. Never do so.

Verify the reviewed profile commit independently. From the clean checkout
of that commit, set `REV` to its full lowercase SHA and `WORK` to the absolute
workspace path. These commands describe the original fresh workspace.
For the consumed RC2 slot, follow [Single Stage 0 recovery](#single-stage-0-recovery).
The fixture tests exercise Git, shell syntax and the local guard only.

```sh
set -eu
test "$(git rev-parse HEAD)" = "$REV"
test -z "$(git status --porcelain --untracked-files=all --ignored)"
export GOTOOLCHAIN=local GOPROXY=off
go test -count=1 main.go main_test.go
test ! -e "$WORK/boot"
go build -trimpath -ldflags "-X main.reviewed=$REV" -o "$WORK/boot" main.go
cd "$WORK"
sha256sum boot
./boot -rc2 inspect "$REV"
```

Prepare a trusted disposable Debian root at `$WORK/sysroot` before inspection.
Provide real directories for `proc`, `dev`, a writable `tmp` and regular empty
mount points for `dev/{null,zero,random,urandom}`. Provide the symlink
`dev/fd -> /proc/self/fd` inside the root. Stage 0 uses Bash process
substitution in [generate.sh](../../../rattle/bootstrap/mounts/generate.sh#L82-L86).
Both inspection and startup test that redirection after mounting procfs
before any reservation. The first RC2 attempt stopped in Stage 0 because
this symlink was missing. It produced no compiler. Keep the failed
reservation and its audit records intact.

Use the verified offline
toolchain, musl components, linked libraries, vendor tree and Cargo config
from the retained inputs. Exclude credentials, shared hard links, nested
mounts, hooks, filters, external Git object stores and competing writers.
Supply at least 30 GiB free disk, 48,000,000 kB of available RAM and AVX2.
Check the effective cgroup limits separately.

* `/work/tree` contains a standalone Git checkout and the exact staged
  candidate. Leave no extra paths, even ignored files or a build directory.
* `/work/retained/antt` and `/work/retained/Cargo.lock` are copies from
  control A's `rattle/build/cargo/release/antt` and
  `rattle/build/cargo/antt/Cargo.lock`. The upstream source lock is distinct.
  A missing pin or file blocks the attempt.
* The supervisor checks the six SHA-256 pins in `main.go` and the Git
  objects before and after execution. It uses a temporary Git index and
  object directory in host `/tmp`. A fresh index detects edits hidden by
  cached metadata. Inspection enters isolated namespaces to check the
  environment and lock compatibility. It leaves the source and audit
  directory unchanged.

## Original attempt (consumed)

Review the inspection output, including the profile SHA, binary hash,
transformed script hash and input pins. Once the candidate is approved,
the original `./boot -rc2 start "$REV"` command repeats preflight, then
creates and syncs `audit/0.1.0-rc.2.start` and the parent directory before
any bootstrap work. The profile commit is supplied by the operator at
build time and checked again at invocation. Authenticate that association
through independent review of the checkout and supervisor digest.

## Single Stage 0 recovery

Only the documented descriptor failure is eligible. Retain the original
workspace, supervisor, audit directory and all evidence in place. Confirm
the old process has exited, no compiler exists and no writer or mount
remains. Preserve the failed sysroot intact under a separate name inside
the workspace and provision a clean `sysroot` with the same staged tree
and inputs. Correct the descriptor symlink there.

For this separately authorized recovery, use the reviewed recovery commit
as `REV`, build the supervisor above as `$WORK/boot-fd` and inspect it with
`./boot-fd -rc2-fd inspect "$REV"`. Compare the tree, script digest and
input pins with the original start record. The supervisor checks the exact
SHA-256 of the original start, log and failed finish before preflight,
at reservation and during postchecks. Its start record includes these pins.

After inspection, `./boot-fd -rc2-fd start "$REV"` reserves the single
fixed prefix `audit/0.1.0-rc.2.fd` in the same directory using the same
exclusive write and sync. Any existing start, log or finish under that
prefix blocks execution. Keep both sets of records, even after a failure.
The compiler version, inputs and acceptance criteria are unchanged.

## Acceptance

The source and retained inputs are mounted read-only. Only the fresh
`rattle/build` submount is writable within the source. Bash receives zero
positional arguments. The pinned bootstrap script runs from memory with a
single replacement. It checks and installs the retained AnTT executable
and lock in place of the CLI build. Both `require_same_crates` checks remain.
The original stage 2 image command compiles Rust libraries, including AnTT
components, with the newly generated imports and shims. No AnTT CLI or
previous compiler is built as a prerequisite.

Inspect the start record, log and finish record together. Require a zero
child exit, successful postchecks, matching log hash, recursive stage 4/5
equality and matching hashes for both optimized compilers and the installed
copy. A missing finish record, signal or failed check leaves the result
unverified. Preserve all files and investigate without restarting.
A successful bootstrap establishes a fixed point for this run. It gives no
theorem for the compiler. Proofs, regressions, independent log review and
the exact candidate digest still need separate verification.

The operator verifies the full input archive and OS before provisioning.
The supervisor pins selected files only. Host tools, dynamic libraries,
Cargo's vendor directory, kernel and workspace integrity remain trusted.
The namespace setup assumes trusted code and exclusive use of the stand.
