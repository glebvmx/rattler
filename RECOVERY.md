# Qedran recovery

Snapshot taken on 2026-12-28. Source commit [3237c1496bb7566637d2bacf51c67d8c984d4e56](https://github.com/anthropics/rattle/commit/3237c1496bb7566637d2bacf51c67d8c984d4e56) has tree 9493ee9075eac51400db09d3dbdb5c37357a0a0f. The original commit was unsigned. Preserve the trusted hashes for the source bundle and private control A archive separately from the archives.

The bundle includes HEAD and the only upstream branch, main. No tags, gitlinks or LFS pointers were found. Pull request refs are excluded. All upstream license and attribution files are in the original tree. The license inventory hashes names matching LICENSE, COPYING or NOTICE with optional extensions. It is not a redistribution opinion for separately downloaded dependencies.

## Restore the upstream source

Download the six individual assets from the [preservation release](https://github.com/glebvmx/rattle/releases/tag/upstream-2026-12-17-3237c1496) (including SHA256SUMS) into one directory and run from there. Use an empty destination. Only the file protocol is needed.

```sh
set -eu
echo "fa278176acfcc651877b3cdf29c80e47433e6beb6a974fc0a8b3618c1eef5081  SHA256SUMS" | sha256sum -c
sha256sum -c SHA256SUMS
export GIT_ALLOW_PROTOCOL=file
test ! -e recovered
git init -q --initial-branch=main recovered
git -C recovered bundle verify "$PWD/anthropics-rattle.bundle"
git -C recovered fetch "$PWD/anthropics-rattle.bundle" refs/heads/main
git -C recovered switch -C main FETCH_HEAD
test "$(git -C recovered rev-parse HEAD)" = 3237c1496bb7566637d2bacf51c67d8c984d4e56
test "$(git -C recovered rev-parse HEAD^{tree})" = 9493ee9075eac51400db09d3dbdb5c37357a0a0f
git -C recovered fsck --full --strict
git -C recovered show-ref --head | awk '{print $1 "\t" $2}' | sort | diff -u upstream.refs -
(cd recovered && sha256sum --quiet -c ../licenses.sha256 && sha256sum -c ../build-inputs.sha256)
```

## Restore the fork at 16600437

The separate fork backup at `166004370489d65e762516d295ad5dca42cd8d39` contains 21 branches, one annotated tag and 60 reachable commits. It predates this procedure. It includes development history and the original upstream ref. Pull-request refs, GitHub settings, release assets, CI logs and the private control archives require separate preservation. Keep both files below outside the working repository. Verify these pins from an independently trusted copy before opening a bundle.

The following restoration passed in an empty offline environment. Run it from the backup directory with Bash, Git and GNU coreutils.

```sh
set -euo pipefail
echo '33add12efd1cdbf735ce3486bac850dcb1656d8449d509e20addffba7956875d  rattler-16600437.bundle
433b5625edab765be472ed7f0bd261d5fc7979b06e27a31a6e4c7f6769ef2f52  refs.tsv' | sha256sum --strict -c -
export GIT_ALLOW_PROTOCOL=file GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
test ! -e restored.git
git init -q --bare --initial-branch=main restored.git
git -C restored.git bundle verify "$PWD/rattler-16600437.bundle"
git -C restored.git fetch --no-tags "$PWD/rattler-16600437.bundle" \
  'refs/heads/*:refs/heads/*' 'refs/tags/*:refs/tags/*'
git -C restored.git for-each-ref --format='%(objectname)%09%(refname)' | LC_ALL=C sort -k2 | cmp refs.tsv -
git -C restored.git fsck --full --strict
test "$(git -C restored.git rev-parse HEAD)" = 166004370489d65e762516d295ad5dca42cd8d39
test "$(git -C restored.git rev-parse HEAD^{tree})" = ca46bc51166dc7cd2fbde4d34e66367c4638a6a5
```

For a new snapshot, fetch all branch and tag refs into an empty bare repository. Set its symbolic HEAD explicitly with `git symbolic-ref HEAD refs/heads/main` in that repository. Check `git rev-parse --verify HEAD` against the independently selected main commit before creating the bundle. Compare its ref list in the format above with the sorted output of `git ls-remote --refs` for heads and tags before and after capture. If either comparison fails, discard the candidate snapshot. Use `git bundle create` with a new output filename and `HEAD --branches --tags`. Pin both new files and repeat the isolated restore before retiring any previous copy.

## Restore control A

The public bundle restores the upstream Git tree. Baseline verification additionally requires the private Linux amd64 archive from offline control A. Keep it outside Git on the isolated stand. Set `REVIEW` to the absolute path of a separately reviewed fork checkout containing [compiler.sha256](ci/stand/compiler.sha256). The upstream tree lacks this manifest. Run the following from the directory holding the archive.

```sh
set -eu
umask 077
echo 'cc280ac8861b8b287428b16e4871aad5e1a840e7ef68270887814dfe87430987  rattle-control-A-3237c1496.tar.gz' | sha256sum --strict -c -
(cd "$REVIEW" && echo 'da5e2448ca2c705b4e5245e81a245f23aaa75d0c49912411729f4be997ead773  ci/stand/compiler.sha256' | sha256sum --strict -c -)
dest=$(mktemp -d)
tar --extract --gzip --no-same-owner -f rattle-control-A-3237c1496.tar.gz -C "$dest"
CONTROL_A="$dest/rattle-control-A-3237c1496"
cmp "$REVIEW/ci/stand/compiler.sha256" "$CONTROL_A/compiler.sha256"
(cd "$CONTROL_A" && sha256sum --strict -c "$REVIEW/ci/stand/compiler.sha256")
test -x "$CONTROL_A/rattle/build/rattle"
test -x "$CONTROL_A/rattle/build/cargo/release/antt"
```

These checks recover the compiler and AnTT without executing either file. Stop on any failure and recover the pinned inputs. Never substitute the historical package, control B or a new build. Keep control A private and out of production.

The [offline inputs](BUILD.md#offline-preparation-results), proof evidence and bootstrap workspace for the [backend recheck](ci/stand/README.md#stand-procedure) are separate. Restoring the two files alone does not replay the tests or establish correctness.
