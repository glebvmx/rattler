// SPDX-License-Identifier: Apache-2.0

// One trusted, isolated Linux workspace, owned exclusively by the operator.
package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	version   = "0.1.0-rc.1"
	base      = "3237c1496bb7566637d2bacf51c67d8c984d4e56"
	tree      = "38d89cfa37bd69625c386158ae068c137b0a6311"
	rc2Tree   = "0910be818f0d294300395cfba2a0c40d577af4f7"
	plusTree  = "2c5a0f9d04ec4736c6e705c6a2e578acd03a5333"
	source    = "sysroot/work/tree"
	output    = source + "/rattle/build/"
	antt      = "a3e5b8964a827af278d92a51187696cc14af0eaa1f309ee659bd1c45540f8469"
	lock      = "fc73453fcb83f51d5066b6ced31e85325e1c9143e88e56f10bc6bbd23f792404"
	bootstrap = "82bbbe8df00de2a233756fd8ff82f5ec02373d0a414b0c2dbfbabb9efe449046"
)

var reviewed string // -ldflags="-X main.reviewed=<independently reviewed profile commit>"

type profile struct {
	version, tree string
	recoverFD     bool
}

// Selecting a version fixes both the expected source tree and its audit prefix.
func selection(args []string) (profile, []string) {
	if len(args) > 0 && args[0] == "-plus" {
		return profile{"0.1.1-rc.1", plusTree, false}, args[1:]
	}
	if len(args) > 0 && (args[0] == "-rc2" || args[0] == "-rc2-fd") {
		return profile{"0.1.0-rc.2", rc2Tree, args[0] == "-rc2-fd"}, args[1:]
	}
	return profile{version, tree, false}, args
}

func (p profile) audit() string {
	if p.recoverFD {
		return "audit/0.1.0-rc.2.fd"
	}
	return "audit/" + p.version
}

// The only eligible predecessor stopped at generate.sh before stage 1.
// Bind all three original records, including the negative verdict.
var failedStage0 = [3]string{
	"c1c8d8bbaaba3e566cc509ec190af69ddd3a91207bf65af48c28091d652e659e",
	"df257d6100741be41d3ae67f0288c5027530bf52568a6d25f9b819705c7defd5",
	"995f2ba869f841a01bff484b90e8a84bd2b4f405f479d23371ab37febde14db9",
}

func checkPredecessor(prefix string, pins [3]string) error {
	for i, suffix := range []string{".start", ".log", ".finish"} {
		if sum, err := digest(prefix + suffix); err != nil || sum != pins[i] {
			return fmt.Errorf("missing or mismatched Stage 0 evidence %s%s", prefix, suffix)
		}
	}
	return nil
}

func (p profile) predecessor() error {
	if !p.recoverFD {
		return nil
	}
	if p.version != "0.1.0-rc.2" || p.tree != rc2Tree {
		return errors.New("unexpected recovery profile")
	}
	return checkPredecessor("audit/0.1.0-rc.2", failedStage0)
}

type inputPin struct{ path, pin string }

var inputs = []inputPin{
	{"/work/retained/antt", antt},
	{"/work/retained/Cargo.lock", lock},
	{"/work/tree/rattle/bootstrap.sh", bootstrap},
	{"/opt/rust/bin/rustc", "7f3a3bcb8d2a2e6c92144ae7fd9ae316977de6d00292019de530e2ccfebeb547"},
	{"/opt/rust/bin/cargo", "0a7af02087e49355522e9bd5a3a48540cfac287eb30fdd4b5fd5a3f81d4a3031"},
	{"/root/.cargo/config.toml", "c996c8b092084399592512ad70ba6a67273330bef10350387db7b5a2329a0358"},
}

// The new stand uses a direct Cargo source replacement under /opt/vendor.
// Keep both earlier profiles pinned to their original configuration.
func (p profile) pins() []inputPin {
	if p.tree != plusTree {
		return inputs
	}
	pins := append([]inputPin(nil), inputs...)
	for i := range pins {
		if pins[i].path == "/root/.cargo/config.toml" {
			pins[i].pin = "fa364e19f269aa735a99c56638f6f893add5e690e159e711949ccdadc1b06ac1"
		}
	}
	return pins
}

const call = "\nbuild_antt ${given:+--config profile.release.lto=false --config profile.release.codegen-units=16}\n"
const reuse = `
test "$#" = 0
test -z "$given"
install -D -m 644 /work/retained/Cargo.lock build/cargo/antt/Cargo.lock
require_same_crates build/cargo/antt/Cargo.lock
install -D /work/retained/antt build/cargo/release/antt
echo '` + lock + `  build/cargo/antt/Cargo.lock' | sha256sum -c --strict -
echo '` + antt + `  build/cargo/release/antt' | sha256sum -c --strict -
`

func adapt(script string) (string, error) {
	if fmt.Sprintf("%x", sha256.Sum256([]byte(script))) != bootstrap || strings.Count(script, call) != 1 {
		return "", errors.New("unexpected bootstrap entry point")
	}
	return strings.Replace(script, call, reuse, 1), nil
}

const namespace = `set -euo pipefail
umask 022
ip link set lo up
mount --make-rprivate /
mount -t proc proc sysroot/proc
for f in null zero random urandom; do mount --bind /dev/$f sysroot/dev/$f; done
for dir in sysroot/work/{tree,retained}; do
  mount --bind "$dir" "$dir"
  if [[ $1 == start && $dir == sysroot/work/tree ]]; then
    mkdir "$dir/rattle/build"
    mount --bind "$dir/rattle/build" "$dir/rattle/build"
  fi
  mount -o remount,bind,ro "$dir" "$dir"
done
exec env -i PATH=/opt/rust/bin:/usr/local/bin:/usr/bin:/bin HOME=/root LC_ALL=C CARGO_NET_OFFLINE=true JOBS=11 /usr/sbin/chroot sysroot /bin/bash -ec "$2" /work/tree/rattle/bootstrap.sh
`

// Stage 0 reads module paths through Bash process substitution. Exercise
// the redirection inside the chroot before consuming a version slot.
const descriptorProbe = `IFS= read -r probe < <(printf '%s\n' rattle) && [[ $probe == rattle ]] || {
  echo 'Bash process substitution failed in the sysroot. Check /dev/fd and procfs.' >&2
  exit 1
}
`

const preflight = `set -euo pipefail
test "$#" = 0
test "$(wc -l </proc/net/route)" = 1
` + descriptorProbe + `test "$(uname -m)" = x86_64
grep -qw avx2 /proc/cpuinfo
awk '$1 == "MemAvailable:" && $2 >= 48000000 && $3 == "kB" { ok=1 } END { exit !ok }' /proc/meminfo
test "$(command -v rustc)" = /opt/rust/bin/rustc
test "$(command -v cargo)" = /opt/rust/bin/cargo
for f in /root/.cargo/config /.cargo/config{,.toml} /work/{,tree/,tree/antt/}.cargo/config{,.toml}; do
  test ! -e "$f" && test ! -L "$f" || exit 1
done
cd /work/tree/rattle
source bootstrap/steps.sh
require_same_crates /work/retained/Cargo.lock
`

func isolated(mode, script string, out io.Writer) error {
	cmd := exec.Command("/usr/bin/nice", "-n", "12", "/usr/bin/unshare", "--user", "--map-root-user", "--mount", "--pid", "--fork", "--net", "--kill-child", "/bin/bash", "-ec", namespace, "boot", mode, script)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

func digest(path string) (string, error) {
	i, err := os.Lstat(path)
	if err != nil || !i.Mode().IsRegular() || i.Size() == 0 {
		return "", fmt.Errorf("missing, empty or non-regular file %q", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

// Do not refresh or write objects in the source checkout. Re-read the pinned
// tree into a fresh index to discard all cached file stats and skip flags.
func staged(root, head, expected string, after bool) error {
	detached, err := os.ReadFile(root + "/.git/HEAD")
	if err != nil || string(detached) != head+"\n" {
		return errors.New("expected detached baseline HEAD")
	}
	index, err := os.ReadFile(root + "/.git/index")
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("/tmp", "boot-inspect-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	objects, err := filepath.Abs(root + "/.git/objects")
	if err != nil {
		return err
	}
	git := func(args ...string) (string, error) {
		flags := []string{"--no-optional-locks", "--no-replace-objects", "-C", root, "-c", "core.fileMode=true", "-c", "core.symlinks=true", "-c", "core.fsmonitor=false", "-c", "core.sparseCheckout=false", "-c", "core.splitIndex=false"}
		cmd := exec.Command("/usr/bin/git", append(flags, args...)...)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ALLOW_PROTOCOL=",
			"GIT_INDEX_FILE=" + tmp + "/index", "GIT_OBJECT_DIRECTORY=" + tmp, "GIT_ALTERNATE_OBJECT_DIRECTORIES=" + objects}
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		return string(out), err
	}
	if err := os.WriteFile(tmp+"/index", index, 0600); err != nil {
		return err
	}
	if id, err := git("rev-parse", "--verify", "HEAD^{commit}"); err != nil || id != head+"\n" {
		return errors.New("missing baseline commit")
	}
	id, err := git("write-tree")
	if err != nil || id != expected+"\n" {
		return fmt.Errorf("expected staged tree %s, got %q (%v)", expected, id, err)
	}
	if err := os.Remove(tmp + "/index"); err != nil {
		return err
	}
	for _, cmd := range [][]string{{"read-tree", expected}, {"update-index", "--really-refresh"}, {"diff-files", "--quiet", "--no-ext-diff", "--no-textconv", "--"}} {
		if _, err := git(cmd...); err != nil {
			return fmt.Errorf("git %s: %w", cmd[0], err)
		}
	}
	want := ""
	if after {
		want = "rattle/build/\x00"
	}
	extras, err := git("ls-files", "--others", "--directory", "-z")
	if err != nil || extras != want {
		return fmt.Errorf("unexpected unstaged entries %q (%v)", extras, err)
	}
	return nil
}

func (p profile) snapshot(after bool) error {
	if err := p.predecessor(); err != nil {
		return err
	}
	for _, input := range p.pins() {
		if got, err := digest("sysroot" + input.path); err != nil || got != input.pin {
			return fmt.Errorf("input mismatch %q", input.path)
		}
	}
	return staged(source, base, p.tree, after)
}
func unreserved(audit string) error {
	for _, suffix := range []string{".start", ".log", ".finish"} {
		if _, err := os.Lstat(audit + suffix); !os.IsNotExist(err) {
			return fmt.Errorf("check existing evidence %s%s", audit, suffix)
		}
	}
	return nil
}

func (p profile) fresh() error {
	for _, dir := range []string{"audit", "sysroot", "sysroot/proc", "sysroot/dev", "sysroot/work", source, source + "/.git", "sysroot/work/retained", "sysroot/opt", "sysroot/opt/rust", "sysroot/opt/rust/bin", "sysroot/root", "sysroot/root/.cargo"} {
		if i, err := os.Lstat(dir); err != nil || !i.IsDir() {
			return fmt.Errorf("expected plain directory %q", dir)
		}
	}
	if err := unreserved(p.audit()); err != nil {
		return err
	}
	if p.tree == rc2Tree && !p.recoverFD {
		if err := unreserved(p.audit() + ".fd"); err != nil {
			return err
		}
	}
	for _, device := range []string{"null", "zero", "random", "urandom"} {
		if i, err := os.Lstat("sysroot/dev/" + device); err != nil || !i.Mode().IsRegular() {
			return fmt.Errorf("expected regular mount point %q", device)
		}
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs(source, &disk); err != nil {
		return err
	}
	if disk.Bavail*uint64(disk.Bsize) < 30<<30 {
		return errors.New("need 30 GiB free")
	}
	return p.snapshot(false)
}

func record(path, text string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, w := io.WriteString(f, text)
	if err := errors.Join(w, f.Sync(), f.Close()); err != nil {
		return err
	}
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

func artifacts() (string, error) {
	var log strings.Builder
	var compiler string
	for _, path := range []string{"stage4/rattle", "stage5/rattle", "rattle", "cargo/release/antt", "cargo/antt/Cargo.lock"} {
		sum, err := digest(output + path)
		if err != nil {
			return log.String(), err
		}
		fmt.Fprintf(&log, "%s  %s\n", sum, path)
		if compiler == "" {
			compiler = sum
		}
		want := compiler
		switch path {
		case "cargo/release/antt":
			want = antt
		case "cargo/antt/Cargo.lock":
			want = lock
		}
		if sum != want {
			return log.String(), fmt.Errorf("output mismatch %q", path)
		}
	}
	cmd := exec.Command("/usr/bin/diff", "--recursive", "--brief", "--no-dereference", output+"stage4", output+"stage5")
	cmd.Env = []string{"LC_ALL=C"}
	if err := cmd.Run(); err != nil {
		return log.String(), fmt.Errorf("compare stage4 and stage5: %w", err)
	}
	return log.String() + "stages_4_5_equal=true\n", nil
}

func (p profile) start(script, identity string) error {
	if err := p.predecessor(); err != nil {
		return err
	}
	t := time.Now()
	audit := p.audit()
	if err := record(audit+".start", "started="+t.UTC().Format(time.RFC3339Nano)+"\n"+identity); err != nil {
		return err
	}
	log, err := os.OpenFile(audit+".log", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	runErr := isolated("start", script, log)
	exit := 0
	if runErr != nil {
		exit = -1
		if e, ok := runErr.(*exec.ExitError); ok {
			exit = e.ExitCode()
		}
	}
	closed := errors.Join(log.Sync(), log.Close())
	sum, hashed := digest(audit + ".log")
	results, checked := artifacts()
	err = errors.Join(runErr, closed, hashed, checked, p.snapshot(true))
	finish := fmt.Sprintf("finished=%s\nduration=%s\nexit=%d\nlog_sha256=%s\n%schecks_passed=%t\nerror=%v\n",
		time.Now().UTC().Format(time.RFC3339Nano), time.Since(t), exit, sum, results, err == nil, err)
	return errors.Join(err, record(audit+".finish", finish))
}

func valid(args []string, revision string) bool {
	return len(args) == 2 && (args[0] == "inspect" || args[0] == "start") &&
		args[1] == revision && len(revision) == 40 && strings.Trim(revision, "0123456789abcdef") == "" &&
		revision != strings.Repeat("0", 40) && revision != base && revision != tree && revision != rc2Tree && revision != plusTree
}

func run(args []string) error {
	p, args := selection(args)
	if !valid(args, reviewed) {
		return errors.New("usage: boot [-rc2|-rc2-fd|-plus] inspect|start REVIEWED_COMMIT")
	}
	if err := p.fresh(); err != nil {
		return err
	}
	buf, err := os.ReadFile(source + "/rattle/bootstrap.sh")
	if err != nil {
		return err
	}
	script, err := adapt(string(buf))
	if err != nil {
		return err
	}
	if err := isolated("inspect", preflight, os.Stderr); err != nil {
		return fmt.Errorf("preflight: %w", err)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	driver, err := digest(exe)
	if err != nil {
		return err
	}
	identity := fmt.Sprintf("version=%s\nreviewed=%s\nhead=%s\ntree=%s\nsupervisor_sha256=%s\nscript_sha256=%x\n", p.version, reviewed, base, p.tree, driver, sha256.Sum256([]byte(script)))
	if p.recoverFD {
		identity += fmt.Sprintf("recovery=stage0-fd\nprior_start_sha256=%s\nprior_log_sha256=%s\nprior_finish_sha256=%s\n", failedStage0[0], failedStage0[1], failedStage0[2])
	}
	for _, input := range p.pins() {
		identity += input.pin + "  " + input.path + "\n"
	}
	fmt.Print(identity)
	if args[0] == "inspect" {
		return nil
	}
	return p.start(script, identity)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
