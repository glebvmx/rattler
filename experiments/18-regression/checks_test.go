// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type result struct {
	code           int
	stdout, stderr string
}

// A crash, an unrelated compiler error or a partial output is never a
// successful negative test. The intervening excerpt is not checked here.
func (r result) rejected(message, location string, absent bool) bool {
	lines := strings.Split(r.stderr, "\n")
	return r.code == 1 && r.stdout == "" && absent &&
		len(lines) >= 4 && lines[0] == "error: "+message &&
		(location == "" || lines[1] == " --> "+location) &&
		strings.Count(r.stderr, "\nerror:") == 0 &&
		strings.HasSuffix(r.stderr, "\nfound 1 error\n")
}

func TestRejection(t *testing.T) {
	const message = "expected another token"
	const location = "input.rt:3:11"
	const diagnostic = "error: " + message + "\n --> " + location + "\nfound 1 error\n"
	good := result{code: 1, stderr: diagnostic}
	if !good.rejected(message, location, true) {
		t.Fatal("expected a clean rejection")
	}
	if good.rejected(message, location, false) || good.rejected(message, "input.rt:3:12", true) {
		t.Fatal("accepted a partial output or wrong position")
	}
	for _, bad := range []result{
		{0, "", diagnostic}, {-1, "", diagnostic}, {1, "noise", diagnostic},
		{1, "", ""}, {1, "", "error: unrelated\n --> " + location + "\nfound 1 error\n"},
		{1, "", diagnostic + "error: again\nfound 1 error\n"},
		{1, "", strings.TrimSuffix(diagnostic, "found 1 error\n")},
	} {
		if bad.rejected(message, location, true) {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func verifyPin(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
		return fmt.Errorf("%s: got %s, want %s", path, got, want)
	}
	return nil
}

func TestInputPins(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"rattle", "MODULE.bazel.lock", "module.tar.gz"} {
		path := filepath.Join(dir, name)
		want := fmt.Sprintf("%x", sha256.Sum256([]byte("original")))
		if verifyPin(path, want) == nil {
			t.Fatal("accepted missing", name)
		}
		for _, body := range []string{"original", "originaL"} {
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			if (verifyPin(path, want) == nil) != (body == "original") {
				t.Fatalf("wrong result for %s with %q", name, body)
			}
		}
	}
}
