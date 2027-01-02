# Control A measurements

The [raw samples](samples.csv) measure complete processes on Linux amd64, Debian 13, kernel 6.12.122, AMD Ryzen 9 5900X, Go 1.27.5. The runner used one logical CPU with its network namespace disconnected. The host was shared. The measurements started at 2026-12-29T21:53:58Z. Each of three warmups and ten measured rounds ran LZ4 first and ACL second. No samples were dropped.

| Work per sample | Median ms | Min–max ms | Highest child ru_maxrss in KiB |
|---|---:|---:|---:|
| Decode one 4 MiB output file | 2.9079985 | 2.742398–4.595834 | 23656 |
| Run 100 pairs of ACL programs | 31.744369 | 30.730217–31.958316 | 23656 |

Elapsed time includes process startup, scheduling, exit and file I/O. The LZ4 output comparison runs after the timer. The ACL measurement includes 200 process launches. These numbers cannot establish decoder throughput or classifier latency. The CSV reports Linux child high-water marks, including memory inherited before exec. The peaks for both workloads track the growing parent process and cannot establish the memory footprint of either algorithm. No claim about speed changes follows from this single series.

## Inputs and replay

Use the [pinned consumer revisions](../../VERIFICATION.md#compatibility) and [control A](../../ci/stand/compiler.sha256). The original LZ4 pin is recorded in `check2.log` under the [LZ4 manifest](../../ci/stand/lz4.sha256). ACL pins are the verdict hashes in `.work/proofs.sha256` under the [ACL manifest](../../ci/stand/acl.sha256). Before measurement both consumers' Bazel compiler copies matched A and each program matched its verdict. Use an isolated, trusted directory containing only the retained programs. Stop if the files are unavailable. Never rebuild a release for these measurements.

| File | Bytes | SHA-256 |
|---|---:|---|
| decompress | 171568 | `e720b0151e94b7dfbc74e22863d9d36eea03c4ff6f30313722672e6bf45568cb` |
| check_acl | 87856 | `f329461fd52d140a44aca18152710fb49801acda52611e20a23e7c01250ed7fd` |
| wire_probe | 91864 | `c6a32172d1d1c85b5f9d0fc9d08fb8009373056dacd6ef27618e9d90045d6ad2` |

Run from this directory with `BIN_DIR` set to the absolute program directory and `TMPDIR` set to an empty local, executable scratch directory. Select an available logical CPU and record it if 14 is unavailable. Keep the generated CSV only after exit zero and all 13 rows.

```sh
export GOWORK=off GOENV=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
unshare -Urn -- taskset -c 14 go run main.go "$BIN_DIR" > "$TMPDIR/replay.csv"
```

The generated block contains a single literal, a distance-one match and five trailing literals. SHA-256 of the compressed input is `c56ebc66808ce2e69fd05eef4b4d77e5690148ef21d3a2894dd1473c3b3a2358`. Output is 4,194,304 copies of byte 0x52, SHA-256 `342928e7f6607489ad263aa27da11204fabc837f9a545cdf2cf7c3679ae900ef`. The ACL fixtures are embedded. The expected exit codes are 0 for check_acl and 70 for wire_probe.

## Preserved compiler and proof runs

Use the [original bootstrap timings, peak memory and build inputs](../../ci/stand/README.md#offline-controls). In the one recorded verification run, the ordinary suite took 1 h 25 min 13.386 s, the proof and verdict suite 27 min 16.220 s and the verified CLI backend check with both kernels 42 min 4.326 s. Their [finish records](../../ci/stand/upstream.sha256) pin these observations. They include tool overhead. No repeated timings or separate peak RSS were recorded for these three jobs.

Control A and B each measured 111,865,824 bytes and compared equal. The historical package executable (`f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0`) measured 111,869,920 bytes. Read-only ELF inspection found the following differences.

- The historical .rodata section is 384 bytes longer. Nineteen embedded Cargo source paths have the same sorted suffixes but use a registry prefix in the package and a vendored prefix in A. Replacing those prefixes in memory does not make .rodata identical.
- Both .text sections have 43,844,437 bytes. Comparing at section-relative offsets gives 89,093 unequal bytes. The two executable load segments also differ, by 89,095 and 346 bytes over their respective shared lengths. The .strtab contents match.
- The smaller section shifts the start of .text by 384 bytes. The two files have a 4,096-byte size difference. The observations are consistent with layout and path changes. They do not isolate every cause or prove semantic equivalence.

To repeat the section comparison on copies verified by SHA-256, inspect `readelf -W -S` and `readelf -W -l` independently for each file. Extract sections with `objcopy --dump-section .text=OUTPUT INPUT DISCARD` using distinct disposable output paths. Count unequal offsets with `cmp -l` on the two equally sized sections. Do not edit either control. The retained segment report has SHA-256 `071ef1e92ecbfcac9dcbc79b07a67324bf9a169445325c0866d03904bcfa244f`.
