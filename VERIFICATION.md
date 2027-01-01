# Verification evidence

The [upstream threat model](rattle/docs/THREAT_MODEL.md) and [AnTT trusted base](antt/README.md#trusted-base) define the starting assumptions. Proofs concern MIR and formal machine models. The source-to-MIR translation, contract interpretation, toolchain, driver, caches, linked AnTT and musl, foreign contracts and correspondence to actual Linux and x86 hardware remain relevant trust assumptions.

## Required checks

Run tests on a trusted snapshot in isolation. Keep the executable identity and logs for each command. From the `rattle/` subdirectory, upstream specifies the following separate test runs.

```sh
bazel test --define checked=off //...
bazel test //compiler:proved //compiler:verdicts
```

The first invocation alone cannot establish compiler proof coverage. Record both results and perform the [independent backend recheck](rattle/bootstrap/recheck/README.md) with KERNEL=both in clean, isolated environments. Preserve the original claim, verdict, kernel configuration, axiom reports and any unverified steps. Confirm overflow checking and review all changes to admitted assumptions or trust boundaries.

For negative tests, pair a known valid example with a false statement, broken postcondition or invalid proof term. Check that the positive case succeeds and the negative case is rejected for the expected reason. A timeout, missing dependency, crash or skipped check is inconclusive and blocks acceptance.

## Compatibility

Run the [A and RC2 compatibility tests](experiments/18-regression/#backward-compatibility) in isolation for the checkout commands and native examples. Check the pinned consumers separately.

- [LZ4 input](https://github.com/glebvmx/rattle-rnd/tree/cf87893c62ecd02e38afd547baee3639db9272f0) covers strict and permissive decoding, caller-owned output windows, edge conditions, differential checks and existing proofs.
- [ACL input](https://github.com/glebvmx/rattle-acl-engine/tree/c013d7827a6eb3a6ec6624c62dda8d66d32caed7) covers classification, preservation, counterexamples, equivalence and the expected UNKNOWN response on exhausted budgets.

Keep consumer checkouts disposable. Record each check with its source commit, compiler hash, test environment, logs and result. Compare the installed file and the Bazel output of the original [bootstrapped rule](rattle/BUILD.bazel) with the [control A digest](ci/stand/compiler.sha256).

## Initial measurements

For control A, see the [repeated consumer measurements and ELF comparison](experiments/12-bench/). The historical hosted tests below used [earlier consumer pins](https://github.com/glebvmx/rattler/blob/af889322e5b76e7bd7b7b318ce04e82b06a6377c/ci/baseline.go). The [current compatibility record](#compatibility) identifies the inputs for A.

The [first hosted run](https://github.com/glebvmx/rattle/actions/runs/52383975754) used revision `af889322e5b76e7bd7b7b318ce04e82b06a6377c` and the existing amd64 package. All four jobs passed. Times include checkout and dependency resolution on separate Ubuntu 24.04 runners. They are individual observations, unsuitable for measuring small compiler speed changes.

| Check | Elapsed | Coverage |
|---|---:|---|
| [Integrity](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031373634) | 21 s | Source identity and input hashes |
| [Upstream](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031591103) | 11 min 12 s | cat program family |
| [LZ4](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031591164) | 10 min 17 s | Strict and permissive decoding, proof hashes, migration and regression |
| [ACL](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031591181) | 20 min 20 s | Default verifier with positive and negative proof cases |

The [recovery record](https://github.com/glebvmx/rattle/pull/1#issuecomment-8164433080) covers the published assets and independent compiler selection checks. The first hosted run verified the packaged and installed files. A separate offline check verified both consumers' Bazel outputs with SHA-256 and cmp. Those runs concern the historical compiler only.

In a disconnected Debian 13 user space, the upstream stack runner passed in 161.45 s including 72 Bazel actions and checks of core and std. An existing AnTT executable checked 2,178 declarations in 85 standard library modules with its cache disabled. Its locally measured SHA-256 was `b5675ff69747af4849c0019902cff3796a9473df0e23e723cbe721ff355d7aae`. Its provenance was not independently attested.

The native CLI sample used the upstream fixture gate's nat, char and string extensions. There were 49 successful cases, 40 expected diagnostic rejections, two undetermined implicit cases and two expected resource limits. The last two categories are separate from proof rejections. See the [control A evidence](ci/stand/README.md#attesting-the-frozen-inputs) for later tests and the scoped backend recheck. Independent VM reproducibility remains open.

## CI scope

The [library matrix](experiments/18-regression/CONSUMERS.md) records an
additional offline experiment on A and RC2. It uses newer consumer
revisions than the required LZ4 and ACL baselines. Keep the baseline
attestations tied to their original inputs.

The [stand procedure](ci/stand/README.md) covers the fork's pinned compiler. GitHub Actions checks its manifest and Go driver on every baseline run. The heavy tests run separately on an isolated stand. Check the compiler digest and the logs of each suite before attributing any result to the fork compiler.

The [workflow](.github/workflows/baseline.yml) checks ancestry and rejects edits to the original implementation, proofs, bootstrap, skills and license files. Pull requests targeting `develop` or `main` check the exact head, including after description edits. A newer event supersedes the previous run for that PR. Pushes run only on those two protected branches and check each resulting commit independently. Both events require all three regression checks. The final Baseline integrity job fails if any required result is missing. The [operator procedure](ci/stand/README.md#attesting-the-frozen-inputs) describes the evidence and trust boundaries.

For manual diagnosis select **Actions → Baseline → Run workflow** and a reviewed branch. Compare the SHA in the summary with the intended revision. This executes the public checks and input matrix only. The diagnostic job has a distinct name, omits PR policy and stand confirmations, and cannot satisfy the required check. Review individual step timings in the run. If a PR run is missing, check repository Actions permissions, the fork banner and event delivery before making a meaningful description correction. Never publish a synthetic success.

- Upstream restores the pinned Git bundle and requires control A evidence for the full standard suite, proof and verdict targets and the scoped backend recheck.
- LZ4 checks the consumer revision, source inventory, A pin and proof manifest. Require the stand results for strict and permissive decoding, liblz4 comparison, all three proof digests, both migration proofs and the native tests.
- ACL requires the unmodified consumer verifier, classifier and wire verdicts, theorem artifacts, no nonempty axiom lists, external library clients, false postcondition and suffix index rejections, borrow violation, IPv6 and IPv4 negative proofs, and the default Go checks including equivalence, counterexamples and budget exhaustion. The [stand record](ci/stand/acl.sha256) also covers separate `--go` and `--netns` runs. Both passed all 257 required results, including 97 top-level Go tests. The [consumer's hosted CI](https://github.com/glebvmx/rattle-acl-engine/actions/runs/52583611748) is a separate check.

Treat inconclusive reports, skipped required tests, new axioms and disabled proof checks as blockers. Never replace a missing consumer result with a historical result from another compiler.

For performance comparisons, record the input hash, CPU model, concurrency, elapsed time and peak memory. Separate cold dependency resolution, compiler execution, proof checks and warm-cache results. Use the same fixture and compiler digest across runs.
