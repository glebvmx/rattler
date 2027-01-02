# Source release procedure

The proposed v0.1.0 tag identifies a reviewed fork commit. Its automatic
Git snapshot contains the preserved compiler. The separate source archive
provides the [applied profile](../experiments/candidate/README.md) with three
reversible modification notices in `payload/`. Run `restore.sh` before use. See the [release notes and distribution inventory](RELEASE.md).
Keep the historical fork, original ref and [recovery assets](../RECOVERY.md).

## Prepare once

Use an isolated Linux x86-64 host with Git, Bash, GNU tar, gzip, findutils,
coreutils and the [public Go environment](../BUILD.md#public-checks).
Check release, artifact and running job inventories and reserve a new
output path outside Git. Use a clean full clone at the reviewed revision,
no credentials, trusted Git configuration and a single writer. Set REV to
the independently confirmed full commit. Verify the [public checks](../BUILD.md#public-checks)
and the required review and CI before packaging.

```sh
export REV
bash release/source.sh "$OUT"
```

The script applies all ten patches in a disposable clone, checks each Git
tree, exports tracked objects and verifies the unpacked tree. The archive
also carries the distribution notes, fork revision, change list, object
inventory, notice hashes, donor notice, cache-plan generator and verifier.
Record SHA256SUMS separately with the source revision and storage location.
Never overwrite or regenerate a reserved artifact. On interruption inspect
the output and recover the original bytes before any further action.

## Restore independently

Use a second clean full clone and an empty directory. Obtain REV and the
archive digest PIN through an independent trusted channel. Use the exact
recorded fork revision. Disable network access after obtaining the inputs.

```bash
set -euo pipefail
test "$(git rev-parse HEAD)" = "$REV"
printf '%s  %s\n' "$PIN" "$ARCHIVE" | sha256sum --strict -c -
EMPTY=$(realpath -m -- "$EMPTY")
mkdir "$EMPTY"
tar -xzf "$ARCHIVE" -C "$EMPTY" --no-same-owner
pkg=$EMPTY/rattler-0.1.0
grep -Fx "fork=$REV" "$pkg/ORIGIN"
cmp release/restore.sh "$pkg/restore.sh"
cmp release/verify.sh "$pkg/verify.sh"
cmp release/RELEASE.md "$pkg/RELEASE.md"
cmp experiments/02-caches/graph/main.go "$pkg/cache-plan.go"
cmp experiments/13-includes/NOTICE "$pkg/NOTICE.open-rattle"
archive_tree=$(bash "$pkg/restore.sh" "$EMPTY/src")
dst=$EMPTY/checkout
git clone --no-local --no-checkout . "$dst"
git -C "$dst" checkout --detach 3237c1496bb7566637d2bacf51c67d8c984d4e56
clone_tree=$(cd experiments && GOPROXY=off GOTOOLCHAIN=local GOWORK=off go run ./candidate -rc2 "$dst")
test "$clone_tree" = "$archive_tree"
git -C "$dst" ls-tree -r "$clone_tree" | cmp - "$pkg/SOURCES.txt"
git -C "$dst" diff --cached --no-renames --name-status HEAD | cmp - "$pkg/CHANGES.tsv"
```

In a disposable extraction require rejection of missing, edited and
additional files, a changed executable bit and a redirected symlink.
Restore the exact inputs between cases. Check the original archive hash
again. Record limitations separately from passes.

## Release decision

Require identical source trees, reviewed component terms and attributions,
a clean recovery test, closed correctness objections and a reviewed
promotion with successful CI. For promotion check the distribution inputs
against the packaging revision. Keep the recorded ORIGIN revision if a
merge commit has the same tree. With separate publication authorization,
tag the approved snapshot, publish only the verified archive, checksums and
notes, then verify the remote tag and downloaded bytes. Stop on drift.
Before publication, rollback means leaving the existing refs and assets
alone. After publication, flag a bad release and restore from the retained
digest. Never move an existing tag or silently replace an asset.

The [input inventory](../docs/inputs/README.md) records unresolved
redistribution questions for external build caches. Exclude them, all
private attestations and compiler binaries. Preserve the three upstream
x86 example executables as fixtures alongside their assembly sources. Public source recovery leaves
independent compilation and machine-to-machine comparison open.
