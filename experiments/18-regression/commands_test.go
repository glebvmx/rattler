//go:build stand

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Recreate the checkout's actual links above a private copy of the layout.
// Never execute a link target outside the reviewed chain.
func commandDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"bin", "rattle/build"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func commands(t *testing.T, binary string) []string {
	t.Helper()
	dir := commandDir(t)
	if err := os.Symlink(binary, filepath.Join(dir, "rattle/build/rattle")); err != nil {
		t.Fatal(err)
	}
	return commandLinks(t, dir)
}

func commandLinks(t *testing.T, dir string) []string {
	t.Helper()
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

// Compare both retained compilers with the same help, including the error path.
// A later --help is parsed as an invalid option here, not an early help request.
func TestUsage(t *testing.T) {
	before, after := usageSources(t)
	var help string
	for _, c := range compilers(t) {
		for _, path := range commands(t, c.binary) {
			first := run(t, t.TempDir(), path, "--help")
			if help == "" {
				help = first.stdout
				if !strings.HasPrefix(help, "usage: rattle STEP ") || !strings.HasSuffix(help, "\n") {
					t.Fatal("unexpected retained usage")
				}
			}
			if first != (result{stdout: help}) {
				t.Fatalf("%s %s --help: unexpected exit %d or output", c.name, path, first.code)
			}
			for _, tc := range []struct {
				args []string
				want result
			}{
				{[]string{"interface", "--help"}, result{stdout: help}},
				{nil, result{code: 1, stderr: help}},
				{[]string{"unknown-step"}, result{code: 1, stderr: help}},
				{[]string{"interface", "input.rt", "--help"}, result{code: 1, stderr: help}},
			} {
				if got := run(t, t.TempDir(), path, tc.args...); got != tc.want {
					t.Fatalf("%s %s %v: unexpected exit %d or output", c.name, path, tc.args, got.code)
				}
			}
			t.Log(c.name, filepath.Base(path), "five usage cases matched")
		}

		// Only the command name may differ from the entire captured help text.
		want := strings.Replace(strings.TrimSuffix(help, "\n"), "usage: rattle ", "usage: qedran ", 1)
		for _, v := range []struct{ src, expected string }{{before, "returned 1\n"}, {after, "returned 0\n"}} {
			const start = "pub const USAGE: &str = "
			_, rest, ok := strings.Cut(v.src, start)
			literal, _, end := strings.Cut(rest, "\";\n")
			if !ok || !end {
				t.Fatal("missing usage constant")
			}
			dir := t.TempDir()
			probe := start + literal + "\";\nfn main() -> u8 { match USAGE { " +
				strconv.Quote(want) + " => 0, _ => 1, } }\n"
			if err := os.WriteFile(filepath.Join(dir, "probe.rt"), []byte(probe), 0600); err != nil {
				t.Fatal(err)
			}
			if got := run(t, dir, c.binary, "mir", "--crate-name", "probe", "--interface", c.rti, "--output", "probe.rtm", "probe.rt"); got != (result{}) {
				t.Fatalf("%s mir: %+v", c.name, got)
			}
			if got := run(t, dir, c.binary, "interpret", "--crate-name", "probe", "--output", "result", c.rtm, "probe.rtm"); got != (result{}) {
				t.Fatalf("%s interpret: %+v", c.name, got)
			}
			if got := read(t, filepath.Join(dir, "result")); got != v.expected {
				t.Fatalf("%s usage: got %q, want %q", c.name, got, v.expected)
			}
			t.Log(c.name, "usage probe", strings.TrimSpace(v.expected))
		}
	}
}
