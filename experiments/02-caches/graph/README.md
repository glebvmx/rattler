# RND-02. Select caches from the configured verdict

This candidate replaces the [earlier literal BUILD file experiment](../README.md)
in a disposable replay tree. The issue was identified in
[Open Rattle](https://github.com/openrattleorg/rattle/commit/9dec06896709daf11f85987f04a316662f858aa0)
and [Guizo](https://github.com/guizo-lang/guizo/commit/a6142f3365d6c745ee6f7b9f1f8ddac4464c17d9).
The [patch](candidate.patch) adapts Anthropic PBC's
[cache script](../../../rattle/bootstrap/recheck/caches.sh) under
[Apache-2.0](../../../LICENSE). Retain the [NOTICE](../../../NOTICE).

The [Bazel rules](../../../rattle/bazel/proofs.bzl) link a sliced library's
theorem into the verdict. An unsliced library contributes its typing output
instead. Bazel resolves macros and configuration choices before constructing
these actions. The Go tool reads the linked operands of the requested
`RattleVerdict` action in dependency order. Each library needs its contracts
and theorem caches. Only a linked typing operand adds a typing cache. The
program has its own theorem and the final verdict.

The candidate supports three profiles in the pinned rule layout.
Each starts with checked Linux logic. The verified compiler also needs
backend, front and compiler logic. These logic paths are part of the
profile, independent of which stale directories exist. The patch checks
the digest of the complete ordered list before accepting any path.

## Produce the plan in QA

Use a trusted checkout, the verified Bazel 9.3.1 binary and **the same**
build flags and output root as the corresponding proof run. For the
[stand configuration](../../../ci/stand/README.md#stand-procedure), supply
absolute paths for the reviewed fork (`REVIEW`), the disposable Rattle
module (`MODULE`), the Bazel output root (`OUT`), the offline repository
cache (`REPOS`) and a fresh private directory (`PLANS`). Run this in Bash.
Keep the raw query private. It contains machine-dependent paths.

```sh
set -euo pipefail
cd "$MODULE"
bazel --batch --nosystem_rc --nohome_rc --output_user_root="$OUT" \
  aquery --repository_cache="$REPOS" --repository_disable_download \
  --lockfile_mode=error --jobs=8 --define checked=off \
  --output=jsonproto --include_commandline=true --include_artifacts=false \
  'mnemonic("RattleVerdict", //compiler/cli/verified:verified + //tests/programs/boxes:boxes + //tests/programs/bare:bare)' \
  > "$PLANS/verdict.json"
cd "$REVIEW/experiments"
export GOPROXY=off GOTOOLCHAIN=local
go test -count=1 ./02-caches/graph
go vet ./02-caches/graph
for program in compiler/cli/verified tests/programs/boxes tests/programs/bare; do
  go run ./02-caches/graph "$program" "$PLANS/verdict.json" > "$PLANS/${program##*/}.plan"
done
```

The control A action graph produced the following relative names, one per
line including the final LF. The compiler target alone would miss both
unsliced library examples.

| Program | Directories | SHA-256 of plan |
| --- | ---: | --- |
| verified | 566 | `9f38543f1c10c09b07ff5d5a5dd0680da4ddbe26627a817ace3cb1222441771f` |
| boxes, including arena typing | 20 | `bc2d9b6e06d19b9dfbc181bf940f52d580108c1e1a75db1072238b7c90d7f018` |
| bare, including bump typing | 12 | `6e9f761b72ed3b0373dd98f8bab9fb79f0766268a89317c79519b0ebb9f5f1b7` |

## Consume the plan in replay

Apply only this cache patch to the disposable source copy. The independent
[RND-01 patch](../../01-recheck/candidate.patch) modifies a different
script. Pass only the generated `*.plan` files to replay in a read-only
directory (`PLANS`). Mount the corresponding Bazel output tree read-only
and pass its absolute bin directory as `BIN`. Run from the patched Rattle
module with a separate writable scratch directory (`WORK`). Check the
producer exit status before reading the output.

```sh
set -euo pipefail
export BIN RATTLE_CACHE_PLAN="$PLANS/verified.plan"
bootstrap/recheck/caches.sh compiler/cli/verified > "$WORK/verified.paths"
mapfile -t caches < "$WORK/verified.paths"
test "${#caches[@]}" -eq 566
```

For the two test programs use the corresponding program paths and plan
files. Stop on missing or changed plans, missing directories, redirected
cache paths or unsupported programs. Regenerate the plan when inputs
change. Independently review any changes in the rules, logic dependencies
or plan hashes. Never learn a new pin automatically.

This check binds the names and order only. It does not authenticate the
compiler or cache contents, or establish a proof. Keep the independent
source and compiler checks, read-only handoff, dual-kernel verification,
MIR comparison and axiom checks from the
[recheck procedure](../../../rattle/bootstrap/recheck/README.md).

## Stand checks

All three plans matched the pinned paths in the retained QA tree.
In an isolated copy, assigning `sliced` through
`select({"//conditions:default": True})` to `library/arena` removed
exactly `library/arena/arena.typing.cache` from the boxes plan. Replay
refused that unreviewed plan before emitting any path. This was a query
and a refusal test. It did not verify the changed library.
