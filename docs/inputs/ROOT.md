# What the Debian archives supply

On 1 January 2027 UTC a maintainer unpacked the [170 pinned archives](debian.tsv)
into an empty directory on the [second host](PUBLIC.md#second-host-recovery).
The archives came from the earlier signed-index acquisition. The fresh
offline comparison used Debian 13.8 amd64 and dpkg-deb 1.22.22.

Every package path matched the unmounted test root. **52 additional paths**
came from outside the extracted tree. Only the package column can be
reproduced from the public archives alone.

| Entry | Packages | Test root | Extra |
| --- | ---: | ---: | ---: |
| Regular files | 11,698 | 11,730 | 32 |
| Symbolic links | 1,824 | 1,832 | 8 |
| Directories below the root | 1,426 | 1,438 | 12 |
| Total | 14,948 | 15,000 | 52 |

## Repeat the extraction

Use a new, private, empty working directory on an isolated Linux machine,
Bash 5, GNU coreutils, GNU findutils and dpkg-deb. Run unprivileged with
networking disabled. Set `INVENTORY` to the absolute path of
[debian.tsv at the reviewed revision](https://github.com/glebvmx/rattler/blob/01c26ffc95c8e859de8c1512c9562be47906df1e/docs/inputs/debian.tsv)
and `DEBS` to a read-only directory containing the 170 authenticated
[Debian downloads](PUBLIC.md#signed-packages-and-offline-environment).
Use ordinary archive names without backslashes or newlines. The inventory
SHA-256 was `b5f5fdbfddd3a80a7606ae93f8d60639f60b94632b6f7f8a654f7a717b310358`.

The commands compare the complete digest list before extraction, then
unpack in inventory order. No package scripts run. The recorded invocation
used `unshare -Un --map-current-user` to retain a nonzero user ID.

```bash
set -euo pipefail
export LC_ALL=C
umask 022
test "$(id -u)" -ne 0
mkdir packages
sha256sum "$DEBS"/*.deb > archives
awk -F '\t' 'NR > 1 {print $7}' "$INVENTORY" > pins
test "$(wc -l < pins)" -eq 170
test "$(sort -u pins | wc -l)" -eq 170
cut -c1-64 archives | sort > actual
sort pins | cmp - actual
declare -A files
while IFS= read -r line; do
    files[${line:0:64}]=${line:66}
done < archives
while IFS= read -r pin; do
    dpkg-deb -x "${files[$pin]}" packages
done < pins

inventory() (
    out=$PWD
    cd "$1"
    find . -type f -print0 | sort -z | xargs -0 -r sha256sum > "$out/$1.files"
    find . -type l -printf '%p -> %l\n' | sort > "$out/$1.links"
    find . -mindepth 1 -printf '%p\t%y\t%m\n' | sort > "$out/$1.modes"
)
inventory packages
wc -l packages.{files,links,modes}
sha256sum packages.{files,links,modes}
```

Check the three manifests against these SHA-256 values before continuing.

```text
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  packages.files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  packages.links
7c12f4ba26952e1af68a7183f1289b0eae91ffc55b3d69cea11b20908a54e22f  packages.modes
```

## Compare a prepared root

Continue in the same shell with a stable, unmounted comparison directory
named `base` alongside `packages`. A local root may contain private data.
Keep its manifests local. The line format assumes the simple paths and
link targets in this set, without tabs or newlines.

```bash
inventory base
for part in files links modes; do
    sort "packages.$part" > expected
    sort "base.$part" > observed
    comm -23 expected observed > "missing.$part"
    comm -13 expected observed > "added.$part"
    wc -l "missing.$part" "added.$part"
    test ! -s "missing.$part"
done
```

The three missing counts were zero. The check compares file bytes by
SHA-256, literal link targets and every path's type and permission bits.
A changed entry leaves the expected row missing. The modes list includes
files and links, so its 52 additions already include the other two counts.
Inspect the additions separately.

As negative controls, remove the first **package** row from a copy of the
corresponding base manifest, one manifest at a time. Each comparison
exited 1 and reported precisely the removed row. Removing only the extra
`./dev/null` file row instead left the check successful and reduced the
file additions to 31. This is a containment check. It cannot certify a
clean root. Setup attempts with a mapped UID of zero and then unset input
paths stopped before extraction. The comparison uses an absolute output
directory so a symlink to a root cannot redirect the reports to its parent.

## What the test host added

- Four empty device mount points under `/dev` for `null`, `zero`, `random`
  and `urandom`. The `fd` link points to `/proc/self/fd`. The `stdin`,
  `stdout` and `stderr` links point to entries 0, 1 and 2 there.
- Three local files under `/etc` for `passwd`, `group` and `hosts`.
- Four links under `/usr/bin`. The targets of `awk`, `c++`, `cc` and `sh`
  are `mawk`, `g++`, `gcc` and `bash`, respectively.
- Seven directories comprising `/work`, `/root/.cargo`, `/opt` and its
  `bin`, `go`, `rust` and `vendor` subdirectories. The three extra files
  here were `/root/.cargo/config.toml`, a copy of the [build input hashes](../../ci/build-inputs.sha256) in `/opt/build-inputs.sha256`
  and the [native tool hashes](native-tools.tsv) in `/opt/native.sha256`.
- Five Python 3.13 cache directories with 22 bytecode files. The retained
  list of file hashes covered 11,708 files. All matched. The 22 bytecode
  paths appeared in the type and mode record but had no historical
  content hashes. Their presence does not establish a build dependency.

The [earlier checks](PUBLIC.md#signed-packages-and-offline-environment)
used a separate network namespace with loopback, the host kernel, a proc
mount and four host device binds. The launcher bound the four tool and
vendor directories read-only, mounted a writable work tree and used
tmpfs for `/tmp` (8 GiB) and `/root` (4 GiB). The home mount hid the
on-disk Cargo config. The launcher supplied a fresh copy pointing to
`/opt/vendor`.

The comparison excludes ownership, timestamps, hard-link relationships,
extended attributes and runtime mount contents. It neither configures a
bootable system nor determines the minimum inputs for a compiler build.
It ran no bootstrap, proof or consumer suite. Independent replication
remains open.
