// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPins(t *testing.T) {
	compiler, antt, err := pins(manifest)
	if err != nil || compiler == antt {
		t.Fatalf("invalid compiler manifest: %v", err)
	}
	for _, bad := range []string{
		"", manifest + "extra\n", manifest[1:], strings.ReplaceAll(manifest, compiler, strings.Repeat("x", 64)),
		strings.ReplaceAll(manifest, "rattle/build", "../build"), strings.ReplaceAll(manifest, antt, compiler),
	} {
		if _, _, err := pins(bad); err == nil {
			t.Fatal("accepted malformed manifest", bad)
		}
	}
}

func TestCommands(t *testing.T) {
	for _, script := range []string{ns, pre + full, pre + proofs, pre + verified, pre + backend} {
		if out, err := exec.Command("bash", "-n", "-c", script).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if strings.Contains(script, "bootstrap.sh") {
			t.Fatal("stand CI cannot bootstrap")
		}
	}
	for _, cmd := range []string{full, proofs, verified} {
		if !strings.HasPrefix(cmd, "/usr/bin/bazel ") {
			t.Fatal("unpinned Bazel path")
		}
		for _, flag := range []string{"--nosystem_rc", "--nohome_rc", "--define checked=off", "--repository_disable_download", "--lockfile_mode=error"} {
			if !strings.Contains(cmd, flag) {
				t.Fatalf("%s missing %s", cmd, flag)
			}
		}
	}
	if !strings.Contains(backend, "KERNEL=both") || !strings.Contains(backend, "axioms: none") {
		t.Fatal("backend proof check missing")
	}
}

func TestSeparate(t *testing.T) {
	base := t.TempDir()
	const root = "1 0 0:1 / / rw - tmpfs tmpfs rw"
	for _, name := range []string{qa, replay} {
		if err := os.MkdirAll(filepath.Join(base, name, tree, "build"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := separate(base, root); err != nil {
		t.Fatal(err)
	}
	if err := separate(base, root+"\n2 1 0:1 / "+base+"/qa/sysroot/work rw - tmpfs tmpfs rw"); err == nil {
		t.Fatal("accepted nested mount")
	}
	f := filepath.Join(base, qa, "sysroot", "file")
	if err := os.WriteFile(f, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(f, filepath.Join(base, replay, "sysroot", "file")); err != nil {
		t.Fatal(err)
	}
	if err := separate(base, root); err == nil {
		t.Fatal("accepted shared file")
	}
	if err := os.Rename(filepath.Join(base, replay), filepath.Join(base, "unused")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(qa, filepath.Join(base, replay)); err != nil {
		t.Fatal(err)
	}
	if err := separate(base, root); err == nil {
		t.Fatal("accepted symlinked replay root")
	}
}
