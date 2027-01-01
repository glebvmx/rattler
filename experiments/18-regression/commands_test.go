//go:build stand

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Recreate the checkout's actual links above a private copy of the layout.
// Never execute a link target outside the reviewed chain.
func commands(t *testing.T, binary string) []string {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"bin", "rattle/build"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(binary, filepath.Join(dir, "rattle/build/rattle")); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, name := range []string{"qedran", "rattle"} {
		want := "../rattle/build/rattle"
		if name == "rattle" {
			want = "qedran"
		}
		to, err := os.Readlink(filepath.Join("../../bin", name))
		if err != nil || to != want {
			t.Fatalf("invalid checkout link %s -> %q (%v)", name, to, err)
		}
		path := filepath.Join(dir, "bin", name)
		if err := os.Symlink(to, path); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	return paths
}

func TestCommandCompatibility(t *testing.T) {
	missing := read(t, "../11-compiler-fix/missing.rt")
	valid := strings.Replace(missing, "A B", "A + B", 1)
	type output struct{ help, missing, valid, bracket result }
	var original output
	for _, c := range compilers(t) {
		for _, path := range commands(t, c.binary) {
			got := output{
				run(t, t.TempDir(), path, "--help"),
				diagnostic(t, path, missing, "expected another token", "input.rt:3:11"),
				diagnostic(t, path, valid, "", ""),
				diagnostic(t, path, strings.Replace(valid, "B>", "B", 1), "expected `>`", "input.rt:3:17"),
			}
			if got.help.code != 0 || got.help.stderr != "" || got.help.stdout == "" {
				t.Fatalf("%s --help: %+v", path, got.help)
			}
			if original == (output{}) {
				original = got
			} else if got != original {
				t.Fatalf("%s %s: CLI output differs from Control A via qedran", c.name, path)
			}
			t.Log(c.name, filepath.Base(path), "help, diagnostics and exit codes OK")
		}
	}
}
