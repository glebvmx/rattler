//go:build linux && stand && plus && consumers

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestCandidatePlusBenchmark(t *testing.T) {
	cpu := os.Getenv("BENCH_CPU")
	if _, err := strconv.ParseUint(cpu, 10, 32); err != nil {
		t.Fatal("set BENCH_CPU to one allowed logical CPU")
	}
	_, repo, cache := consumerPaths(t)
	c := plusCompiler(t)
	_, dir, dest := installCompiler(t, repo, c)
	probe, err := filepath.Abs("../16-subtract")
	if err != nil {
		t.Fatal(err)
	}
	command(t, dir, "cp", "-RT", filepath.Join(probe, "probe"), "tests/rnd16")
	want := read(t, filepath.Join(probe, "chain.stdout"))
	boundaries := read(t, filepath.Join(probe, "boundaries.stdout"))
	out := reserve(t, "benchmark")
	build := candidateBuilder(t, out, "")
	build(t, dir, "probe", []string{
		"--jobs=4", "--define=checked=off", "--repository_cache=" + cache,
		"--repository_disable_download", "--lockfile_mode=error",
		"--incompatible_strict_action_env", "--sandbox_default_allow_network=false",
	}, []string{"//tests/rnd16:subtract"})
	command(t, dir, "cmp", c.binary, dest)
	command(t, dir, "cmp", c.binary, "bazel-bin/rattle")
	command(t, dir, "cp", "bazel-bin/tests/rnd16/subtract", out)
	bin := filepath.Join(out, "subtract")
	t.Log(command(t, out, "sha256sum", bin))
	if got := run(t, out, bin, "boundaries"); got != (result{stdout: boundaries}) {
		t.Fatalf("unexpected boundary output: %+v", got)
	}
	t.Log(command(t, out, "lscpu"))
	for i := 1; i <= 13; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, "taskset", "-c", cpu, bin)
		cmd.Dir = out
		cmd.WaitDelay = time.Second
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		start := time.Now()
		data, err := cmd.Output()
		elapsed := time.Since(start)
		cancel()
		if err != nil || string(data) != want || stderr.Len() != 0 {
			t.Fatalf("round %d: %v, output %q, stderr %q", i, err, data, stderr.String())
		}
		t.Logf("round=%d warmup=%t cpu=%s elapsed_ns=%d maxrss_kib=%d", i, i <= 3, cpu, elapsed.Nanoseconds(), cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss)
	}
	command(t, dir, "cmp", bin, "bazel-bin/tests/rnd16/subtract")
}
