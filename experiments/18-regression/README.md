# Retained compiler regressions

Run on Linux amd64 in a disposable offline VM with an unprivileged user.
Use a reviewed full fork checkout. Mount each retained compiler root and its
own core artifacts read-only. The [A record](../../ci/stand/README.md) and
[RC2 report](../candidate/RC2.md) identify the compilers. Neither executable
is in the public repository.

Set four absolute directories. `CONTROL_A` and `CONTROL_RC2` each contain
`rattle/build/rattle`. `CORE_DIR` (A) and `CORE_RC2` each contain `core.rti`
and `core.rtm`. Run from the checkout root.

```sh
cd experiments
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off
go test -count=1 -v -tags=stand ./11-compiler-fix ./18-regression
```

The stand test checks all six SHA-256 pins before invoking either compiler.
Missing inputs fail the test. Never substitute a new build. The public Go
suite exercises the rejection checks without any compiler.

Both tools must accept the corrected bounds and reject the two malformed
inputs at their original positions. The [proposed wording](../11-compiler-fix/)
is still an interpreter experiment. Both reject unordered alternatives.
Only RC2 accepts the [second guard binding](../17-guard-lets/) and returns
zero when interpreted. It must still reject the fixture at limit one.

These are selected compiler cases. Retain the [full verification requirements](../../VERIFICATION.md)
for every new candidate.

For the new diagnostic candidate, use the [separate procedure](PLUS.md).

## Backward compatibility

The stand suite recreates the two checkout links in temporary directories
over each pinned binary. It compares exit codes, stdout and stderr for help
and all three bounds examples with Control A. The valid case requires a
nonempty interface, and errors must leave no interface. These tests cover
CLI behavior. Cross-version interchange of compiler artifacts and proof
caches remains outside their scope.

### Qedran usage

The [proposed patch](usage.patch) changes the command shown by the compiler
from `usage: rattle STEP` to `usage: qedran STEP`. Both entry points would
display the same name. The preserved binaries still print `rattle`.
The context comes from [arguments.rt](../../rattle/compiler/cli/src/arguments.rt),
Copyright 2026 Anthropic PBC, under [Apache-2.0](../../LICENSE). Keep the
[NOTICE](../../NOTICE) with the patch.

Run `go test -count=1 -run ^TestUsagePatch$ ./18-regression` from
`experiments/` for the public source check. It applies the patch to a
temporary copy and compares the entire file. With the four pinned directories
above, run `go test -count=1 -v -tags=stand -run ^TestUsage$ ./18-regression`.

The [stand test](commands_test.go) checks five cases per command on each
compiler. Both `--help` and `interface --help` should print to stdout and exit
zero. An empty invocation, an unknown step and `interface input.rt --help`
should print to stderr and exit one. The last case reaches the argument
parser because the early help check examines only the first two arguments.

The test then extracts each version of the usage constant and compares it
in the interpreter with the complete help text, changing only the command
name and omitting the newline added by the CLI. The original should return
one and the candidate zero. This checks a string in isolation. Adoption
requires a separately approved compiler build and fresh verification of
the CLI, proofs and consumers.

On 1 January 2027 an offline Linux amd64 run with Go 1.27.5 at
`85479e666196f0ef2fd052a5ea0a8135e8ec23fb` passed all 20 CLI cases.
For both A and RC2, the original constant returned one and the proposed
constant returned zero. The public patch test and stand vet check passed.
The stand log SHA-256 was
`9d901ba4d1031e3b311cbbd384c6e9ec88c57c9016a7350f1756db05a1cd6d5f`.
The separate documentation check on that revision rejected the catalogue
markup. Moving the legacy anchor outside the catalogue leaves the tested
code and compiler inputs unchanged.

### Native programs and C ABI

Use a separate disposable offline VM with Bazel 9.3.1, the prepared
[repository cache](../../BUILD.md), a C toolchain and 48 GiB RAM. Use
trusted inputs only. The test runs unproved native code. Start with a
clean environment and the same four directories as above.

Set `SOURCE_GIT_DIR` to an absolute Git directory containing both the
[original tree](../../UPSTREAM.md) and the [staged RC2 tree](../candidate/).
The checkout used to stage RC2 has both objects after `git write-tree`.
Use `BAZEL_REPO_CACHE` for an absolute writable copy of the pinned cache.
From the fork checkout root run

```sh
cd experiments
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off
go test -count=1 -v -timeout=40m -tags=stand,nativeabi ./18-regression
```

Each profile uses its own temporary Git index, worktree and Bazel output
root. Downloads are disabled, the module lock is enforced and cached test
results are disabled. Check all three outcomes for each compiler.

* [Bank](../../rattle/tests/first_programs/bank/) checks the original program's output.
* [Transparent structs](../../rattle/tests/ffi/transparent/) pass a mixed record to C and back by value.
* [Values](../../rattle/tests/ffi/values/) exercises register and stack arguments, return values and indirect calls through C function pointers.

The test compares the installed and Bazel-selected compiler bytes against
the pinned executable. These examples exercise Linux x86-64 calling
conventions and data layout. They do not establish general ABI stability,
proof compatibility, consumer acceptance or performance.

## Library consumers

The [consumer matrix](CONSUMERS.md) exercises six independent source
trees and six release archives. Each release has a separate client
module. The [test cases and pins](matrix_test.go) are checked by the
public Go suite. Building them requires the isolated stand.
