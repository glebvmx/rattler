//go:build stand && plus

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const plusDigest = "b3ccb4f94202181d7b6af31be21124559b183bc5679f55cbc8d02355899a78e0"

func plusCompiler(t *testing.T) compiler {
	t.Helper()
	return compiler{
		name:   "0.1.1-rc.1",
		tree:   "2c5a0f9d04ec4736c6e705c6a2e578acd03a5333",
		binary: pinned(t, "CANDIDATE_PLUS", "rattle/build/rattle", plusDigest),
	}
}

// This candidate changes the diagnostic only. Its usage text must still
// match the original literal, which escapes only the opening newline and quotes.
func TestCandidatePlusCLI(t *testing.T) {
	c := plusCompiler(t)
	dir := commandDir(t)
	installed := filepath.Join(dir, "rattle/build/rattle")
	if err := exec.Command("cp", "--", c.binary, installed).Run(); err != nil {
		t.Fatal(err)
	}
	if err := verifyPin(installed, plusDigest); err != nil {
		t.Fatal(err)
	}
	source := read(t, "../../rattle/compiler/cli/src/arguments.rt")
	_, rest, start := strings.Cut(source, "pub const USAGE: &str = \"\\\n")
	literal, _, end := strings.Cut(rest, "\";\n")
	if !start || !end || !strings.HasPrefix(literal, "usage: rattle STEP ") {
		t.Fatal("missing original usage literal")
	}
	help := strings.ReplaceAll(literal, `\"`, `"`) + "\n"
	missing := read(t, "../11-compiler-fix/missing.rt")
	valid := strings.Replace(missing, "A B", "A + B", 1)
	bracket := strings.Replace(valid, "B>", "B", 1)
	var primary [3]result
	for i, path := range commandLinks(t, dir) {
		if resolved, err := filepath.EvalSymlinks(path); err != nil || resolved != installed {
			t.Fatalf("%s resolved to %q (%v)", path, resolved, err)
		}
		for _, tc := range []struct {
			args []string
			want result
		}{
			{[]string{"--help"}, result{stdout: help}},
			{[]string{"interface", "--help"}, result{stdout: help}},
			{nil, result{code: 1, stderr: help}},
			{[]string{"unknown-step"}, result{code: 1, stderr: help}},
			{[]string{"interface", "input.rt", "--help"}, result{code: 1, stderr: help}},
		} {
			if got := run(t, t.TempDir(), path, tc.args...); got != tc.want {
				t.Fatalf("%s %v: unexpected exit %d or usage output", path, tc.args, got.code)
			}
		}
		got := [3]result{
			diagnostic(t, path, missing, "expected `+`", "input.rt:3:11"),
			diagnostic(t, path, valid, "", ""),
			diagnostic(t, path, bracket, "expected `>`", "input.rt:3:17"),
		}
		if i == 0 {
			primary = got
		} else if primary != got {
			t.Fatal("diagnostics differ between qedran and rattle")
		}
		t.Log(filepath.Base(path), "five usage cases and three bounds cases passed")
	}
	if err := verifyPin(installed, plusDigest); err != nil {
		t.Fatal(err)
	}
}
