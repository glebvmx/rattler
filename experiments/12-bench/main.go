// Command 12-bench measures already built Linux executables. It never invokes a compiler.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"syscall"
	"time"
)

const (
	size    = 4 << 20
	warmups = 3
	samples = 10
	pairs   = 100
)

// One literal, a match at distance one, and the five final literals.
func block() []byte {
	b := []byte{0x1f, 'R', 1, 0}
	n := size - 1 - 5 - (15 + 4)
	for n >= 255 {
		b = append(b, 255)
		n -= 255
	}
	return append(b, byte(n), 0x50, 'R', 'R', 'R', 'R', 'R')
}

func pinned(dir, name, digest string) (string, error) {
	path := filepath.Join(dir, name)
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
		return "", fmt.Errorf("%s: digest mismatch", name)
	}
	return path, nil
}

func run(dir, path string, want int, args ...string) (int64, error) {
	cmd := exec.Command(path, args...)
	cmd.Dir, cmd.Env = dir, []string{"LC_ALL=C"}
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return 0, err
	}
	if cmd.ProcessState.ExitCode() != want {
		return 0, fmt.Errorf("%s: expected exit %d, got %v", filepath.Base(path), want, cmd.ProcessState)
	}
	return cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss, nil
}

func median(values []float64) float64 {
	sort.Float64s(values)
	n := len(values)
	return (values[(n-1)/2] + values[n/2]) / 2
}

func summary(name string, values []float64) {
	m := median(values)
	fmt.Fprintf(os.Stderr, "%s n=%d min_ns=%.0f median_ns=%.1f max_ns=%.0f\n", name, len(values), values[0], m, values[len(values)-1])
}

func measure(bin string) error {
	decode, err := pinned(bin, "decompress", "e720b0151e94b7dfbc74e22863d9d36eea03c4ff6f30313722672e6bf45568cb")
	if err != nil {
		return err
	}
	acl, err := pinned(bin, "check_acl", "f329461fd52d140a44aca18152710fb49801acda52611e20a23e7c01250ed7fd")
	if err != nil {
		return err
	}
	wire, err := pinned(bin, "wire_probe", "c6a32172d1d1c85b5f9d0fc9d08fb8009373056dacd6ef27618e9d90045d6ad2")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "rattler-bench-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	b := block()
	want := bytes.Repeat([]byte{'R'}, size)
	fmt.Fprintf(os.Stderr, "block=%x decoded=%x\n", sha256.Sum256(b), sha256.Sum256(want))
	if err := os.WriteFile(filepath.Join(dir, "input"), b, 0600); err != nil {
		return err
	}
	var lzTimes, aclTimes []float64
	fmt.Println("phase,round,lz4_ns,lz4_maxrss_kib,acl_ns,acl_maxrss_kib")
	for i := 0; i < warmups+samples; i++ {
		start := time.Now()
		rss, err := run(dir, decode, 0, "input", "output", strconv.Itoa(size))
		lzNS := time.Since(start).Nanoseconds()
		if err != nil {
			return err
		}
		output := filepath.Join(dir, "output")
		got, err := os.ReadFile(output)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, want) {
			return errors.New("incorrect decoded output")
		}
		if err := os.Remove(output); err != nil {
			return err
		}
		var peak int64
		start = time.Now()
		for j := 0; j < pairs; j++ {
			a, err := run(dir, acl, 0)
			if err != nil {
				return err
			}
			w, err := run(dir, wire, 70)
			if err != nil {
				return err
			}
			peak = max(peak, a, w)
		}
		aclNS := time.Since(start).Nanoseconds()
		phase, round := "warmup", i+1
		if i >= warmups {
			phase, round = "sample", i+1-warmups
			lzTimes = append(lzTimes, float64(lzNS))
			aclTimes = append(aclTimes, float64(aclNS))
		}
		fmt.Printf("%s,%d,%d,%d,%d,%d\n", phase, round, lzNS, rss, aclNS, peak)
	}
	summary("lz4", lzTimes)
	summary("acl", aclTimes)
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: 12-bench BIN_DIR")
		os.Exit(2)
	}
	bin, err := filepath.Abs(os.Args[1])
	if err == nil {
		err = measure(bin)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
