//go:build stand && (nativeabi || consumers)

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Materialize a pinned tree into an empty worktree. Never write the
// operator's index or pick up build outputs from another checkout.
func checkout(t *testing.T, repo, tree string) string {
	t.Helper()
	root := t.TempDir()
	index := filepath.Join(t.TempDir(), "index")
	for _, args := range [][]string{{"read-tree", tree}, {"checkout-index", "--all"}} {
		cmd := exec.Command("git", append([]string{"--git-dir=" + repo, "--work-tree=" + root}, args...)...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+index, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

func installCompiler(t *testing.T, repo string, c compiler) (string, string, string) {
	t.Helper()
	if len(c.tree) != 40 {
		t.Fatal("missing compiler tree pin")
	}
	dir := filepath.Join(checkout(t, repo, c.tree), "rattle")
	if err := os.Mkdir(filepath.Join(dir, "build"), 0700); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "build/rattle")
	if err := exec.Command("cp", "--", c.binary, dest).Run(); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("cmp", "--", c.binary, dest).Run(); err != nil {
		t.Fatal(err)
	}
	return c.tree, dir, dest
}

func bazelRoot(t *testing.T) string {
	outputRoot := t.TempDir()
	// Bazel seals tree artifacts such as core.theorem.cache.
	// Restore directory access before TempDir removes this sandbox.
	t.Cleanup(func() {
		if err := allowRemoval(outputRoot); err != nil {
			t.Error(err)
		}
	})
	return outputRoot
}
