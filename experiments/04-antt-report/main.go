// SPDX-License-Identifier: Apache-2.0

// Compare the two AnTT project commands on small, known inputs.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const anttSHA256 = "a3e5b8964a827af278d92a51187696cc14af0eaa1f309ee659bd1c45540f8469"

type example struct {
	dir, verdict string
	exit         int
}

var examples = []example{
	{"identity", "accepted", 0},
	{"wrong", "rejected:user", 1},
	{"hole", "rejected:user", 1},
	{"identity", "step-limit", 3},
}

// Only read the project report fields needed for these single-module fixtures.
type report struct {
	Exit         *int `json:"exit_status"`
	Verdict      string
	Caught       []json.RawMessage
	CacheFailure json.RawMessage `json:"cache_write_failure"`
	Libraries    []struct {
		Name       string
		Own        []string          `json:"own_modules"`
		Reached    []string          `json:"reached_modules"`
		NotChecked json.RawMessage   `json:"not_checked"`
		BadFiles   []json.RawMessage `json:"files_that_are_no_modules"`
	}
	Trust struct {
		Clean   bool
		Assumed []json.RawMessage
		Native  []json.RawMessage `json:"native_extensions"`
		OnTrust []json.RawMessage `json:"on_trust_by_module"`
	}
	Modules []struct {
		Name          string
		Verdict       string
		Stopped       json.RawMessage
		KernelChecked bool `json:"kernel_checked"`
		Elaborated    bool `json:"elaborated_this_run"`
		Counts        map[string]*int
		Declarations  []struct {
			Name, Status string
			Assumed      bool
			Errors       []struct{ Kind, Limit string }
		} `json:"declaration_reports"`
	}
}

func compare(want example, checkExit, reportExit int, document []byte) error {
	if checkExit != want.exit || reportExit != want.exit {
		return fmt.Errorf("check=%d report=%d, expected both %d", checkExit, reportExit, want.exit)
	}
	var r report
	if err := json.Unmarshal(document, &r); err != nil {
		return fmt.Errorf("missing or malformed project report: %w", err)
	}
	if r.Exit == nil || *r.Exit != reportExit || r.Verdict != want.verdict {
		return fmt.Errorf("inconsistent project report, expected %s and status %d", want.verdict, reportExit)
	}
	if r.Caught == nil || len(r.Caught) != 0 || len(r.Modules) != 1 {
		return fmt.Errorf("expected one module and no caught failures")
	}
	if len(r.Libraries) != 1 || string(r.CacheFailure) != "null" {
		return fmt.Errorf("expected one library and no cache error")
	}
	lib := r.Libraries[0]
	if lib.Name != want.dir || string(lib.NotChecked) != "null" ||
		lib.BadFiles == nil || len(lib.BadFiles) != 0 || lib.Reached == nil || len(lib.Reached) != 0 ||
		len(lib.Own) != 1 || lib.Own[0] != want.dir {
		return fmt.Errorf("unexpected library scope or diagnostics")
	}
	m := r.Modules[0]
	if string(m.Stopped) != "null" {
		return fmt.Errorf("module stopped or missing stopped field")
	}
	if m.Name != want.dir || m.Verdict != want.verdict {
		return fmt.Errorf("unexpected module %q or verdict %q", m.Name, m.Verdict)
	}
	t := r.Trust
	if !t.Clean || t.Assumed == nil || len(t.Assumed) != 0 ||
		t.Native == nil || len(t.Native) != 0 || t.OnTrust == nil || len(t.OnTrust) != 0 {
		return fmt.Errorf("missing or unexpected trust information")
	}
	if !m.Elaborated || m.KernelChecked != (want.verdict == "accepted") || m.Declarations == nil {
		return fmt.Errorf("unexpected elaboration, kernel or declaration report")
	}
	counts := map[string]int{
		"admitted": 0, "admitted_by_signature": 0, "axioms": 0, "errors_outside": 0,
		"rejected": 0, "undetermined": 0, "with_holes": 0,
	}
	switch want.verdict {
	case "accepted":
		counts["admitted"] = 1
		if len(m.Declarations) != 0 {
			return fmt.Errorf("unexpected diagnostic on accepted example")
		}
	case "rejected:user", "step-limit":
		if len(m.Declarations) != 1 {
			return fmt.Errorf("expected one declaration report")
		}
		d := m.Declarations[0]
		if d.Name != "keep" || d.Assumed || d.Errors == nil {
			return fmt.Errorf("unexpected declaration or missing errors")
		}
		if want.dir == "hole" {
			counts["with_holes"] = 1
			if d.Status != "has-holes" || len(d.Errors) != 0 {
				return fmt.Errorf("expected only a hole in keep")
			}
		} else {
			counts["rejected"] = 1
			kind, limit := "TypeMismatch", ""
			if want.verdict == "step-limit" {
				kind, limit = "ResourceLimit", "steps"
			}
			if d.Status != "rejected" || len(d.Errors) != 1 || d.Errors[0].Kind != kind || d.Errors[0].Limit != limit {
				return fmt.Errorf("expected only %s in keep", kind)
			}
		}
	default:
		return fmt.Errorf("unsupported verdict %q", want.verdict)
	}
	if len(m.Counts) != len(counts) {
		return fmt.Errorf("unexpected diagnostic counters")
	}
	for key, n := range counts {
		if got := m.Counts[key]; got == nil || *got != n {
			return fmt.Errorf("expected %s count %d", key, n)
		}
	}
	return nil
}

func run(antt, command string, ex example) (int, []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := []string{command, "--no-cache", "-j", "1"}
	if ex.verdict == "step-limit" {
		args = append(args, "--step-limit", "1")
	}
	cmd := exec.CommandContext(ctx, antt, append(args, ".")...)
	cmd.Dir = filepath.Join("fixtures", ex.dir)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	failed, exited := err.(*exec.ExitError)
	if ctx.Err() != nil || (err != nil && (!exited || !failed.Exited())) {
		log.Fatalf("%s %s did not complete: %v", ex.dir, command, err)
	}
	return cmd.ProcessState.ExitCode(), out
}

func main() {
	if len(os.Args) != 2 || !filepath.IsAbs(os.Args[1]) {
		log.Fatal("usage: go run main.go /absolute/path/to/control-A/antt")
	}
	antt := os.Args[1]
	f, err := os.Open(antt)
	if err != nil {
		log.Fatal(err)
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	if f.Close() != nil || err != nil || fmt.Sprintf("%x", h.Sum(nil)) != anttSHA256 {
		log.Fatal("cannot verify the AnTT executable against control A")
	}
	for _, ex := range examples {
		checkExit, _ := run(antt, "check", ex)
		reportExit, doc := run(antt, "report", ex)
		if err := compare(ex, checkExit, reportExit, doc); err != nil {
			log.Fatalf("%s: %v", ex.dir, err)
		}
		fmt.Printf("%s check=%d report=%d verdict=%s\n", ex.dir, checkExit, reportExit, ex.verdict)
	}
}
