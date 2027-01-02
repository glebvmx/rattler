//go:build stand && nativeabi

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

func TestNativeCompatibility(t *testing.T) {
	repo, cache := os.Getenv("SOURCE_GIT_DIR"), os.Getenv("BAZEL_REPO_CACHE")
	if !filepath.IsAbs(repo) || !filepath.IsAbs(cache) {
		t.Fatal("set SOURCE_GIT_DIR and BAZEL_REPO_CACHE to absolute directories")
	}
	for _, c := range compilers(t) {
		t.Run(c.name, func(t *testing.T) {
			tree, dir, dest := installCompiler(t, repo, c)
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
			defer cancel()
			outputRoot := bazelRoot(t)
			cmd := exec.CommandContext(ctx, "bazel", "--batch", "--nosystem_rc", "--nohome_rc",
				"--output_user_root="+outputRoot, "test", "--define", "checked=off",
				"--lockfile_mode=error", "--repository_disable_download", "--repository_cache="+cache,
				"--jobs=6", "--nocache_test_results", "--noshow_progress",
				"//tests/first_programs/bank:bank_test",
				"//tests/ffi/transparent:transparent_test",
				"//tests/ffi/values:values_test")
			cmd.Dir = dir
			cmd.WaitDelay = 5 * time.Second
			out, err := cmd.CombinedOutput()
			t.Logf("tree %s\n%s", tree, out)
			if err != nil || !strings.Contains(string(out), "Executed 3 out of 3 tests: 3 tests pass.") {
				t.Fatalf("expected three fresh native results, got %v", err)
			}
			for _, path := range []string{dest, filepath.Join(dir, "bazel-bin/rattle")} {
				if err := exec.Command("cmp", "--", c.binary, path).Run(); err != nil {
					t.Fatalf("compiler identity check for %s: %v", path, err)
				}
			}
		})
	}
}
