//go:build stand

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type compiler struct {
	name, tree, binary, rti, rtm string
}

func pinned(t *testing.T, env, name, want string) string {
	t.Helper()
	root := os.Getenv(env)
	if !filepath.IsAbs(root) {
		t.Fatalf("set %s to an absolute directory", env)
	}
	path := filepath.Join(root, name)
	if err := verifyPin(path, want); err != nil {
		t.Fatal(err)
	}
	return path
}

func compilers(t *testing.T) []compiler {
	t.Helper()
	const bin = "rattle/build/rattle"
	return []compiler{
		{"A", "9493ee9075eac51400db09d3dbdb5c37357a0a0f",
			pinned(t, "CONTROL_A", bin, "d1f3a4fe775e090cf5aea9930d5a35e694679372661772f3e90e0321d9f6937f"),
			pinned(t, "CORE_DIR", "core.rti", "92d491b809f5edd1659909b0862469c425d34cd38e239e80346180b1e60fb72f"),
			pinned(t, "CORE_DIR", "core.rtm", "9aa8bf9edc0085b64f2694d035e21902879081628621d0736dbd087ccd80121f")},
		{"RC2", "0910be818f0d294300395cfba2a0c40d577af4f7",
			pinned(t, "CONTROL_RC2", bin, "5aacba8b1d612a1d63e918c7bc3a2c0ed9b844bd33f535764a06f308b32da1aa"),
			pinned(t, "CORE_RC2", "core.rti", "26f3d3373cfa0e175aad21cd4acc5756525886a0028ab6872e8ff8510950092b"),
			pinned(t, "CORE_RC2", "core.rtm", "505ad28446bb6c192e2282a4f78f3a5525f8a9b7caf70e791c9754d2d5dd1f7c")},
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func run(t *testing.T, dir, binary string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil || !cmd.ProcessState.Exited() ||
		(err != nil && cmd.ProcessState.Success()) {
		t.Fatalf("%s %v: %v (%v)", binary, args, err, ctx.Err())
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

func check(t *testing.T, r result, output, message, location string) {
	t.Helper()
	info, err := os.Lstat(output)
	if message != "" {
		if !r.rejected(message, location, os.IsNotExist(err)) {
			t.Fatalf("wanted %q at %q without %s, got %+v (stat %v)", message, location, output, r, err)
		}
		return
	}
	if r != (result{}) || err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("wanted silent success and nonempty %s, got %+v (stat %v)", output, r, err)
	}
}

func diagnostic(t *testing.T, binary, source, message, location string) result {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.rt"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	r := run(t, dir, binary, "interface", "--crate-name", "demo", "--output", "demo.rti", "input.rt")
	check(t, r, filepath.Join(dir, "demo.rti"), message, location)
	return r
}

func TestGuards(t *testing.T) {
	for _, c := range compilers(t) {
		t.Run(c.name, func(t *testing.T) {
			guard := func(file, message string, opts ...string) {
				t.Helper()
				dir := t.TempDir()
				src := read(t, "../17-guard-lets/"+file+".rt")
				if err := os.WriteFile(filepath.Join(dir, "input.rt"), []byte(src), 0600); err != nil {
					t.Fatal(err)
				}
				args := []string{"mir", "--crate-name", "guard", "--interface", c.rti, "--output", "pick.rtm"}
				r := run(t, dir, c.binary, append(append(args, opts...), "input.rt")...)
				check(t, r, filepath.Join(dir, "pick.rtm"), message, "")
				if message == "" {
					r = run(t, dir, c.binary, "interpret", "--crate-name", "guard", "--output", "result", c.rtm, "pick.rtm")
					if r != (result{}) || read(t, filepath.Join(dir, "result")) != "returned 0\n" {
						t.Fatalf("guard interpretation failed: %+v", r)
					}
				}
			}
			guard("negative", "a guard isn't supported where two separate `|`s may each match twice")
			if c.name == "A" {
				guard("positive", "a second `let` in the guard of this pattern with `|` isn't supported yet")
			} else {
				guard("positive", "")
				guard("positive", "this pattern has a guard, and more alternatives than `--max-guarded-alternatives` allows", "--max-guarded-alternatives", "1")
			}
		})
	}
}
