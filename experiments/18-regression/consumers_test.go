//go:build stand && consumers

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const consumerLock = "d27c0baad0207070a6e24a86d7eca7ea514d02cc7938c37bd2981ca037b10665"

func command(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func extract(t *testing.T, file, digest string) string {
	t.Helper()
	dir := t.TempDir()
	command(t, dir, "tar", "-xzf", pinned(t, "CONSUMER_DIR", file, digest), "--strip-components=1")
	return dir
}

// Compare file names and bytes against the publisher's tag. In particular,
// LZ4's export-ignore rules deliberately omit CI, migration and the lock.
func (p consumer) unpackRelease(t *testing.T, repo string) string {
	dir := extract(t, p.asset, p.digest)
	if got := command(t, repo, "git", "--git-dir="+repo, "rev-parse", "refs/tags/"+p.tag+"^{commit}"); got != p.release {
		t.Fatalf("unexpected tag commit %s", got)
	}
	ref := t.TempDir()
	tar := filepath.Join(t.TempDir(), "export.tar")
	args := []string{"--git-dir=" + repo, "archive", "--format=tar", "-o", tar, p.release}
	if p.repo == "rattle-acl-engine" {
		// The core release contains only the library and its license.
		args = append(args, "--", "BUILD.bazel", "LICENSE", "MODULE.bazel", "src", "specs", "proofs")
	}
	command(t, repo, "git", args...)
	command(t, ref, "tar", "-xf", tar)
	command(t, dir, "diff", "--no-dereference", "-qr", ref, dir)
	t.Logf("package %s %s %s %s", p.repo, p.tag, p.release, p.digest)
	return dir
}

func checkOutputs(t *testing.T, dir, label string) {
	t.Helper()
	path := filepath.Join(dir, "bazel-bin", strings.Replace(strings.TrimPrefix(label, "//"), ":", "/", 1))
	for _, ext := range []string{".rti", ".rtc", ".rtb", ".rtg", ".rto", ".rts"} {
		if err := requireOutput(path + ext); err != nil {
			t.Fatal(err)
		}
	}
	var sums []string
	for _, ext := range []string{".rti", ".rto"} {
		data, err := os.ReadFile(path + ext)
		if err != nil || len(data) == 0 {
			t.Fatalf("empty or unreadable %s%s: %v", label, ext, err)
		}
		sums = append(sums, fmt.Sprintf("%x", sha256.Sum256(data)))
	}
	t.Logf("output %s %s %s", label, sums[0], sums[1])
}

func TestConsumers(t *testing.T) {
	runConsumers(t, compilers(t), consumers, nil)
}

type codeBuilder func(t *testing.T, dir, key string, opts, labels []string)

func runConsumers(t *testing.T, profiles []compiler, fixtures []consumer, build codeBuilder) {
	t.Helper()
	inputs, repo, cache := consumerPaths(t)
	lock := pinned(t, "CONSUMER_DIR", "MODULE.bazel.lock", consumerLock)
	stp := extract(t, "rattler-stp-0.1.0.tar.gz", "2f43d188aeabacccef4606737de7aa93adcda79b8d21db69084d3f0e45b5c3e2")
	acl := extract(t, "rattle_net_acl-0.0.2.tar.gz", "8738a584b22b9077d59ccbe0b8c04f67481fe67a147facd7d8fc88274c47f805")
	completed := 0
	for _, c := range profiles {
		t.Run(c.name, func(t *testing.T) {
			tree, tool, dest := installCompiler(t, repo, c)
			t.Logf("compiler tree %s", tree)
			disk := bazelRoot(t)
			m := matrixRun{inputs: inputs, lock: lock, cache: cache, stp: stp, acl: acl, tool: tool, dest: dest, binary: c.binary, disk: disk}
			for _, p := range fixtures {
				for _, kind := range []string{"source", "package"} {
					if !t.Run(p.repo+"/"+kind, func(t *testing.T) {
						m.check(t, p, kind, build)
						completed++
					}) {
						t.FailNow()
					}
				}
			}
		})
	}
	if build != nil && completed != len(profiles)*len(fixtures)*2 {
		t.Fatalf("incomplete candidate matrix: %d cases", completed)
	}
}

func consumerPaths(t *testing.T) (string, string, string) {
	t.Helper()
	inputs, repo, cache := os.Getenv("CONSUMER_DIR"), os.Getenv("SOURCE_GIT_DIR"), os.Getenv("BAZEL_REPO_CACHE")
	if !filepath.IsAbs(inputs) || !filepath.IsAbs(repo) || !filepath.IsAbs(cache) {
		t.Fatal("set CONSUMER_DIR, SOURCE_GIT_DIR and BAZEL_REPO_CACHE to absolute paths")
	}
	// Linux sandbox actions see a private /tmp. Keep external modules
	// and the compiler outside that mount.
	if !filepath.IsAbs(os.TempDir()) || os.TempDir() == "/tmp" || strings.HasPrefix(os.TempDir(), "/tmp/") {
		t.Fatal("set TMPDIR to an absolute directory outside /tmp")
	}
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_NO_REPLACE_OBJECTS", "1")
	return inputs, repo, cache
}

type matrixRun struct {
	inputs, lock, cache, stp, acl string
	tool, dest, binary, disk      string
}

func (m matrixRun) check(t *testing.T, p consumer, kind string, build codeBuilder) {
	gitDir := filepath.Join(m.inputs, p.repo+".git")
	labels := strings.Fields(p.targets)
	var dir string
	opts := []string{"--lockfile_mode=error", "--repository_disable_download", "--repository_cache=" + m.cache, "--disk_cache=" + m.disk,
		"--override_module=rattle=" + m.tool, "--jobs=6", "--noshow_progress", "--show_result=0", "--incompatible_strict_action_env", "--sandbox_default_allow_network=false"}
	if p.repo == "rattler-switch" {
		opts = append(opts, "--override_module=rattler_stp="+m.stp, "--override_module=rattle_net_acl="+m.acl)
	}
	if kind == "source" {
		dir = checkout(t, gitDir, p.source)
		t.Logf("source %s %s", p.repo, p.source)
		if p.repo == "rattle-acl-engine" {
			if _, err := os.Lstat(filepath.Join(dir, "MODULE.bazel.lock")); !os.IsNotExist(err) {
				t.Fatal("unexpected ACL lock")
			}
			command(t, dir, "cp", m.lock, "MODULE.bazel.lock")
		}
		if p.repo == "rattle-rnd" {
			legacy := t.TempDir()
			command(t, legacy, "mkdir", "file")
			put(t, filepath.Join(legacy, "REPO.bazel"), "")
			put(t, filepath.Join(legacy, "file/BUILD.bazel"), `filegroup(name = "file", srcs = ["model.tar.gz"], visibility = ["//visibility:public"])`)
			archive := pinned(t, "CONSUMER_DIR", "rattle_lz4_block-0.1.4.tar.gz", "3cb17a2d36206ad654bea263886f62f9ef39f63301d741f9edadb73fbf3390fd")
			command(t, legacy, "cp", archive, "file/model.tar.gz")
			opts = append(opts, "--inject_repository=lz4_v014_source="+legacy)
		}
	} else {
		pkg := p.unpackRelease(t, gitDir)
		dir = t.TempDir()
		put(t, filepath.Join(dir, "MODULE.bazel"), fmt.Sprintf("bazel_dep(name = %q)\nbazel_dep(name = \"rattle\")\n", p.module))
		command(t, dir, "cp", m.lock, "MODULE.bazel.lock")
		opts = append(opts, "--override_module="+p.module+"="+pkg)
		dep := "@" + p.module + labels[0]
		put(t, filepath.Join(dir, "BUILD.bazel"), fmt.Sprintf(`load("@rattle//bazel:rules.bzl", "rattle_library")
rattle_library(name = "client", deps = [%q, "@rattle//library/std"])
`, dep))
		command(t, dir, "mkdir", "src")
		put(t, filepath.Join(dir, "src/lib.rt"), "#![targets(\"x86_64-linux\")]\n"+p.client+"\n")
		labels = []string{"//:client", dep}
	}
	command(t, dir, "cmp", m.lock, "MODULE.bazel.lock")
	root := bazelRoot(t)
	bazel := func(t *testing.T, action string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()
		flags := []string{"--batch", "--ignore_all_rc_files", "--output_user_root=" + root, action}
		flags = append(flags, opts...)
		cmd := exec.CommandContext(ctx, "bazel", append(flags, args...)...)
		cmd.Dir = dir
		cmd.WaitDelay = 5 * time.Second
		out, err := cmd.CombinedOutput()
		t.Logf("%s %v\n%s", action, args, out)
		if err != nil {
			t.Fatal(err)
		}
		command(t, dir, "cmp", m.lock, "MODULE.bazel.lock")
		command(t, dir, "cmp", m.binary, m.dest)
		command(t, dir, "cmp", m.binary, "bazel-bin/external/rattle+/rattle")
		return string(out)
	}
	if build == nil {
		bazel(t, "build", append([]string{"--define=checked=off", "--output_groups=code"}, labels...)...)
	} else {
		build(t, dir, p.repo+"-"+kind, append(opts, "--define=checked=off", "--output_groups=code"), labels)
		command(t, dir, "cmp", m.lock, "MODULE.bazel.lock")
		command(t, dir, "cmp", m.binary, m.dest)
		command(t, dir, "cmp", m.binary, "bazel-bin/external/rattle+/rattle")
	}
	if kind == "package" {
		checkOutputs(t, dir, labels[0])
		checkOutputs(t, dir, "//external/"+p.module+"+/"+strings.TrimPrefix(labels[1], "@"+p.module+"//"))
		return
	}
	for _, label := range labels {
		checkOutputs(t, dir, label)
	}
	if p.repo == "rattle-rnd" {
		t.Run("decode", func(t *testing.T) {
			out := bazel(t, "test", "--nocache_test_results", "--test_output=errors", "//ci:decode_test")
			if !strings.Contains(out, "Executed 1 out of 1 test: 1 test passes.") {
				t.Fatal("expected one fresh decode test")
			}
		})
		t.Run("migration", func(t *testing.T) {
			bazel(t, "build", "//migration:proofs")
			for _, ext := range []string{".contracts", ".theorem"} {
				path := "bazel-bin/migration/compat" + ext
				if err := requireOutput(filepath.Join(dir, path)); err != nil {
					t.Fatal(err)
				}
				t.Log(command(t, dir, "sha256sum", path))
			}
		})
	}
}
