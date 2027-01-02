//go:build stand && plus && consumers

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

func TestCandidatePlusConsumers(t *testing.T) {
	c, fixtures := plusCompiler(t), networkFixtures(t)
	out := reserve(t, "network")
	runConsumers(t, []compiler{c}, fixtures, candidateBuilder(t, out, "rattle+"))
}

// Replace the AnTT source rule with a copy of the retained executable.
// Inspect the actions selected by the exact build options before executing.
func candidateBuilder(t *testing.T, out, module string) codeBuilder {
	t.Helper()
	antt := pinned(t, "CANDIDATE_PLUS", "rattle/build/cargo/release/antt", "a3e5b8964a827af278d92a51187696cc14af0eaa1f309ee659bd1c45540f8469")
	override := t.TempDir()
	command(t, override, "cp", antt, "original")
	put(t, filepath.Join(override, "REPO.bazel"), "")
	put(t, filepath.Join(override, "BUILD.bazel"), `genrule(
    name = "antt",
    srcs = ["original"],
    outs = ["bin/antt"],
    executable = True,
    cmd = "cp $< $@",
    visibility = ["//visibility:public"],
)
`)
	command(t, override, "cmp", antt, "original")
	return func(t *testing.T, dir, key string, opts, labels []string) {
		t.Helper()
		step := filepath.Join(out, key)
		if err := os.Mkdir(step, 0700); err != nil {
			t.Fatal(err)
		}
		root := bazelRoot(t)
		flags := []string{"--batch", "--ignore_all_rc_files", "--output_user_root=" + root, "--host_jvm_args=-XX:ActiveProcessorCount=4"}
		opts = append(opts, "--override_repository="+module+"+antt_src+antt_src="+override)
		call := func(action string, args ...string) string {
			ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
			defer cancel()
			argv := append(append(flags, action), opts...)
			cmd := exec.CommandContext(ctx, "bazel", append(argv, args...)...)
			cmd.Dir = dir
			cmd.WaitDelay = 5 * time.Second
			put(t, filepath.Join(step, action+".args"), strings.Join(cmd.Args, "\n")+"\n")
			log, err := cmd.CombinedOutput()
			put(t, filepath.Join(step, action+".log"), string(log))
			if err != nil {
				t.Fatalf("%s: %v, see %s", action, err, step)
			}
			return string(log)
		}
		graph := call("aquery", "--output=text", "--include_commandline=false", "deps(set("+strings.Join(labels, " ")+"))")
		if !strings.Contains(graph, "//:bootstrapped") || !strings.Contains(graph, "build/rattle") {
			t.Fatal("compiler selection missing from configured graph")
		}
		for _, forbidden := range []string{"Mnemonic: Rust", "Mnemonic: Cargo", "bootstrap.sh"} {
			if strings.Contains(graph, forbidden) {
				t.Fatalf("unexpected tool build in %s: %s", step, forbidden)
			}
		}
		for _, action := range strings.Split(graph, "\n\n") {
			if strings.Contains(action, "antt_src//:antt") &&
				(!strings.Contains(action, "Mnemonic: Genrule") || !strings.Contains(action, "antt_src/original")) {
				t.Fatal("AnTT action without the retained input")
			}
		}
		execution := filepath.Join(step, "execution.json")
		call("build", append([]string{"--execution_log_json_file=" + execution}, labels...)...)
		if err := requireOutput(execution); err != nil {
			t.Fatal(err)
		}
		command(t, override, "cmp", antt, "original")
	}
}
