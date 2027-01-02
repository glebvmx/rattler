// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvocation(t *testing.T) {
	rev := strings.Repeat("1", 40)
	for _, mode := range []string{"inspect", "start"} {
		first, original := selection([]string{mode, rev})
		second, next := selection([]string{"-rc2", mode, rev})
		plus, args := selection([]string{"-plus", mode, rev})
		if !valid(args, rev) || plus.tree != plusTree || plus.audit() != "audit/0.1.1-rc.1" || plus.recoverFD {
			t.Fatal("diagnostic candidate", mode)
		}
		if plus.pins()[5].pin != "fa364e19f269aa735a99c56638f6f893add5e690e159e711949ccdadc1b06ac1" ||
			second.pins()[5].pin != "c996c8b092084399592512ad70ba6a67273330bef10350387db7b5a2329a0358" {
			t.Fatal("wrong Cargo configuration pin")
		}
		for i := 0; i < 5; i++ {
			if plus.pins()[i] != second.pins()[i] {
				t.Fatal("unexpected change in retained inputs", i)
			}
		}
		if !valid(original, rev) || first.tree != tree || first.audit() != "audit/0.1.0-rc.1" {
			t.Fatal("RC1", mode)
		}
		if !valid(next, rev) || second.tree != rc2Tree || second.tree == tree || second.audit() != "audit/0.1.0-rc.2" {
			t.Fatal("RC2", mode)
		}
		recovery, rest := selection([]string{"-rc2-fd", mode, rev})
		if !valid(rest, rev) || !recovery.recoverFD || recovery.version != second.version ||
			recovery.tree != second.tree || recovery.audit() != second.audit()+".fd" {
			t.Fatal("Stage 0 recovery", mode)
		}
	}
	for _, args := range [][]string{nil, {"inspect"}, {"resume", rev}, {"start", base}, {"start", rev, "given"},
		{"-rc2", "-rc2-fd", "start", rev}, {"-rc2-fd", "-rc2-fd", "start", rev}, {"-rc2-fd", "start", rev, "slot"},
		{"-rc2"}, {"-rc2", "resume", rev}, {"-rc2", "-rc2", "start", rev}, {"-other", "start", rev}} {
		if _, parts := selection(args); valid(parts, rev) {
			t.Fatalf("accepted %q", args)
		}
	}
	for _, bad := range []string{"", base, tree, rc2Tree, plusTree, rev[:39], strings.Repeat("0", 40), strings.Repeat("z", 40)} {
		if valid([]string{"start", bad}, bad) {
			t.Fatalf("accepted revision %q", bad)
		}
	}
}

func TestStage0Recovery(t *testing.T) {
	prefix := filepath.Join(t.TempDir(), "0.1.0-rc.2")
	var pins [3]string
	suffixes := []string{".start", ".log", ".finish"}
	for i, suffix := range suffixes {
		pins[i] = fmt.Sprintf("%x", sha256.Sum256([]byte(suffix)))
		if err := record(prefix+suffix, suffix); err != nil {
			t.Fatal(err)
		}
	}
	if checkPredecessor(prefix, failedStage0) == nil || unreserved(prefix) == nil {
		t.Fatal("unrelated failure or occupied slot accepted")
	}
	for _, suffix := range suffixes {
		file := prefix + suffix
		for _, data := range []string{"changed", ""} {
			if err := os.WriteFile(file, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			if checkPredecessor(prefix, pins) == nil {
				t.Fatal("bad evidence", suffix)
			}
		}
		if err := os.Remove(file); err != nil || checkPredecessor(prefix, pins) == nil {
			t.Fatal("missing", suffix, err)
		}
		if err := record(file+".copy", suffix); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(file+".copy", file); err != nil || checkPredecessor(prefix, pins) == nil {
			t.Fatal("link", suffix, err)
		}
		if err := os.Rename(file+".copy", file); err != nil || checkPredecessor(prefix, pins) != nil {
			t.Fatal("restored fixture", suffix, err)
		}
		recovery := prefix + ".fd"
		if err := unreserved(recovery); err != nil {
			t.Fatal(err)
		}
		if err := record(recovery+suffix, "used"); err != nil || unreserved(recovery) == nil {
			t.Fatal("partial recovery record", suffix, err)
		}
		if err := os.Remove(recovery + suffix); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEntryPoint(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		path := filepath.Join(dir, "rattle/bootstrap.sh")
		if _, err := os.Stat(path); err == nil {
			break
		}
		if dir == filepath.Dir(dir) {
			t.Fatal("test from a full checkout")
		}
		dir = filepath.Dir(dir)
	}
	buf, err := os.ReadFile(filepath.Join(dir, "rattle/bootstrap.sh"))
	if err != nil {
		t.Fatal(err)
	}
	original := string(buf)
	script, err := adapt(original)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(script, reuse) != 1 || strings.Replace(script, reuse, call, 1) != original ||
		strings.Contains(script, "build_antt ") || !strings.Contains(script, "require_same_crates build/cargo/antt/Cargo.lock") ||
		!strings.Contains(script, "diff --recursive --brief build/stage4 build/stage5") {
		t.Fatal("unexpected bootstrap adaptation")
	}
	if _, err := adapt(original + "\n"); err == nil {
		t.Fatal("accepted modified bootstrap")
	}
	for _, s := range []string{namespace, preflight, script} {
		cmd := exec.Command("/bin/bash", "-n", "-c", s)
		cmd.Env = []string{"LC_ALL=C"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
}

func TestDescriptorProbe(t *testing.T) {
	if strings.Count(preflight, descriptorProbe) != 1 {
		t.Fatal("missing descriptor preflight")
	}
	check := func(script string) error {
		cmd := exec.Command("/bin/bash", "-euc", script)
		cmd.Env = []string{"LC_ALL=C"}
		return cmd.Run()
	}
	if err := check(descriptorProbe); err != nil {
		t.Fatal(err)
	}
	// Simulate a broken input redirect without touching the host's /dev.
	broken := strings.Replace(descriptorProbe, "< <(printf '%s\\n' rattle)", "< /dev/null/missing", 1)
	if err := check(broken); err == nil {
		t.Fatal("accepted failed input redirection")
	}
}

func TestReservation(t *testing.T) {
	file := filepath.Join(t.TempDir(), version+".start")
	result := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { result <- record(file, "once\n") }()
	}
	a, b := <-result, <-result
	if !(a == nil && errors.Is(b, os.ErrExist) || b == nil && errors.Is(a, os.ErrExist)) {
		t.Fatalf("reservations: %v, %v", a, b)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "once\n" {
		t.Fatal("bad guard")
	}
}

func TestStaged(t *testing.T) {
	root := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = root
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
			"GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
			"GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "--object-format=sha1")
	if err := os.Mkdir(root+"/rattle", 0755); err != nil {
		t.Fatal(err)
	}
	write("rattle/.gitignore", "/build\n/ignored\n")
	write("rattle/input", "initial")
	git("add", "rattle")
	parent := git("write-tree")
	head := git("commit-tree", parent, "-m", "fixture")
	git("checkout", "-q", "--detach", head)
	write("rattle/input", "candidate")
	git("add", "rattle")
	id := git("write-tree")
	index, err := os.ReadFile(root + "/.git/index")
	if err != nil {
		t.Fatal(err)
	}
	if err := staged(root, head, id, false); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(root + "/.git/index"); err != nil || !bytes.Equal(got, index) {
		t.Fatal("inspection changed the real index")
	}
	if err := staged(root, head, parent, false); err == nil {
		t.Fatal("accepted wrong staged tree")
	}
	git("update-index", "--assume-unchanged", "rattle/input")
	write("rattle/input", "tampering")
	if err := staged(root, head, id, false); err == nil {
		t.Fatal("accepted hidden edit")
	}
	write("rattle/input", "candidate")
	write("rattle/ignored", "stale")
	if err := staged(root, head, id, false); err == nil {
		t.Fatal("accepted ignored file")
	}
	if err := os.Remove(root + "/rattle/ignored"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root+"/rattle/build", 0755); err != nil {
		t.Fatal(err)
	}
	if err := staged(root, head, id, false); err == nil {
		t.Fatal("accepted preexisting output")
	}
	write("rattle/build/result", "out")
	if err := staged(root, head, id, true); err != nil {
		t.Fatal(err)
	}
	write("rattle/extra", "unexpected")
	if err := staged(root, head, id, true); err == nil {
		t.Fatal("accepted extra output")
	}
}
