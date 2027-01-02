// SPDX-License-Identifier: Apache-2.0
package caches

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture(t *testing.T, patch bool) (string, string) {
	t.Helper()
	d := t.TempDir()
	for _, name := range []string{"bootstrap/steps.sh", "bootstrap/recheck/caches.sh", "bazel/rust.bzl"} {
		src, err := os.ReadFile("../../rattle/" + name)
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(d, "rattle", name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, src, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if patch {
		path, err := filepath.Abs("candidate.patch")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("git", "apply", path)
		cmd.Dir = d
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v", out, err)
		}
	}
	root := filepath.Join(d, "rattle")
	lib, err := filepath.Abs("../../rattle/library")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(lib, filepath.Join(root, "library")); err != nil {
		t.Fatal(err)
	}
	return root, filepath.Join(root, "bazel-bin")
}

func dirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
}

func caches(root, bin, crate string) ([]string, error) {
	cmd := exec.Command("bash", "bootstrap/recheck/caches.sh", "library/"+crate)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "BIN="+bin)
	out, err := cmd.Output()
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n"), err
}

func TestCaches(t *testing.T) {
	for _, candidate := range []bool{false, true} {
		root, bin := fixture(t, candidate)
		checked := bin + "/bazel/checked_linux_logic"
		logic := bin + "/compiler/checked_logic"
		dirs(t, checked)
		got, err := caches(root, bin, "core")
		if candidate != (err == nil) || (candidate && !reflect.DeepEqual(got, []string{checked})) {
			t.Fatalf("compiler logic absent: candidate %v, %q %v", candidate, got, err)
		}
		dirs(t, logic)
		for _, crate := range []string{"arena", "bump", "core", "alloc", "std"} {
			// Keep the dependency directories empty for each case.
			own := bin + "/library/" + crate + "/" + crate
			list := []string{checked, logic, own + ".contracts.cache", own + ".theorem.cache"}
			typing := own + ".typing.cache"
			if candidate && (crate == "arena" || crate == "bump") {
				list = append(list, typing)
			}
			list = append(list, own+".verdict.cache")
			dirs(t, list...)
			dirs(t, typing)
			got, err := caches(root, bin, crate)
			if err != nil || !reflect.DeepEqual(got, list) {
				t.Fatalf("candidate %v, %s: got %q %v, want %q", candidate, crate, got, err, list)
			}
			if err := os.RemoveAll(filepath.Dir(own)); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Remove(checked); err != nil {
			t.Fatal(err)
		}
		if _, err := caches(root, bin, "core"); err == nil {
			t.Fatal("missing checked Linux logic accepted")
		}
	}
}
