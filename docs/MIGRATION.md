# Qedran repository continuity

## Qedran rename

On 2 January 2027 the owner renamed the standalone repository in place
from `glebvmx/rattler` to [glebvmx/qedran](https://github.com/glebvmx/qedran).
GitHub retained ID **1520372976**, all 142 branch tips, both tag objects,
the 34 issue and pull request records, and all three active rulesets.
The old GitHub URL redirects to the new one. Never reuse the former name.
The archived fork and published assets remain at their original locations.

The owner scheduled the rename during candidate regression. The rename
did not change the running inputs, switch history or establish a regression
result. The default branch remained `main`. Pages still serves `/docs`
from that branch, with the project URL now under `/qedran/`.

### Independent history

The owner authorized a separate switch of `main` and `develop` during
regression. The [new root](../UPSTREAM.md#qedran-history) preserves
the exact previous main tree. The original tips remain available at
`archive/pre-qedran-main` (commit `f02b5b94df2cc488b106d8b60ede957c153b1c64`)
and `archive/pre-qedran-develop` (commit `6abf1af613f512a4177f3b27f71c8fb25eac5e3b`).
Keep these branches in full clones. Use a fresh checkout or save local
work before porting changes. Merging the archived history back into
either branch fails the single-root check.

The switch includes the canonical links and Pages paths. It preserves
the original tags, upstream authorship and the input documentation
specific to `develop`. The candidate continues to use its original
commits. Neither this switch nor the public input checks certify it.

### Migration checklist

The original sequence below records the planned checks. The timing
exception above applies only to the repository name.

1. Confirm the name checks, the CTX plan, independent review and the
   pre-change regression results. Record the current refs, open work,
   issue and release IDs, asset digests, rules, Pages URLs and CI results.
   Stop on missing evidence, conflicting ownership or concurrent changes.
2. Verify both protected branches accept the two exact paths only for
   the same ID. The PR workflow reads its status checker from the base
   branch, so the transition must reach both branches before the rename.
3. Change the repository name once. Resolve the old and new URLs and
   compare the ID and inventory before updating origins, the CTX source,
   the project catalogue, checks, badges and documentation. Update the
   self row in `ci/catalog/projects.tsv`, the badge URLs and the Pages
   prefix in `ci/docs/main.go` together with their published links.
   Run the live catalogue check against the renamed repository and test
   Pages routes separately. Offline checks cannot verify redirects.
4. Migrate each consumer after checking imports and pinned releases.
   Keep published module identities and restore instructions usable.
   Compare the new `qedran` command and the `rattle` alias on the same
   inputs. Scripts using the retired `rattler` command must migrate.
   Recheck both branches before removing the temporary path allowance.

**Rollback.** Stop at the first mismatch and reconcile by ID before
retrying. Revert consumer changes in reverse order through reviewed PRs.
Before reversing a completed rename, restore and test the two-path
identity check on both protected branches through reviewed PRs while
the current name still works. Keep the immutable ID check in place.
Restore the previous name only if the same repository still owns the
new path and the previous path is available. Restore the matching CTX
binding and origins, then verify both branches, releases, CI and Pages
again. Remove the temporary allowance only after those checks pass.
Never overwrite a name or rewrite a published ref.

## Historical fork separation

The procedure below records the earlier move to a standalone repository.
Do not replay it for the Qedran rename.

## Identities and sequence

The source of record before cutover is GitHub repository **1515572435**.
Its parent is [Anthropic Rattle](https://github.com/anthropics/rattle).
The independent destination is **1520372976**. The temporary name is
`rattler-next`. Resolve both IDs before every change. Keep the original
fork, all review history and its two immutable releases. No release is
rebuilt, deleted or reissued.

1. Complete reviewed work through `develop` and `main`. Stop changes
   during the final copy. Save an exact inventory of branch and tag
   objects, protection rules, release asset digests, open PRs and Pages.
2. With destination Actions paused, transfer branch and tag refs using
   their original objects. Compare both inventories, including annotated
   tags and peeled targets. Never force a ref or transplant PR refs.
   Retain the upstream commit, author history, LICENSE, NOTICE, original
   README and the full attribution record in [UPSTREAM](../UPSTREAM.md).
3. Before renaming, prepare the first identity PR against the transferred
   develop tip. The old base policy and status reader only accept the
   fork ID. Use the first-adoption mechanism already in Baseline for
   **both** programs. Limit it to the exact initial develop and main
   base SHAs and destination ID 1520372976. Extract each new program
   from the reviewed head into a clean directory and verify its
   independently reviewed SHA-256 before running or compiling it.
   Reject a wrong event ID, base revision or digest. All other bases
   must use their own policy and status reader. Verify this transition
   offline with the new ID, the original archived bundle pin and
   negative controls. Require independent review of the complete diff
   and both digests before submitting the PR with the rules active.
4. Confirm that the account can reuse the public path. Rename the fork
   to `rattle` and the independent repository to `rattler`. Recheck the
   owner, numeric IDs, fork flags and HTTPS endpoints. Stop on any
   ambiguity. GitHub [disables redirects when a name is reused](https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository).
5. Restore the rules for `upstream/main`, the preservation tag and both
   protected integration branches. Protect the copied source tag as well.
   Keep strict status checks, resolved conversations, disabled force
   pushes and no bypass actors. Enable immutable future releases.
6. Activate the reviewed identity change. Bind the status reader, PR
   policy, project inventory and task plan to the new ID. Only allow
   archive links for historical PRs, runs, tags and release downloads.
   Keep the upstream bundle digest and the published source digest.
   A copied tag alone does not supply a GitHub release.
7. Verify the three stand attestations and independent review for each
   new PR head. Confirm the protected push results separately. Restore
   Pages from `main` under `/docs` with HTTPS, check both languages and
   the badge. Archive the fork only after acceptance.

## Historical links and recovery

After cutover, use the archive's path for the original PR numbers and
review comments. New pull requests have their own numbering. Keep the
original fork's [recovery procedure](../RECOVERY.md) and the
[distribution inventory](../release/RELEASE.md) with its releases.
Check all six preservation assets and both v0.1.0 files against the
saved digests. GitHub may expire Actions logs independently of Git history.

If a check fails, stop publication. Read both repository records by ID
before retrying. Keep both copies and disable further integration on the
unaccepted destination. If a name has moved, vacate the canonical path
only when it belongs to the new ID, restore it to the original ID and
verify the original rules, refs, CI and Pages. Never delete either copy
to recover a name. Resolve an unavailable name with GitHub Support.

The [standalone project plan](ctx/project.yaml) is prepared for the
new identity. Activation requires a verified GitHub-backed namespace and
peer assignment. Preserve the old board's history. Importing a plan
does not establish completion, authorize a compiler build or confer
release permissions.
