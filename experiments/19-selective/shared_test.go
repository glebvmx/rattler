// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestSharedInput(t *testing.T) {
	raw, err := os.ReadFile("testdata/shared-paths.json")
	if err != nil {
		t.Fatal(err)
	}
	chosen, err := selection(raw)
	if err != nil || len(chosen) != 10 {
		t.Fatalf("selection %v: %v", chosen, err)
	}

	// Each label occurs once in this fixture. ruleInput carries labels,
	// not configuration IDs. The event check below uses full test IDs.
	var query struct {
		Results []struct {
			Target struct {
				SourceFile struct{ Name string }
				Rule       struct {
					Name      string
					RuleInput []string
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &query); err != nil {
		t.Fatal(err)
	}
	const root = "//tests/language/futures/"
	const library = root + "tasks:tasks"
	const source = root + "tasks:src/lib.rt"
	inputs := map[string][]string{}
	foundSource := false
	for _, r := range query.Results {
		if r.Target.SourceFile.Name == source {
			foundSource = true
			continue
		}
		rule := r.Target.Rule
		if _, exists := inputs[rule.Name]; exists || rule.Name == "" {
			t.Fatalf("missing or duplicate rule label %q", rule.Name)
		}
		inputs[rule.Name] = rule.RuleInput
	}
	edge := func(from, to string) {
		t.Helper()
		if !slices.Contains(inputs[from], to) {
			t.Fatalf("%s has no input %s", from, to)
		}
	}
	testEdge := func(label, dep string) {
		t.Helper()
		if chosen[label] == "" {
			t.Fatalf("missing configured test %s", label)
		}
		edge(label, dep)
	}
	if !foundSource {
		t.Fatal("missing shared source")
	}
	edge(library, source)
	testEdge(root+"tasks:no_allocator_test", library)
	for _, name := range []string{"app", "returned", "sizes"} {
		program := root + name + ":" + name
		edge(program, library)
		edge(program+".baseline", library)
		testEdge(program+"_test", program)
		testEdge(program+"_interpreter_test", program)
		testEdge(program+".baseline_test", program+".baseline")
	}

	events, err := os.Open("testdata/shared-events.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer events.Close()
	if err := verify(events, chosen); err != nil {
		t.Fatal(err)
	}
}
