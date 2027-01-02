// SPDX-License-Identifier: Apache-2.0

// Run only from a trusted, prepared, disposable Linux workspace.
// Never execute pull request code on the stand.
package main

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const sha = "3237c1496bb7566637d2bacf51c67d8c984d4e56"

//go:embed compiler.sha256
var manifest string

const qa = "qa"
const replay = "replay"
const bazel = "7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c"
const ns = `set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
ip link set lo up
mount --make-rprivate /
mount -t proc proc sysroot/proc
for f in null zero random urandom; do mount --bind /dev/$f sysroot/dev/$f; done
if test "$1" = independent; then
 mkdir -p sysroot/work/bazel
 mount --bind ../qa/sysroot/work/bazel sysroot/work/bazel
 mount -o remount,bind,ro sysroot/work/bazel
fi
exec env -i PATH=/opt/rust/bin:/usr/local/bin:/usr/bin:/bin HOME=/root LC_ALL=C CARGO_NET_OFFLINE=true JOBS=10 /usr/sbin/chroot sysroot /bin/bash -ec "$2"
`
const pre = `set -euo pipefail
umask 022
cd /work/tree
test "$(wc -l </proc/net/route)" = 1
test "$(git rev-parse HEAD)" = ` + sha + `
git diff --exit-code HEAD --
others=$(git ls-files --others --exclude-standard)
test -z "$others"
cd rattle
test ! -e user.bazelrc
test ! -e build/checked
test ! -e /root/.bazelrc
date -u +%FT%TZ
sha256sum build/rattle
`
const bz = "/usr/bin/bazel --batch --nosystem_rc --nohome_rc --host_jvm_args=-Xmx4800m --host_jvm_args=-XX:ActiveProcessorCount=8 --output_user_root=/work/bazel "
const opts = " --repository_cache=/opt/bazel-cache --repository_disable_download --lockfile_mode=error --jobs=8 --define checked=off "
const full = bz + "test" + opts + "//..."
const proofs = bz + "test" + opts + "//compiler:proved //compiler:verdicts"
const verified = bz + "build" + opts + "//compiler/cli/verified"
const backend = `test -x build/cargo/release/antt
sha256sum build/cargo/release/antt bootstrap/recheck/claims/verified.antt
export BIN="$1"
bootstrap/recheck/caches.sh compiler/cli/verified > /work/cache-list
mapfile -t caches </work/cache-list
test "${#caches[@]}" -gt 1
test -d "${caches[-1]}"
echo "KERNEL=both, ${#caches[@]} cache directories"
export KERNEL=both WORK=/work/recheck RUN_UNDER=
export LISTING="$PWD/build/listing" MIR="$PWD/build/verified.mir"
bootstrap/recheck/recheck.sh verified build/verified "${caches[@]}"
test -s build/verified
sha256sum build/verified build/listing build/verified.mir
grep -E '^-- it rests on .*; axioms: none$' /work/recheck/final.listing
`

func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func file(path string) *os.File {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	must(e)
	return f
}
func write(path, v string) {
	f := file(path)
	_, e := fmt.Fprintln(f, time.Now().UTC().Format(time.RFC3339), v)
	must(e)
	must(f.Sync())
	must(f.Close())
}
func hash(path string) string {
	i, e := os.Lstat(path)
	must(e)
	if !i.Mode().IsRegular() || i.Size() == 0 {
		log.Fatal("not a regular artifact: ", path)
	}
	f, e := os.Open(path)
	must(e)
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	must(e)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func step(label, where, command string) bool {
	log.Println("starting", label)
	var disk syscall.Statfs_t
	must(syscall.Statfs(where, &disk))
	if disk.Bavail*uint64(disk.Bsize) < 45<<30 {
		log.Fatal("insufficient space")
	}
	f := file("results/" + label + ".log")
	defer f.Close()
	mode := "isolated"
	if label == "both" {
		mode = "independent"
	}
	cmd := exec.Command("/usr/bin/nice", "-n", "12", "/usr/bin/unshare", "--user", "--map-root-user", "--mount", "--pid", "--fork", "--net", "--kill-child", "/bin/bash", "-ec", ns, "test", mode, pre+command)
	cmd.Dir = where
	cmd.Stdout = f
	cmd.Stderr = f
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	t := time.Now()
	write("results/"+label+".start", command)
	err := cmd.Run()
	must(f.Sync())
	result := fmt.Sprintf("duration=%s error=%v", time.Since(t), err)
	write("results/"+label+".finish", result)
	log.Println(label, result)
	return err == nil
}
func pins(data string) (string, string, error) {
	lines := strings.Split(strings.TrimSuffix(data, "\n"), "\n")
	if len(lines) != 2 {
		return "", "", fmt.Errorf("expected compiler and AnTT pins")
	}
	var digests [2]string
	for i, path := range []string{"rattle/build/rattle", "rattle/build/cargo/release/antt"} {
		digest, name, _ := strings.Cut(lines[i], "  ")
		if name != path || len(digest) != 64 || strings.Trim(digest, "0123456789abcdef") != "" {
			return "", "", fmt.Errorf("invalid pin for %s", path)
		}
		digests[i] = digest
	}
	if digests[0] == digests[1] {
		return "", "", fmt.Errorf("duplicate pin")
	}
	return digests[0], digests[1], nil
}

func check(path, want string) {
	if hash(path) != want {
		log.Fatal("digest mismatch: ", path)
	}
}

const tree = "/sysroot/work/tree/rattle/"

// Only trusted, quiescent directories on the workspace filesystem are supported.
// Reject aliases, nested mounts and even a single shared hard-linked input.
func separate(base, mounts string) error {
	type key struct{ device, inode uint64 }
	links := make(map[key]bool)
	decode := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for _, side := range []string{qa, replay} {
		dir := filepath.Join(base, side)
		for _, line := range strings.Split(strings.TrimSpace(mounts), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 6 {
				return fmt.Errorf("invalid mount table")
			}
			path := decode.Replace(fields[4])
			if path == dir || strings.HasPrefix(path, dir+"/") {
				return fmt.Errorf("unexpected mount under %s", side)
			}
		}
		for _, sub := range []string{"", "sysroot", "sysroot/work", "sysroot/work/tree", "sysroot/work/tree/rattle", "sysroot/work/tree/rattle/build"} {
			info, err := os.Lstat(filepath.Join(dir, sub))
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fmt.Errorf("expected real directory %s/%s", side, sub)
			}
		}
		err := filepath.WalkDir(filepath.Join(dir, "sysroot"), func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			st := info.Sys().(*syscall.Stat_t)
			if st.Nlink > 1 {
				id := key{st.Dev, st.Ino}
				if side == qa {
					links[id] = true
				} else if links[id] {
					return fmt.Errorf("shared inode at %s", path)
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.LUTC)
	if len(os.Args) != 2 || (os.Args[1] != "verify" && os.Args[1] != "inspect") {
		log.Fatal("usage: stand inspect|verify")
	}
	compiler, antt, err := pins(manifest)
	must(err)
	base, err := os.Readlink("/proc/self/cwd")
	must(err)
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	must(err)
	must(separate(base, string(mounts)))
	for _, root := range []string{qa, replay} {
		check(root+tree+"build/rattle", compiler)
	}
	check(replay+tree+"build/cargo/release/antt", antt)
	check(qa+"/sysroot/usr/bin/bazel", bazel)
	log.Printf("source=%s compiler=%s antt=%s bazel=%s", sha, compiler, antt, bazel)
	if os.Args[1] == "inspect" {
		return
	}
	if _, err := os.Lstat(qa + "/sysroot/work/bazel"); !os.IsNotExist(err) {
		log.Fatal("need a fresh Bazel output root")
	}
	// Reserve this workspace before any tests. Never resume an ambiguous run.
	must(os.Mkdir("results", 0700))
	write("results/inputs", sha+" "+compiler+" "+antt+" "+bazel)
	good := true
	for _, job := range []struct{ name, command string }{{"upstream", full}, {"proofs", proofs}, {"verified", verified}} {
		ok := step(job.name, qa, job.command)
		check(qa+tree+"build/rattle", compiler)
		if !ok {
			good = false
			if job.name == "verified" {
				log.Fatal("no verified target for recheck")
			}
		}
	}
	bin, err := os.Readlink(qa + tree + "bazel-bin")
	must(err)
	if !strings.HasPrefix(bin, "/work/bazel/") || filepath.Clean(bin) != bin || strings.ContainsAny(bin, "'\n") {
		log.Fatal("unexpected bin path")
	}
	check(qa+"/sysroot"+bin+"/rattle", compiler)
	for _, job := range []struct{ name, command string }{
		{"listing", "bootstrap/recheck/listing.sh build/listing"},
		{"mir", "RUN_UNDER= bootstrap/recheck/mir.sh build/listing compiler/cli/verified > build/verified.mir\ntest -s build/verified.mir"},
		{"both", "set -- '" + bin + "'\n" + backend},
	} {
		check(replay+tree+"build/cargo/release/antt", antt)
		if !step(job.name, replay, job.command) {
			log.Fatal(job.name, " failed")
		}
	}
	check(replay+tree+"build/cargo/release/antt", antt)
	check(replay+tree+"build/rattle", compiler)
	if !good {
		log.Fatal("incomplete verification")
	}
	write("results/summary", "all commands completed, independent log review required")
}
