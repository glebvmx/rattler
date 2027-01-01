// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Restrict the patch to the usage literal in a disposable copy of arguments.rt.
func usageSources(t *testing.T) (string, string) {
	t.Helper()
	const file = "rattle/compiler/cli/src/arguments.rt"
	dir := t.TempDir()
	path := filepath.Join(dir, file)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../" + file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	patch, err := os.ReadFile("usage.patch")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "apply", "--no-index", "--whitespace=error-all", "-")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(string(patch))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git apply: %v\n%s", err, out)
	}
	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	before, after := string(data), string(updated)
	const old = "usage: rattle STEP "
	if strings.Count(before, old) != 1 || after != strings.Replace(before, old, "usage: qedran STEP ", 1) {
		t.Fatal("expected only the command name to change")
	}
	return before, after
}

func TestUsagePatch(t *testing.T) {
	usageSources(t)
}
