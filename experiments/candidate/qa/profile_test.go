// SPDX-License-Identifier: Apache-2.0
package qa

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Validate the pinned QA adaptation outside the checkout. Only the driver's
// unit tests run here. No compiler, bootstrap or stand job is started.
func TestProfile(t *testing.T) {
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Clean(filepath.Join(here, "../../.."))
	root := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOENV=off", "GOPROXY=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run(repo, "sha256sum", "-c", "--strict", filepath.Join(here, "inputs.sha256"))
	driver := filepath.Join(root, "ci/stand")
	if err := os.MkdirAll(driver, 0700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"main.go", "main_test.go", "compiler.sha256"} {
		run(repo, "cp", "ci/stand/"+f, driver)
	}
	// Each overlay extends the previous driver. Check every intermediate profile.
	for _, patch := range []string{"candidate.patch", "rc2.patch", "plus.patch"} {
		run(root, "git", "apply", "--unidiff-zero", "--no-index", "--whitespace=error-all", filepath.Join(here, patch))
		run(driver, "go", "test", "-count=1", "main.go", "main_test.go")
		run(driver, "go", "vet", "main.go", "main_test.go")
	}
}
