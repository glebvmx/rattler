// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// On the stand the static test executable doubles as a probe in the jail.
// Only the separate integration run with a real compiler checks a theorem.
func TestMain(m *testing.M) {
	if len(os.Args) == 4 && os.Args[1] == "check" {
		main()
		return
	}
	if os.Args[0] == "/rattle" && len(os.Args) > 1 && os.Args[1] == "verdict" {
		if err := probe(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func probe() error {
	if exe, err := os.Readlink("/proc/self/exe"); err != nil || exe != "/rattle" {
		return fmt.Errorf("unexpected build ID source %q: %v", exe, err)
	}
	if os.Getpid() != 1 {
		return fmt.Errorf("verdict must start in a fresh PID namespace")
	}
	host, err := os.ReadFile("host")
	if err != nil {
		return err
	}
	if _, err := os.Stat(string(host)); !os.IsNotExist(err) {
		return fmt.Errorf("original path accessible or unexpected error: %v", err)
	}
	for _, path := range []string{"app.rt", "app.theorem", "specs.txt", "logic.hashes",
		"core.logic/libraries", "logic/std/Lib.antt", "app.rs"} {
		if err := os.WriteFile(path, []byte("edit"), 0600); !errors.Is(err, syscall.EROFS) {
			return fmt.Errorf("expected read-only input %s, got %v", path, err)
		}
	}
	mode, err := os.ReadFile("mode")
	if err != nil {
		return err
	}
	if string(mode) == "missing" {
		return nil
	}
	if err := os.WriteFile("result/app.mir", []byte("probe"), 0600); err != nil {
		return err
	}
	switch string(mode) {
	case "failure":
		return fmt.Errorf("intentional failure after output")
	case "axioms":
		return os.WriteFile("result/app.mir.axioms", []byte("unexpected"), 0600)
	}
	return nil
}

func TestIsolation(t *testing.T) {
	if os.Getenv("RATTLER_TEST_ISOLATION") != "1" {
		t.Skip("requires an isolated Linux stand with user namespaces and static test binary")
	}
	exe, err := os.Executable()
	must(t, err)
	b, err := os.ReadFile(exe)
	must(t, err)
	compiler := fmt.Sprintf("%x", sha256.Sum256(b))
	root := verdictFixture(t)
	path := filepath.Join(root, "rattle")
	must(t, os.WriteFile(path, b, 0700))
	must(t, os.Chmod(path, 0700))
	put(t, root, "host", filepath.Join(root, "app.rt"))
	for _, mode := range []string{"ok", "missing", "failure", "axioms"} {
		put(t, root, "mode", mode)
		pin := manifestPin(t, root)
		err := run([]string{"verdict", root, pin, compiler}, io.Discard)
		if (err == nil) != (mode == "ok") {
			t.Fatalf("unexpected result for %s: %v", mode, err)
		}
		if _, err := checked(root, pin); err != nil {
			t.Fatalf("host inputs changed: %v", err)
		}
	}
}
