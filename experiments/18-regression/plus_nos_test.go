//go:build stand && plus && consumers

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Offline replay only. No NOS image, packet engine, guest or network access.
func TestCandidatePlusNOS(t *testing.T) {
	const rev = "595056dac116afce12a01086a051eee498b93810"
	inputs, repo, cache := consumerPaths(t)
	nos := os.Getenv("NOS_GIT_DIR")
	if !filepath.IsAbs(nos) {
		t.Fatal("set absolute NOS_GIT_DIR")
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("CGO_ENABLED", "0")
	c := plusCompiler(t)
	lock := pinned(t, "CONSUMER_DIR", "MODULE.bazel.lock", consumerLock)
	dir := filepath.Join(checkout(t, nos, rev), "replay")
	// Use only the five release pins. The fixture's historical compiler
	// digest must never attest the candidate.
	want := map[string]bool{
		"rattler_ip-0.6.5.tar.gz": true, "rattler-arp-1.4.0.tar.gz": true,
		"rattler-switch-0.1.11.tar.gz": true, "rattler-stp-0.1.0.tar.gz": true,
		"rattle_net_acl-0.0.2.tar.gz": true,
	}
	for _, line := range strings.Split(read(t, filepath.Join(dir, "inputs.sha256")), "\n") {
		digest, name, ok := strings.Cut(line, "  ")
		if ok && strings.HasSuffix(name, ".tar.gz") && !strings.HasPrefix(name, "go") {
			if !want[name] {
				t.Fatalf("unexpected or duplicate NOS archive: %s", name)
			}
			pinned(t, "CONSUMER_DIR", name, digest)
			delete(want, name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing NOS archives: %v", want)
	}
	_, tool, dest := installCompiler(t, repo, c)
	command(t, dir, "cp", lock, "MODULE.bazel.lock")
	out := reserve(t, "nos")
	build := candidateBuilder(t, out, "rattle+")
	build(t, dir, "replay-actions", []string{
		"--jobs=1", "--local_resources=cpu=4", "--define=checked=off",
		"--override_module=rattle=" + tool, "--repository_cache=" + cache, "--distdir=" + inputs,
		"--incompatible_strict_action_env", "--sandbox_default_allow_network=false",
		"--repository_disable_download", "--lockfile_mode=error",
	}, []string{"//:replay"})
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
			command(t, dir, "cp", "--parents", path, out)
		}
	}
	bin := filepath.Join(dir, "bazel-bin/replay")
	for _, suffix := range []string{"", ".theorem", ".verdict"} {
		if err := requireOutput(bin + suffix); err != nil {
			t.Fatal(err)
		}
		t.Log(command(t, dir, "sha256sum", bin+suffix))
		command(t, dir, "cp", bin+suffix, out)
	}
	command(t, dir, "cmp", bin, bin+".verdict")
	if _, err := os.Lstat(bin + ".verdict.axioms"); !os.IsNotExist(err) {
		t.Fatal("unexpected or unreadable NOS axiom list")
	}
	retained := filepath.Join(out, "replay")
	command(t, dir, "cmp", bin, retained)
	t.Setenv("NOS_REPLAY", retained)
	transcript := command(t, dir, "go", "test", "-timeout=2m", "-count=1", "-v", ".")
	t.Log(transcript)
	command(t, dir, "cmp", bin, retained)
	if strings.Contains(transcript, "--- SKIP:") || strings.Count(transcript, "--- PASS:") != 5 {
		t.Fatal("incomplete NOS trace comparison")
	}
	for _, name := range []string{"Resolution", "Withdrawal", "Timeout", "Reject", "IncompleteTrace"} {
		if strings.Count(transcript, "--- PASS: Test"+name+" (") != 1 {
			t.Fatalf("missing or duplicate NOS case %s", name)
		}
	}
}
