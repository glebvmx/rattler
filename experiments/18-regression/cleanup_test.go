// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// WalkDir skips symlinks. Keep linked inputs and regular files untouched.
func allowRemoval(root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		return os.Chmod(path, 0700)
	})
}

func TestSealedOutputs(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	cache := filepath.Join(root, "core.theorem.cache")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(cache, "proof.oantt")
	if err := os.WriteFile(file, []byte("test"), 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(cache, "inputs")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{cache, outside} {
		if err := os.Chmod(dir, 0500); err != nil {
			t.Fatal(err)
		}
	}
	if err := allowRemoval(root); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]fs.FileMode{cache: 0700, outside: 0500, file: 0400} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Fatalf("expected %s mode %o, got %v (%v)", path, want, info, err)
		}
	}
	if err := os.RemoveAll(cache); err != nil {
		t.Fatal(err)
	}
}
