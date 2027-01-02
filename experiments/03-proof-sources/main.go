// SPDX-License-Identifier: Apache-2.0

// Compare a copied, single-theorem directory with a separately pinned snapshot.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func snapshot(root string) ([]byte, error) {
	if root == "" || root != filepath.Clean(root) {
		return nil, fmt.Errorf("expected a clean directory path")
	}
	var manifest bytes.Buffer
	var sources, proofs int
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if path == root || !info.Mode().IsRegular() {
			return fmt.Errorf("expected a directory of regular files, found %q", path)
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if strings.ContainsAny(name, "\\\r\n") {
			return fmt.Errorf("unsupported manifest path %q", name)
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		h := sha256.New()
		n, readErr := io.Copy(h, f)
		closeErr := f.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		if n != info.Size() {
			return fmt.Errorf("size changed while reading %q", name)
		}
		switch filepath.Ext(name) {
		case ".rt", ".rs":
			if n > 0 {
				sources++
			}
		case ".theorem":
			if n == 0 {
				return fmt.Errorf("empty theorem %q", name)
			}
			proofs++
		}
		fmt.Fprintf(&manifest, "%x  %s\n", h.Sum(nil), name)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if proofs != 1 || sources == 0 {
		return nil, fmt.Errorf("need exactly one theorem and at least one nonempty Rattle source")
	}
	return manifest.Bytes(), nil
}

func checked(root, pin string) ([]byte, error) {
	b, err := snapshot(root)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
		return nil, fmt.Errorf("proof or sources differ from the trusted snapshot")
	}
	return b, nil
}

// Support the tracked single-program layout of tests/prover/recorded.sh.
// No free-form options, mounts, extra axioms or output paths are accepted.
func verdictArgs(root, pin, compiler string) ([]string, error) {
	b, err := checked(root, pin)
	if err != nil {
		return nil, err
	}
	files := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		sum, name, _ := strings.Cut(line, "  ")
		files[name] = sum
	}
	if compiler == "" || files["rattle"] != compiler {
		return nil, fmt.Errorf("compiler differs from the reviewed executable")
	}
	for _, name := range []string{"app.rt", "app.theorem", "core.logic/libraries", "logic.hashes"} {
		if files[name] == "" || files[name] == fmt.Sprintf("%x", sha256.Sum256(nil)) {
			return nil, fmt.Errorf("missing or empty input %s", name)
		}
	}
	hashes, err := os.ReadFile(filepath.Join(root, "logic.hashes"))
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(hashes)) != files["logic.hashes"] {
		return nil, fmt.Errorf("logic list changed during inspection")
	}
	args := []string{"verdict", "--crate-name", "app", "--library-crates", "core",
		"--threads", "2", "--mir", "--output", "result/app.mir",
		"--checked-logic", "core.logic", "--logic-hashes", "logic.hashes"}
	name := regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	seen := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSuffix(string(hashes), "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !name.MatchString(fields[0]) || seen[fields[0]] {
			return nil, fmt.Errorf("invalid or duplicate logic library")
		}
		seen[fields[0]] = true
		dir := "logic/" + fields[0]
		for _, module := range fields[2:] {
			if !fs.ValidPath(module) || !strings.HasSuffix(module, ".antt") || files[dir+"/"+module] == "" {
				return nil, fmt.Errorf("missing or invalid module %s/%s", dir, module)
			}
		}
		args = append(args, "--logic", fields[0]+"="+dir)
	}
	return append(args, "app.theorem"), nil
}

// A read-only bind of the caller's directory would still admit writes from
// the host. Copy onto a private tmpfs and verify that copy after sealing it.
// Only the fresh, initially empty result mount is writable at verdict time.
const isolate = `set -euo pipefail
umask 077
tool=$1 source=$2 root=$3 pin=$4
shift 4
mount --make-rprivate /
mount -t tmpfs -o mode=0700,nodev,nosuid tmpfs "$root"
cp -RP -- "$source/." "$root"
mkdir "$root/result" "$root/proc"
mount -t tmpfs -o mode=0700,nodev,nosuid,noexec tmpfs "$root/result"
mount -o remount,bind,ro,nodev,nosuid "$root" "$root"
if touch "$root/.write-probe" 2>/dev/null; then
    echo "verdict inputs are writable" >&2
    exit 1
fi
"$tool" check "$root" "$pin"
# AnTT reads its build ID from /proc/self/exe. Give only the verdict a
# fresh PID namespace and its own procfs, after checking the sealed tree.
unshare --mount --pid --fork --kill-child /bin/bash -ec '
    root=$1
    shift
    mount -t proc -o ro,nodev,nosuid,noexec,subset=pid proc "$root/proc"
    exec chroot "$root" /rattle "$@"
' verdict "$root" "$@"
test -f "$root/result/app.mir"
test -s "$root/result/app.mir"
test ! -L "$root/result/app.mir"
test ! -e "$root/result/app.mir.axioms"
test ! -L "$root/result/app.mir.axioms"
`

func verdict(root, pin, compiler string, out io.Writer) error {
	args, err := verdictArgs(root, pin, compiler)
	if err != nil {
		return err
	}
	tool, err := os.Executable()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(root) || root == "/" {
		return fmt.Errorf("expected an absolute snapshot path below the filesystem root")
	}
	dir, err := os.MkdirTemp("/tmp", "rattle-verdict-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)
	if strings.HasPrefix(dir, root+"/") {
		return fmt.Errorf("the temporary directory must be outside the snapshot")
	}
	ns := []string{"--user", "--map-root-user", "--mount", "--net", "--pid",
		"--fork", "--kill-child", "/bin/bash", "-ec", isolate, "proof-sources", tool, root, dir, pin}
	cmd := exec.Command("/usr/bin/unshare", append(ns, args...)...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	cmd.Stdout, cmd.Stderr = out, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("isolated verdict did not pass: %w", err)
	}
	return nil
}

func run(args []string, out io.Writer) error {
	switch {
	case len(args) == 2 && args[0] == "snapshot":
		b, err := snapshot(args[1])
		if err != nil {
			return err
		}
		_, err = out.Write(b)
		return err
	case len(args) == 3 && args[0] == "check":
		_, err := checked(args[1], args[2])
		return err
	case len(args) == 4 && args[0] == "verdict":
		return verdict(args[1], args[2], args[3], out)
	default:
		return fmt.Errorf("usage: proof-sources snapshot DIR | proof-sources check DIR MANIFEST_SHA256 | proof-sources verdict DIR MANIFEST_SHA256 COMPILER_SHA256")
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
