# Checking dependency notices offline

On 31 December 2026 the second [maintainer host](PUBLIC.md#second-host-recovery) fetched 43 files directly from the public origins in [artifacts.tsv](artifacts.tsv) using a new directory. All archive and patch hashes matched. The [member inventory](archive-notices.tsv) records paths and SHA-256 values of selected files inside the archives. Use the first three fields to find the corresponding archive pin. The member hash covers the uncompressed file bytes.

| Inputs | Matching members | Other checks |
| --- | ---: | --- |
| 21 crates in [Cargo.lock](../../antt/Cargo.lock) | 43 | All 21 names, versions and archive hashes matched the lock. |
| tinyjson 2.5.1 | 1 | This is the additional Bazel crate. All 22 crates' packaged Cargo.toml names, versions and license strings matched the artifact table. |
| 14 Bazel module archives | 26 | The 13 available [root license digests](bazel-notices.tsv) matched. Six AUTHORS files and seven nested files supplement those roots. |
| 7 registry patches | Outside the tar scan | [Offline replay](PATCHES.md) matched all seven locked MODULE.bazel files after one version edit each. Their origin, hashes and review flags remain in the artifact table. |

The 70 paths have 28 distinct content hashes. Retain repeated paths when reviewing attribution. For example, `libmimalloc-sys` includes separate license files under both `c_src/mimalloc/v2` and `c_src/mimalloc/v3`. The nested module files occur in `package_metadata`, `protobuf`, `rules_python` and `rules_rust`. Some belong to fixtures or examples. Inventory membership alone cannot establish which files a particular build includes.

## Repeat the member comparison

Use a clean checkout at an independently verified commit. Review the origin URLs before downloading. Store the original compressed bytes of each `crate`, `crate-extra` and `module` row under its lowercase SHA-256 as the filename in an otherwise empty directory. Set `ARCHIVES` to that absolute directory. The seven `patch` rows are plain diffs and can be verified separately by SHA-256.

Disconnect networking and run the following from the repository root with Bash, GNU tar, gzip, awk, GNU coreutils and `cmp` from GNU diffutils. The comparison is specific to the reviewed tarballs and their simple filenames. It preserves leading `./` and archive prefixes. It checks all 36 archive hashes, including the archive with no matching member.

```bash
set -euo pipefail
export LC_ALL=C
unset TAR_OPTIONS
inputs=docs/inputs
: "${ARCHIVES:?set ARCHIVES to the directory of verified downloads}"
{
  printf 'kind\tartifact\tversion\tmember\tsha256\n'
  awk -F '\t' '$1 ~ /^(crate|crate-extra|module)$/ {print $0}' "$inputs/artifacts.tsv" |
  while IFS=$'\t' read -r kind name version sha rest; do
    archive="$ARCHIVES/$sha"
    printf '%s  %s\n' "$sha" "$archive" | sha256sum --strict --quiet -c -
    tar -tzf "$archive" |
    awk -F / '$NF ~ /^(AUTHORS|COPYING|LICENSE|LICENSE-APACHE|LICENSE-MIT|LICENSE-UNICODE|LICENSE[.]txt|NOTICE|UNLICENSE)$/' |
    while IFS= read -r member; do
      digest=$(tar -xOzf "$archive" -- "$member" | sha256sum)
      printf '%s\t%s\t%s\t%s\t%s\n' "$kind" "$name" "$version" "$member" "${digest%% *}"
    done
  done | sort
} | cmp - "$inputs/archive-notices.tsv"
```

The pipeline reproduced the inventory generated with Python's tar reader. Two negative checks used disposable copies. Changing one expected member hash caused the comparison to fail. Replacing the `rules_kotlin` tarball also failed, even though it contributes no rows to the inventory.

## Tool distributions

On 31 December 2026 the second maintainer host checked 21 public files against [artifacts.tsv](artifacts.tsv). These included the Rust channel manifest and 20 distributions. The [tool notice inventory](tool-notices.tsv) records 216 member paths with 67 distinct SHA-256 values. It keeps identical files in different distributions separate.

| Distributions | Paths | Coverage |
| --- | ---: | --- |
| Bazel 9.3.1 | 8 | Three outer files and five in `A-server.jar`. The search also covered `jrt-fs.jar`. |
| JDK inside Bazel | 64 | The JDK `release` file reports 25.0.2. The index includes all 62 files under `embedded_tools/jdk/legal/` across 14 modules, plus `ASSEMBLY_EXCEPTION` and `DISCLAIMER` at the JDK root. |
| Rust | 107 | 37 in six installer archives, 35 in six Bazel archives and 35 in six additional [cache observations](README.md#bazel-cache-coverage). The additional archives do not establish which components the build used. |
| Go 1.27.5 | 37 | 21 LICENSE, 15 PATENTS and one AUTHORS file. |

### Check the tool inventory offline

1. Select the `tool` and `rust-*` rows from the artifact table. Store the original bytes by SHA-256 and verify all 21 hashes before reading archive contents. Match the six installer and six Bazel URLs and hashes to the 2026-08-15 Rust channel manifest. The 15 and 20 August rustfmt XZ archives share a filename. Substituting the earlier file for the later one failed the digest check.
2. Read the tarballs and the Bazel executable as archives without installing or executing them. Read both JARs inside Bazel as ZIP files. Match the last path component against the following case-insensitive expression. Also include files below `/licenses/` in tarballs and the JDK files described above.

   ```text
   ^(license|licence|copyright|copying|notice|authors|patents|unlicense|disclaimer|assembly_exception)([-.].+)?$
   ```

3. Exclude the compiled class `A-server.jar!/com/google/devtools/build/lib/packages/License.class`. Join the first three fields of each inventory row to the artifact table. The `area` column distinguishes the outer Bazel ZIP, JDK, nested JAR, Rust and Go. Split nested paths at `!/` to read the inner member. Compare the uncompressed byte count and SHA-256 for each path, preserving case and archive prefixes.

Python archive readers found 217 candidates. A second read with GNU tar and Info-ZIP reproduced all 217 member hashes before the class exclusion. This second check used the original path list. It verifies the selected bytes and cannot detect omissions in the selection rule.

## Debian shared license files

On 31 December 2026 the second host resolved **372 of 373** named file references in Debian copyright notices. The [shared file inventory](debian-common-licenses.tsv) lists 16 names. Fifteen resolved to 12 files, including three names that are symbolic links.

**One missing path.** Line 50 of `usr/share/doc/gzip/copyright` in `gzip` 1.13-1+deb13u1 refers to `/usr/share/common-licenses/GFDL-3`. The paragraph is headed `GFDL-1.3+-no-invariant`. The extracted root and `base-files` 13.8+deb13u8 lack that exact name. The package supplies `GFDL-1.3` and a link from `GFDL` to it. The inventory keeps `GFDL-3` marked `MISSING` without substituting either path.

### Repeat the comparison offline

1. Start with the [verified package archives](PUBLIC.md#signed-packages-and-offline-environment) and their extracted root. From the 170 [package rows](debian.tsv), group by `copyright_package` and verify each `usr/share/doc/<copyright_package>/copyright` against `copyright_sha256`. Read each of the 139 paths once, even when distinct paths share identical bytes.
2. Count literal `/usr/share/common-licenses/` references followed by a filename on the same line. Match `[A-Za-z0-9-]+([.][A-Za-z0-9]+)*` in the C locale. Expand the single brace list in `libffi8` into `MPL-1.1`, `GPL-2` and `LGPL-2.1`. Exclude eight mentions of the directory alone. The 117 paths with named references contribute to `occurrences` on every match and to `copyright_paths` once per name per path.
3. Use `dpkg-deb --fsys-tarfile` on the pinned `base-files` archive. Compare the 23 regular files and three link destinations under `./usr/share/common-licenses/` with the extracted root. For each referenced name, record the target basename, uncompressed byte count and SHA-256 of the target bytes. Check the missing reference directly in the pinned `gzip` archive.

An offline scan with Python and a separate pass with GNU grep, awk and tar agreed on the referring paths, line numbers, names and target hashes. Both used the same package set. This counts explicit file references only. It does not determine which terms apply to a distribution.

## Debian source packages

The [source file inventory](debian-sources.tsv) maps the [170 binary packages](debian.tsv) to 91 source packages by suite, source name and exact source version. Each row records a path relative to the Debian archive root, the byte count and SHA-256 from the source index.

| Suite | Binary packages | Source packages | Files | Bytes |
| --- | ---: | ---: | ---: | ---: |
| trixie/main | 156 | 86 | 279 | 362,048,553 |
| trixie-security/main | 14 | 5 | 17 | 239,912,299 |

### Check the source indexes

On 31 December 2026 the second host verified the [same two InRelease records](PUBLIC.md#signed-packages-and-offline-environment) with `gpgv` and Debian archive keyring 2025.1. It checked the codenames, dates and security expiry, then downloaded both `main/source/Sources.xz` files by hash. Both lengths and both SHA-256 values per suite matched the signed records.

| Codename | Sources.xz SHA-256 | Uncompressed Sources SHA-256 |
| --- | --- | --- |
| trixie | `b449439c113900c8607c1005f7a1ec0704d0f3b7376ba312b2150c79e4e4e06c` | `bf5985d42584fc9c4459e0413bd78c40ee9683021f0e8bfb2423567711dd1766` |
| trixie-security | `2dced865bab24dfea492023721be9ca699f4d2bac7c1db2bca7567a9a185c70a` | `e394d2ccc618919a1958907de5abeef9bf55204c9e47fb25e0f382b6b8fe4cf8` |

1. Use `https://deb.debian.org/debian/` for trixie and `https://deb.debian.org/debian-security/` for trixie-security. After verifying the applicable signed records, append `dists/<codename>/main/source/by-hash/SHA256/<Sources.xz digest>` to the matching root. Check the compressed index before decompression and the uncompressed index before parsing.
2. Locate the binary in the same suite's verified `Packages` by name, version, architecture and SHA-256. Read the source name and parenthesized version from `Source`. Use the binary name or version for each omitted value. Keep epochs and source version suffixes intact.
3. Match exactly one `Sources` stanza by suite, `Package` and `Version`. Check that `Binary` lists the binary package. Join `Directory` with each filename in `Checksums-Sha256` to obtain the inventory paths. Use the archive root for that suite when retrieving the files.

### Check the source files

On the same date all 296 downloads returned HTTP 200. Sizes and SHA-256 values matched the source indexes for all 601,960,852 bytes. A second offline comparison with awk and GNU `sha256sum` reproduced the inventory from the two indexes and verified the files.

For each source package, check its single `.dsc` descriptor against the index before reading it. Compare `Source` and `Version` with the inventory and check the relevant binary names in `Binary`. Compare the descriptor's `Checksums-Sha256` entries with the other files in that source package by filename, byte count and hash. All 91 descriptors matched, accounting for 205 other files. Use the exact source version even when it differs from the binary version, as it did for 18 packages.

The [missing gzip reference](#debian-shared-license-files) was already present in `debian/copyright` inside `gzip_1.13-1+deb13u1.debian.tar.xz`. Its bytes matched the binary package's copyright file. In `base-files_13.8+deb13u8.tar.xz`, the three `base-files/licenses/GFDL-*` files (1.1, 1.2 and 1.3) matched the files in the extracted package root.

These checks establish availability at retrieval under the Debian archive signatures. Mirrors rotate and signed metadata expires. The host did not rebuild Debian packages or assess redistribution rights.

## Source signatures

On 31 December 2026 the second host checked the 91 signed Debian descriptors and all 31 detached upstream signatures in the [source inventory](debian-sources.tsv). The [results by package](debian-signatures.tsv) distinguish the two kinds of signatures and the key material used. The other 60 source packages had no separate `.asc` entry in this inventory.

| Input | Key source | Accepted |
| --- | --- | ---: |
| Debian `.dsc` | trixie `debian-keyring` 2025.07.26 | 81/91 |
| Same descriptors | sid `debian-keyring` 2026.06.27 | 81/91 |
| Upstream `.orig.tar.*` with matching `.asc` | Each pinned package's `debian/upstream/signing-key.asc` | 19/31 |
| Ten of those archives | Separate GNU keyring snapshot | 5/10 |

**Debian descriptors.** Both keyring versions accepted 79 descriptors. Only the trixie set accepted `iproute2` and `libcap-ng`. Only the sid set accepted `curl` and `krb5`. Neither accepted `debianutils`, `file`, `grep`, `libzstd`, `nghttp2`, `perl`, `python3.13` or `rtmpdump`.

**Upstream archives.** Of the 12 cases rejected with the packaged keys, ten had identical key files in the newer sid packaging. For `mawk` and `p11-kit`, `sqv` reported expired keys with the original files and no binding at signing time with the updated files. In the separate GNU sample, `libidn2` passed only with the GNU keyring. `gnutls28` and `ncurses` passed only with their packaged keys. Keep these outcomes separate. Eleven archives had no accepted signature in the checks performed.

### Reproduce the signature checks

1. Match each row by suite, source and exact source version to the [verified files](#check-the-source-files). For `dsc`, use the cleartext-signed descriptor. For `asc`, remove the final `.asc` to identify the signed archive. Preserve the original compressed bytes.
2. For descriptors, obtain the two `debian-keyring` packages through their signed Debian indexes. Read `debian-keyring.pgp`, `debian-maintainers.pgp` and `debian-role-keys.pgp` from `usr/share/keyrings/` in each package without installing it. Keep the two sets separate.
3. For detached signatures, read `debian/upstream/signing-key.asc` from the corresponding `.debian.tar.*`. Compare the file with `key_sha256`. For rejected signatures only, compare the same path from the sid version in `sid_source_version` with `sid_key_sha256`. Test changed keys against the original signed archive. The GNU column uses a single HTTPS snapshot of `https://ftp.gnu.org/gnu/gnu-keyring.gpg` with SHA-256 `4ca09b53f83528ed6b73d2e212f03f659fedc7e16da6369f0ae7b6da5c0acf82`.
4. Disconnect networking. The host used `sqv` 1.3.0 (Sequoia OpenPGP 2.0.0) with its default policy and clock. Set `keys` to one extracted keyring directory, `clear` to a fresh output path and the other variables to verified files. Use only the command for the relevant row.

```sh
sqv --keyring "$keys/debian-keyring.pgp" --keyring "$keys/debian-maintainers.pgp" \
    --keyring "$keys/debian-role-keys.pgp" --output "$clear" --cleartext "$dsc"
sqv --keyring "$keyfile" --signature-file "$signature" "$archive"
```

The host required exit zero, one fingerprint on stdout and empty stderr. All accepted descriptor payloads matched the original cleartext after dash unescaping and ignoring trailing newlines. Negative controls rejected an edited copy of the gzip descriptor, the acl signature paired with the attr archive and the acl signature checked with curl's key file.

### Key sources and limits

The trixie keyring package matched SHA-256 `b201fc5165cb91c0a8712c9a0fa8dded15729cb25cbe9d5e743986ec9b1256fb` in the [second host's Packages index](PUBLIC.md#signed-packages-and-offline-environment). The sid package matched `7f2f3eb718818e09a8beb5b05b4d9eef5d766d8d1c5c128da834bbe371024507`. For sid the host verified `InRelease` with the Debian archive keyring and checked the suite, codename, date and expiry. The record was dated 31 December 2026 at 14:11:44 UTC and valid until 7 January 2027 at 14:11:44 UTC.

| sid record | SHA-256 |
| --- | --- |
| InRelease | `97f975bf7ac0fbfc38b16c5e763fdeb504ef3b1cdfb87599f60a433620b7d1b5` |
| main/binary-amd64/Packages | `d4597ce7ec478ec8aac257f2a1720aea155feac2ea470ea110bb799a52ef6f39` |
| main/source/Sources | `1f2575816a2f675d2d91ef4b5af18205be6b049559d46ab1a6f6b4ce8e6b1d1d` |

In the table, `pinned` uses trixie keyrings for descriptors and the package's own keys for archives. `unchanged` means identical key bytes with no new run. A dash means untested or inapplicable. `accepted_fingerprint` records the fingerprint reported on success. Where more than one check passed, the fingerprints agreed.

Failures distinguish a missing key, expiry, a rejected SHA-1 certification (`sha1-policy`) and an unavailable binding at signing time (`binding`). A failure alone does not establish tampering. The packaged keys share Debian's trust chain with the archives. These observations do not independently establish every publisher's identity, upload authorization or later revocation status.

### Additional publisher keys

On 31 December 2026 the second host verified two more descriptors beyond the 83 accepted across the two original keyring sets. [Debian's service key](#debian-tag2upload) accounted for `debianutils` 5.23.2 and a [dated keyring](#dated-debian-indexes) for `grep` 3.11-4. Across all checks **85 of 91 descriptors** passed at least once. Six remain unresolved (`file`, `libzstd`, `nghttp2`, `perl`, `python3.13` and `rtmpdump`). The detached archive count remains **20 of 31**. These totals combine different key sources. No single keyring achieved them.

The [direct lookups](direct-keys.tsv) cover the 12 descriptors that failed with at least one original set and three selected upstream signatures. Join on `source` and `kind` in the [original results](debian-signatures.tsv). A lookup fingerprint can identify a signing subkey. A dash for `key_sha256` means the lookup returned no certificate (`unavailable`), so there was no signature test with that source. The table excludes the separate service and historical checks below.

- **Descriptors.** Query the [Debian key server](https://keyring.debian.org/) at `/pks/lookup?op=get&search=0x<FINGERPRINT>` over HTTPS. Keep the single ASCII public key block including both armor lines and the final LF. Seven of ten distinct queries returned keys covering nine descriptors. Only `curl` and `krb5` passed, both already accepted with sid. Four checks failed on SHA-1 policy and three on binding.
- **Archives.** For `mawk`, use the RSA 3072 key from [Thomas Dickey's directory](https://invisible-island.net/public/). For `e2fsprogs` and `libcap2`, read `keys/D36F769BC11804F0.asc` and `keys/29EE848AE2CCF3F4.asc` respectively from the [kernel.org key repository](https://korg.docs.kernel.org/pgpkeys.html) at `3ee0f11d7ab7879fdb342a370bcb78a13a095bf1`. The first two checks failed on binding and the last on SHA-1 policy.

For each returned file, match the SHA-256 of the armored bytes and require a single primary fingerprint matching the lookup. Use that file alone with the original signed input and the [same offline verifier and policy](#reproduce-the-signature-checks). A matching fingerprint constrains which key was tested. It cannot establish ownership by itself.

### Debian tag2upload

The ordinary lookup for `debianutils` returned no key. [Debian tag2upload](https://wiki.debian.org/tag2upload/) publishes fingerprint `374D8CE4DB96E9CBD4C0972A606D084E4683C079` separately. Match each `debian-tag2upload-keyring` package to the [signed indexes above](#key-sources-and-limits) and extract only `./usr/share/keyrings/debian-tag2upload.pgp` without installing it.

| Suite and version | Package SHA-256 | Extracted keyring SHA-256 |
| --- | --- | --- |
| trixie 1.1 | `d9e3ffbdb9048c05f4f6934428040b66da39bce504023c4a85d577e3ba1c14c5` | `a626651f5d60730c6e18902b45ef7249040770f9b3d426969fab22d0609a02ce` |
| sid 1.3 | `81c426f2f48bbb11735c8fab8629837c3d8e282d107c3f70e397586fbee34828` | `33a5b57ea4d47d5d3a327fb573eebd4f7e2c4ed635c2f5cc2269a969010892d6` |

1. Both versions accepted the [pinned descriptor](debian-sources.tsv) with `sqv --keyring "$service" --output "$clear" --cleartext "$dsc"`. They returned the same fingerprint and identical cleartext. Read the upload tag object and signing fingerprint from `Git-Tag-Info`, and the archive tag name and commit from `Dgit`.
2. From `https://git.dgit.debian.org/debianutils`, read each annotated tag with `git cat-file tag "$oid"`. Split before the single `-----BEGIN PGP SIGNATURE-----` line, keeping the preceding LF with the data. Verify the trailing signature over those exact bytes with `sqv --signature-file "$sig"`, the corresponding keyring arguments and the data file.
3. Both original Debian keyring sets accepted upload tag `debian/5.23.2` (object `bce389da2af3d12520ccfb17a11f8275c864ee41`, commit `b999bb0969471d302f1db85e58f17dcb64f274c2`). The signing subkey `F5E7199AEF5E5C67E555873F740D68888365D289` matched the descriptor and mapped to primary `B3131A451DBFDF7CA05B4197054BBB9F7D806442`. Both service keyrings accepted `archive/debian/5.23.2` (object `7544012537963a0ac612945720ba6d3ddd0dae4b`, commit `3d9771c5b744d982f81ffed910008671f54fbec1`).
4. Both commits had tree `ed37665d1b58d66dbbb1511dbe5e3a1d5722d771`. Check the size and SHA-256 of `debianutils_5.23.2.tar.xz` against the verified descriptor. Skip directories and strip the `work/` prefix. All 66 unique regular file paths, content hashes and executable flags matched Git, including seven executables. The comparison excludes ownership, timestamps and byte-for-byte archive regeneration.

### Historical key limits

The Bookworm `debian-keyring` 2022.12.24 linked the `grep` lookup subkey to primary `A2FD948D3153DC841A3E6C8922AFD1C0DAC8BC06`. In that snapshot the primary expired on 14 May 2023, before the signature's stated date of 4 January 2024. The host verified the 11 July 2026 Bookworm `InRelease` (SHA-256 `77737fa4b34f2693e982cc9ee35736816c35a7778fc2d326cc1bbf5b301fe1aa`), its amd64 Packages index (`515e692f2c4121c6fcec444ef100cc18f79a991910615f3a88c8b7becfc94d2f`) and the package (`d7a415d181dfff22b6bad62d493181cc38dbde484d4c50de92c065b58d4a4071`).

None of the Bookworm, trixie or sid sets authenticated the [Debian keyring repository](https://keyring.debian.org/keyring-workflow.html) tags `2023.12.24` for `grep` or `2018.06.04` for `rtmpdump`. Keys from those tags were excluded from descriptor verification.

### Dated Debian indexes

The second host obtained keyring packages through [Debian Snapshot](https://snapshot.debian.org/), independently of the Git tags. The signed indexes below had **expired** by the time of the check. They provide historical evidence only. The host did not configure them as APT sources, change the clock or relax signature policy.

| Signed sid record | `grep` 3.11-4 | `file` 1:5.46-5 |
| --- | --- | --- |
| Snapshot request (UTC) | `20240105T000000Z` | `20250412T000000Z` |
| InRelease date / valid until (UTC) | 4 / 11 January 2024 | 11 / 18 April 2025 |
| InRelease SHA-256 | `d526492bbb94fb23bc2377d801f37d22b386b597240658558fd65fabd2a514de` | `8a0f01380cde6246bdb52d3aa1ad9ebaa59d441ca7e48a4f3e13bbd88e4fb3ed` |
| main/binary-amd64/Packages.xz SHA-256 | `ac903d13f3fcacf89e018a70282417df5150c2fa4d26d75b64f14aaeb28558c7` | `74c8f556971b6817e5da515925a2a768b361f686c17cd0629d2127e128a7a1d8` |
| main/source/Sources.xz SHA-256 | `77ab97eef420e9af9e9980cf275ad8b2e20f0c4b095571e2918af9e63f88386c` | `bdc7378ab0a0031c70890563264ea3aaedef11e569d20dfdee91ae4034841089` |
| debian-keyring version | 2023.12.24 | 2025.03.23 |
| Package SHA-256 | `066707c5d8aa102f0a4a74767469ef90f48046d1fafa6ec22eb0d49329f89c94` | `083e84be328f2445771580aa7ab904c1b52e18cde02bfc7f9952d2aaac434f59` |

1. Under `/archive/debian/<timestamp>/dists/sid/`, verify `InRelease` offline with `gpgv` and the host's Debian archive keyring. Both records returned exit zero and two valid archive signatures. Match the sizes and SHA-256 values of both compressed indexes to the signed record.
2. Follow the `Filename` in Packages under the same snapshot root. Verify the package size and SHA-256. Extract only `debian-keyring.gpg`, `debian-maintainers.gpg` and `debian-role-keys.gpg` from `usr/share/keyrings/`. Use these older filenames in the [offline descriptor check](#reproduce-the-signature-checks), separately for each column.
3. Compare each Sources entry with the [trixie inventory](debian-sources.tsv) and its original files. All four paths, sizes and SHA-256 values per source matched, including each signed descriptor.

For `grep`, `sqv` 1.3.0 accepted the descriptor and returned the Bookworm primary fingerprint above. The dated keyring linked it to signing subkey `59563CED63C6FE4F2E37A07D62B410892A1DBA1D`. The cleartext matched. For `file`, the verifier rejected a SHA-1 certification even though the file hashes matched. Neither result establishes current key validity.

For `rtmpdump`, the `20180612T000000Z` request returned a sid InRelease dated 11 June 2018 (SHA-256 `e8a64139a0e3f7894c64e9d0396e596de715c600be5e012ca14744af6bec6614`). The host's archive keyring lacked all three signing keys. Verification stopped at that index.

## What remains to review

- **File selection.** The exact, case-sensitive names in the command define the scan. It does not search source headers, generated files or alternate filenames. In particular, `rules_kotlin` 1.9.6 yielded no matching member. Its root `BUILD.bazel` (SHA-256 `f904ee212af2cdf99d5c910f0c8de22da21ca7c9770c0d54f449b2a6d8d7d82b`) carries an Apache 2.0 header. This observation covers that file alone. Keep the module and registry patches flagged for review.
- **Debian.** The earlier comparison matched all 170 [copyright references](debian.tsv) across 139 paths and 91 distinct byte sequences. Review the [missing gzip reference](#debian-shared-license-files) and the terms for any files selected for redistribution.
- **Other inputs.** The inventories exclude consumer snapshots and generated repository contents. Check source headers, alternative filenames, corresponding sources and the notices required for the components actually shipped. No dependency bytes are included here. An external reproduction and redistribution review remain [open](../../ROADMAP.md#public-independent-verification).
