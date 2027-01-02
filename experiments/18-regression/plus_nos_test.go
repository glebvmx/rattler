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

// Offline replay only. No NOS image, packet engine, guest or network access.
func TestCandidatePlusNOS(t *testing.T) {
	const rev = "595056dac116afce12a01086a051eee498b93810"
	inputs, repo, cache := consumerPaths(t)
	nos, out := os.Getenv("NOS_GIT_DIR"), os.Getenv("NOS_RESULT")
	if !filepath.IsAbs(nos) || !filepath.IsAbs(out) {
		t.Fatal("set absolute NOS_GIT_DIR and fresh NOS_RESULT")
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("CGO_ENABLED", "0")
	c := plusCompiler(t)
	antt := pinned(t, "CANDIDATE_PLUS", "rattle/build/cargo/release/antt", "a3e5b8964a827af278d92a51187696cc14af0eaa1f309ee659bd1c45540f8469")
	lock := pinned(t, "CONSUMER_DIR", "MODULE.bazel.lock", consumerLock)
	dir := filepath.Join(checkout(t, nos, rev), "replay")
	// Use only the five release pins. The fixture's historical compiler
	// digest must never attest the candidate.
	assets := 0
	for _, line := range strings.Split(read(t, filepath.Join(dir, "inputs.sha256")), "\n") {
		digest, name, ok := strings.Cut(line, "  ")
		if ok && strings.HasSuffix(name, ".tar.gz") && !strings.HasPrefix(name, "go") {
			pinned(t, "CONSUMER_DIR", name, digest)
			assets++
		}
	}
	if assets != 5 {
		t.Fatalf("expected five NOS archives, got %d", assets)
	}
	tree, tool, dest := installCompiler(t, repo, c)
	command(t, dir, "cp", lock, "MODULE.bazel.lock")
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
	if err := os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(out, "intent"), rev+" "+tree+" "+plusDigest+"\n")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bazel", "--batch", "--ignore_all_rc_files",
		"--output_user_root="+filepath.Join(out, "bazel"), "--host_jvm_args=-XX:ActiveProcessorCount=4",
		"build", "--jobs=1", "--local_resources=cpu=4", "--define=checked=off",
		"--override_repository=rattle++antt_src+antt_src="+override,
		"--override_module=rattle="+tool, "--repository_cache="+cache, "--distdir="+inputs,
		"--incompatible_strict_action_env", "--sandbox_default_allow_network=false",
		"--repository_disable_download", "--lockfile_mode=error", "//:replay")
	cmd.Dir = dir
	cmd.WaitDelay = 5 * time.Second
	log, err := cmd.CombinedOutput()
	put(t, filepath.Join(out, "bazel.log"), string(log))
	if err != nil {
		t.Fatalf("NOS replay: %v, see %s/bazel.log", err, out)
	}
	command(t, dir, "cmp", lock, "MODULE.bazel.lock")
	command(t, dir, "cmp", c.binary, dest)
	command(t, dir, "cmp", c.binary, "bazel-bin/external/rattle+/rattle")
	// Record the candidate's own artifacts for comparison with the
	// release manifests. Different compiler inputs can change the hashes.
	for _, library := range []string{
		"rattler_arp+/arp", "rattler_ip+/rattler_ip", "rattler_ip+/packet/rattler_packet",
		"rattler_ip+/forward/rattler_forward", "rattler_switch+/ethernet/ethernet",
	} {
		for _, ext := range []string{".contracts", ".theorem", ".typing"} {
			path := "bazel-bin/external/" + library + ext
			if err := requireOutput(filepath.Join(dir, path)); err != nil {
				t.Fatal(err)
			}
			t.Log(command(t, dir, "sha256sum", path))
		}
	}
	bin := filepath.Join(dir, "bazel-bin/replay")
	for _, suffix := range []string{"", ".theorem", ".verdict"} {
		if err := requireOutput(bin + suffix); err != nil {
			t.Fatal(err)
		}
		t.Log(command(t, dir, "sha256sum", bin+suffix))
	}
	command(t, dir, "cmp", bin, bin+".verdict")
	if _, err := os.Lstat(bin + ".verdict.axioms"); !os.IsNotExist(err) {
		t.Fatal("unexpected or unreadable NOS axiom list")
	}
	t.Setenv("NOS_REPLAY", bin)
	transcript := command(t, dir, "go", "test", "-timeout=2m", "-count=1", "-v", ".")
	t.Log(transcript)
	if strings.Contains(transcript, "--- SKIP:") || strings.Count(transcript, "--- PASS:") != 5 {
		t.Fatal("incomplete NOS trace comparison")
	}
	for _, name := range []string{"Resolution", "Withdrawal", "Timeout", "Reject", "IncompleteTrace"} {
		if strings.Count(transcript, "--- PASS: Test"+name+" (") != 1 {
			t.Fatalf("missing or duplicate NOS case %s", name)
		}
	}
}
