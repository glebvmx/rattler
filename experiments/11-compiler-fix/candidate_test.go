// SPDX-License-Identifier: Apache-2.0

package diagnostic

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

// Apply only inside an empty temporary directory. Compare the entire file
// so changes to other diagnostics or the fallback are visible.
func candidate(t *testing.T) (string, string) {
	t.Helper()
	const source = "rattle/compiler/cli/src/messages/compile.rt"
	before := read(t, "../../"+source)
	dir := t.TempDir()
	path := filepath.Join(dir, source)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, path, before)
	cmd := exec.Command("git", "apply", "--no-index", "--whitespace=error-all", "-")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(read(t, "candidate.patch"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git apply: %v\n%s", err, out)
	}
	after := read(t, path)
	const anchor = "        TokenKind::Gt => \"`>`\",\n"
	const added = "        TokenKind::Plus => \"`+`\",\n"
	if strings.Count(before, anchor) != 1 || after != strings.Replace(before, anchor, anchor+added, 1) {
		t.Fatal("expected only the missing Plus display name")
	}
	return before, after
}

func TestCandidatePatch(t *testing.T) {
	candidate(t)
}
