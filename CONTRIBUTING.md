# Contributing to Qedran

Qedran is an independent research language derived from Anthropic’s Rattle. Anthropic’s original contribution policy applies to the original release. Read [Project Status](README.md#project-status) and the [roadmap](ROADMAP.md#backlog) before proposing work. Report security or proof-soundness issues through [SECURITY.md](SECURITY.md).

## Prepare a change

1. Check the backlog for an existing task. State the behavior you want to change, the smallest example that exhibits it and the expected compatibility impact.
2. Branch from the current `develop` in a full clone. Keep one independently reviewable change per pull request. Target `develop`. Maintainers promote reviewed snapshots to `main` separately.
3. Preserve Git history, attribution, [LICENSE](LICENSE), [NOTICE](NOTICE) and any applicable third-party notices. For an adaptation, link the source commit, record its license and explain what changed.
4. Keep the [preserved paths](UPSTREAM.md) intact. The baseline job enforces the original compiler, AnTT, x86 model, skills, agent instructions and license files. Put proposed patches, isolated callers, evidence and limits in [experiments](experiments/) until a separate development policy is approved.

Use Go for new automation. For language work, read the [Rattle guide](skills/rattle/SKILL.md) and [AnTT guide](skills/antt/SKILL.md). Keep existing upstream tools available. Avoid generated binaries, build trees, credentials, internal addresses and private logs in commits or PRs.

## Supply evidence

Start with the [public checks](BUILD.md#public-checks) in a clean, isolated checkout. Never run unreviewed build scripts with credentials. Record the full source revision, tool versions, commands, expected results and actual exit codes. Mark a check that did not run as untested.

- **Behavior changes.** Include a minimal regression that fails for the intended reason on the unmodified input and passes with the proposed change. Cover relevant error paths and boundaries. Separate a diagnostic improvement from a change in what the compiler accepts.
- **Contracts and proofs.** Include the affected claim, the AnTT proof and a deliberately invalid companion. Check the valid case and confirm that the invalid case fails at the intended goal. A timeout, crash, missing input or resource limit is inconclusive. Preserve both kernel checks, negative cases, overflow checks and axiom reporting. Never add an assumption or suppress a check to obtain a pass.
- **Compatibility.** Describe changes to the CLI, source syntax, ABI, library contracts, artifacts and proof caches as applicable. Keep the [pinned LZ4 and ACL cases](VERIFICATION.md#compatibility). For compiler or library work, supply upstream and consumer results for the changed inputs or leave adoption open. Historical attestations cannot verify changed code.
- **Documentation.** Check relative links, fragments, images and examples from the documented directory. Inspect narrow screens, light and dark themes, and the expanded original README. Keep commands that require private inputs separate from public instructions.

## Review and merge

Follow the [soundness policy](experiments/06-trusted-base/README.md) for sensitive paths. Explain which evidence supports the change and what remains trusted. A suitable PR section for a documentation-only change would be

```markdown
## Soundness

The compiler TCB and all proof checks remain unchanged. The examples use
existing commands and keep the public and private inputs separate.
```

Both the pull request review and the independent review must cover the exact head SHA. Maintainers coordinate independent review. For work tracked in CTX, the assigned reviewer records the decision there. Contributors can propose patches without private infrastructure access.

Resolve all review threads before merging. A new head invalidates previous approval. Review the updated diff and obtain fresh checks and review for that SHA. Only a maintainer who has checked the evidence may record the independent review status. GitHub dismisses stale approvals on push and sets no minimum number of GitHub account approvals. The separate `Independent review` status remains mandatory.

Both protected branches require `Baseline integrity`, `Independent review`, `rattle/upstream`, `rattle/lz4` and `rattle/acl`. Reviewers check their latest results, the target branch, the head SHA and unresolved threads before merging. Verify the resulting commit and its CI on the target branch. See [how the checks work](ci/stand/README.md#two-execution-boundaries).

Do not rebuild a released version or publish control executables. For recovery, use the [original bytes and pinned hashes](RECOVERY.md). The two baseline bootstrap runs are complete.
