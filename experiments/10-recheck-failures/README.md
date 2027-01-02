# RND-10. Recheck driver failure tests

The test design draws on [Guizo's recheck tests at c9cb1b32](https://github.com/guizo-lang/guizo/blob/c9cb1b32b36cf8adb8e1117a9558fcb20869916d/rattle/bootstrap/recheck/recheck_test.sh) and [rattlelang at eb7b1d69](https://github.com/rattlelang/rattle/commit/eb7b1d6930d766c59d5d03c401fbb6a3e289d3e5), both Apache-2.0. This independent Go implementation imports no code from those forks.

Run on Linux with Git, Bash, GNU userland, awk and Go. From the repository root, use

```sh
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -v experiments/10-recheck-failures/*.go
```

Each case copies the [recheck driver](../../rattle/bootstrap/recheck/recheck.sh), claim setup, quotation and module helpers into a fresh temporary tree. `TestRecheck` keeps that copy unchanged. `TestRND01Candidate` applies the [RND-01 patch](../01-recheck/candidate.patch) to that copy alone. The Go test executable plays the roles of mount generation, AnTT, antt-core, the MIR listing tool and assembly. The tree has synthetic inputs and empty caches. The script receives explicit tool paths, a private work directory and `KERNEL=both`. The core stand-in checks that argument. No compiler or proof tools are built or run.

The control reaches the final move with a non-executable text marker. The following ten failures must be rejected in both versions. Each starts with stale output and requires the exact sequence of calls up to the refusal, the expected exit code and diagnostic, an absent destination and no success message.

| Fault | Expected behavior |
|---|---|
| Link in an input cache | Stop before mount generation |
| Claim checker or core failure | Stop before processing the verdict |
| Quotation failure | Propagate failure from the core through the awk pipeline |
| Mismatched MIR entry point or type depth | Stop before backend verification |
| Backend checker or final core failure | Stop before assembly |
| Assembly failure or changed program during assembly | Keep the candidate out of the destination |

The original Linux stand run passed these 11 synthetic cases in 0.76 seconds. The control published its marker and the ten refusals left no destination or success message.

## Failed extraction in the complete driver

Two additional cases inject failure into the first command of the extraction pipeline, once for `claim.listing` and once for `final.listing`. The fixture runs the real `sed`, emits all bytes and then reports failure with exit 42. Both downstream commands can still succeed. Unlike the [isolated comparison tests](../01-recheck/), these cases follow the driver through its decision to publish.

The frozen driver is expected to reach assembly and publish the marker despite the injected failure. This expectation records the original defect. The candidate must propagate exit 42 after the final core stage, with the injected diagnostic, no assembly call, no output file and no success message.

The second injection requests `$WORK/claim.items` as the destination. A fixed intermediate filename there could expose listing bytes after a refusal. The comparison uses a new private directory and removes it on exit. The tests check both the destination and scratch cleanup.

## Limits

The test inspects orchestration and publication behavior. Its evidence depends on the copied scripts, host tools, Go harness and simulated stage outputs. Synthetic listings and cache records convey no proof. No actual kernel checks, executable verification or compiler claims follow from this suite. See [the upstream recheck procedure](../../rattle/bootstrap/recheck/README.md) for those trust assumptions.
