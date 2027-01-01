# Standalone Rattler repository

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
