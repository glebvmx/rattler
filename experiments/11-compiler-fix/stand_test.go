//go:build stand

// SPDX-License-Identifier: Apache-2.0

package diagnostic

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func artifact(t *testing.T, key, name, want string) string {
	t.Helper()
	dir := os.Getenv(key)
	if !filepath.IsAbs(dir) {
		t.Fatalf("set %s to an absolute directory", key)
	}
	path := filepath.Join(dir, name)
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != want {
		t.Fatalf("unexpected digest of %s", name)
	}
	return path
}

// Extract a single top-level definition from the frozen source layout.
func definition(t *testing.T, file, start string) string {
	t.Helper()
	_, rest, ok := strings.Cut(file, "\n"+start)
	body, _, ends := strings.Cut(rest, "\n}\n")
	if !ok || !ends {
		t.Fatalf("cannot extract %s", start)
	}
	return start + body + "\n}\n"
}

func TestControlA(t *testing.T) {
	rattle := artifact(t, "CONTROL_A", "rattle/build/rattle", "d1f3a4fe775e090cf5aea9930d5a35e694679372661772f3e90e0321d9f6937f")
	rti := artifact(t, "CORE_DIR", "core.rti", "92d491b809f5edd1659909b0862469c425d34cd38e239e80346180b1e60fb72f")
	rtm := artifact(t, "CORE_DIR", "core.rtm", "9aa8bf9edc0085b64f2694d035e21902879081628621d0736dbd087ccd80121f")

	run := func(dir string, code int, step, out string, args ...string) string {
		t.Helper()
		cmd := exec.Command(rattle, append([]string{step, "--crate-name", "demo", "--output", out}, args...)...)
		cmd.Dir = dir
		log, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code {
			t.Fatalf("%s: wanted exit %d, got %v\n%s", step, code, err, log)
		}
		return string(log)
	}

	missing := read(t, "missing.rt")
	valid := strings.Replace(missing, "A B", "A + B", 1)
	for _, c := range []struct {
		name, source, diagnostic string
	}{
		{"missing plus", missing, "error: expected another token\n --> input.rt:3:11\n"},
		{"corrected", valid, ""},
		{"missing greater-than", strings.Replace(valid, "B>", "B", 1), "error: expected `>`\n --> input.rt:3:17\n"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.rt"), c.source)
		exit := 0
		if c.diagnostic != "" {
			exit = 1
		}
		log := run(dir, exit, "interface", "demo.rti", "input.rt")
		if c.diagnostic == "" && log != "" || c.diagnostic != "" &&
			(!strings.HasPrefix(log, c.diagnostic) || !strings.HasSuffix(log, "found 1 error\n")) {
			t.Fatalf("%s: unexpected output %q", c.name, log)
		}
		t.Logf("interface: %s, exit %d", c.name, exit)
	}

	tokens := definition(t, read(t, "../../rattle/compiler/syntax/src/token.rt"), "pub enum TokenKind {")
	before, after := candidate(t)
	for _, c := range []struct{ name, source, result string }{
		{"baseline", before, "returned 1\n"},
		{"candidate", after, "returned 0\n"},
	} {
		dir := t.TempDir()
		fn := definition(t, c.source, "fn token_name(")
		write(t, filepath.Join(dir, "probe.rt"), tokens+fn+read(t, "probe.rt"))
		run(dir, 0, "mir", "probe.rtm", "--interface", rti, "probe.rt")
		run(dir, 0, "interpret", "result", rtm, "probe.rtm")
		if got := read(t, filepath.Join(dir, "result")); got != c.result {
			t.Fatalf("%s: expected %q, got %q", c.name, c.result, got)
		}
		t.Logf("%s: %s", c.name, strings.TrimSpace(c.result))
	}
}
