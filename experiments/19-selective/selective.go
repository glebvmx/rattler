// SPDX-License-Identifier: Apache-2.0

// Check the bounded Qedran forward-path experiment. Read Bazel jsonproto,
// then optionally require a successful, uncached local run for every test.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strings"
)

func selection(raw []byte) (map[string]string, error) {
	var query struct {
		Results []struct {
			Target struct {
				Rule struct{ Name, RuleClass string }
			}
			Configuration struct{ Checksum string }
		}
	}
	if err := json.Unmarshal(raw, &query); err != nil {
		return nil, err
	}
	chosen := map[string]string{}
	for _, r := range query.Results {
		rule := r.Target.Rule
		if !strings.HasSuffix(rule.RuleClass, "_test") {
			continue
		}
		id := r.Configuration.Checksum
		if b, err := hex.DecodeString(id); err != nil || len(b) != 32 || !strings.HasPrefix(rule.Name, "//") || chosen[rule.Name] != "" {
			return nil, fmt.Errorf("invalid or repeated configured test %q", rule.Name)
		}
		chosen[rule.Name] = id
	}
	if len(chosen) == 0 {
		return nil, fmt.Errorf("no configured tests")
	}
	return chosen, nil
}

type testID struct {
	Label               string
	Configuration       struct{ ID string }
	Run, Shard, Attempt int
}

type event struct {
	ID struct {
		TestResult, TestSummary *testID
		BuildFinished           *struct{}
	}
	TestResult struct {
		Status        string
		CachedLocally bool
		ExecutionInfo struct {
			CachedRemotely bool
			Strategy       string
		}
	}
	TestSummary struct {
		OverallStatus                               string
		TotalRunCount, TotalNumCached, AttemptCount int
	}
	Finished struct {
		OverallSuccess bool
		ExitCode       struct{ Name string }
	}
}

func verify(stream io.Reader, chosen map[string]string) error {
	dec := json.NewDecoder(stream)
	results, summaries := map[string]bool{}, map[string]bool{}
	finished := false
	for {
		var e event
		err := dec.Decode(&e)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if id := e.ID.TestResult; id != nil {
			r := e.TestResult
			if chosen[id.Label] == "" || id.Configuration.ID != chosen[id.Label] || results[id.Label] ||
				id.Run != 1 || id.Shard != 1 || id.Attempt != 1 || r.Status != "PASSED" || r.CachedLocally || r.ExecutionInfo.CachedRemotely || r.ExecutionInfo.Strategy != "processwrapper-sandbox" {
				return fmt.Errorf("unexpected, duplicate or non-local test result for %q", id.Label)
			}
			results[id.Label] = true
		}
		if id := e.ID.TestSummary; id != nil {
			s := e.TestSummary
			if chosen[id.Label] == "" || id.Configuration.ID != chosen[id.Label] || summaries[id.Label] ||
				s.OverallStatus != "PASSED" || s.TotalRunCount != 1 || s.TotalNumCached != 0 || s.AttemptCount != 1 {
				return fmt.Errorf("unexpected or invalid summary for %q", id.Label)
			}
			summaries[id.Label] = true
		}
		if e.ID.BuildFinished != nil {
			if finished || !e.Finished.OverallSuccess || e.Finished.ExitCode.Name != "SUCCESS" {
				return fmt.Errorf("unexpected build exit")
			}
			finished = true
		}
	}
	if !finished || len(chosen) == 0 || len(results) != len(chosen) || len(summaries) != len(chosen) {
		return fmt.Errorf("incomplete run: %d selected, %d results, %d summaries, finished=%t", len(chosen), len(results), len(summaries), finished)
	}
	return nil
}

func main() {
	if len(os.Args) != 2 && len(os.Args) != 3 {
		log.Fatal("usage: selective paths.json [events.jsonl]")
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	chosen, err := selection(raw)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 3 {
		f, err := os.Open(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := verify(f, chosen); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d configured tests verified\n", len(chosen))
		return
	}
	var labels []string
	for name := range chosen {
		labels = append(labels, name)
	}
	sort.Strings(labels)
	for _, name := range labels {
		fmt.Println(name)
	}
}
