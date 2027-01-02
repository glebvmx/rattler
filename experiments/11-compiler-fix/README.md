# RATTLER-03 — name the missing `+` between trait bounds

[Control A](../../ci/stand/compiler.sha256) rejects this input at the second bound.

```rattle
trait A {}
trait B {}
fn f<T: A B>() {}
```

The [parser](../../rattle/compiler/syntax/src/parser/types.rt#L694-L703)
reports `Error::Expected(Plus)`. The [CLI renderer](../../rattle/compiler/cli/src/messages/compile.rt#L158-L218)
falls through to "another token". The [candidate](candidate.patch) adds one
match arm to `token_name`. The intended first line changes from
"error: expected another token" to "error: expected `+`". The location and
exit status must stay the same.

This is an independent diagnosis on [Anthropic's original commit](../../UPSTREAM.md).
The patch includes context from the original source, Copyright 2026
Anthropic PBC, under [Apache-2.0](../../LICENSE). Keep the [NOTICE](../../NOTICE).

## Reproduction and evidence

Run in a disposable directory on Linux x86-64 with the checked executables
from [control A recovery](../../RECOVERY.md#restore-control-a). Set
`REVIEW` to the absolute path of this reviewed checkout. Use an empty output
directory and record the nonzero exit of the intentional syntax error.

```sh
(cd "$CONTROL_A" && sha256sum --strict -c "$REVIEW/ci/stand/compiler.sha256")
cp "$REVIEW/experiments/11-compiler-fix/missing.rt" input.rt
"$CONTROL_A/rattle/build/rattle" interface --crate-name demo --output demo.rti input.rt
```

In the public checkout, `TestCandidatePatch` applies the patch to a temporary
copy and compares the resulting file against the one expected insertion.
The separate stand test requires `CONTROL_A` and `CORE_DIR` as absolute
paths. The latter holds the private `core.rti` and `core.rtm` outputs
retained from the original control A suite. [The test](stand_test.go)
pins all three input files by SHA-256. Leave that test pending if an input
is unavailable. Never bootstrap a replacement.

```sh
cd "$REVIEW/experiments"
export GOPROXY=off GOTOOLCHAIN=local
go test -count=1 ./11-compiler-fix
go test -count=1 -v -tags=stand ./11-compiler-fix
```

The offline run with A and Go 1.27.5 gave the following results.

| Operation | Observation |
|---|---|
| `interface` on [missing.rt](missing.rt) | Exit 1, expected another token at 3:11 |
| Insert `+` | Exit 0 |
| Remove `>` from the corrected line | Exit 1, expected `>` at 3:17 |
| Interpret the original renderer function | `returned 1` |
| Interpret the candidate renderer function | `returned 0` |

The probe extracts the [TokenKind enum](../../rattle/compiler/syntax/src/token.rt)
without its derives and the actual `token_name` function from each source.
It appends [a Rattle caller](probe.rt), generates MIR with A and interprets
it with A. Both commands exit 0 in both cases. The test checks the returned
value in the interpreter result file. The original fails the desired
wording check, and the candidate passes. The same caller checks that
`Gt` still has its own spelling and that `Minus` still uses the fallback.

## Limits and adoption

The full compiler remains unchanged. The isolated function check relies
on A, its interpreter and the retained core files. It does not establish
a theorem or an end-to-end diagnostic from a patched compiler. The patch
changes no parsing rule, acceptance condition, ABI, contract, axiom,
proof setting or trusted check. Consumers that compare diagnostic text
would see the new wording. A compiler built from the changed source would
have a different source identity.

Before adoption, obtain separate approval for a new compiler candidate.
Check the three CLI cases on that candidate, including the exact first
line, location and exit code. Require fresh results for the CLI theorem
(`//compiler/cli:cli_test`), upstream tests, both kernels, negative cases
and the [two pinned consumers](../../VERIFICATION.md#compatibility).
The baseline attestations apply only to A.
