// SPDX-License-Identifier: Apache-2.0

// Join a Bazel rule inventory with the retained proof-suite results.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
)

const (
	proofLogSHA256  = "15e5c325bd83fb350b6bfd44cf771db9e66da2b4612b5ef8112b028422a10990"
	inventorySHA256 = "95705924de6bdf5ac17a7e62e6542373008385d3b6f7bce5dc5a22955bca6f93"
)

type attribute struct {
	Name, Type, StringValue string
	BooleanValue            *bool
	StringListValue         []string
}

type target struct {
	Class         string            `json:"class"`
	Proved        *bool             `json:"proved,omitempty"`
	ProvesOnBuild *bool             `json:"proves_on_build,omitempty"`
	Manual        bool              `json:"manual"`
	Unproved      []string          `json:"unproved,omitempty"`
	Axioms        []string          `json:"axioms,omitempty"`
	Tests         map[string]string `json:"tests,omitempty"`
	Status        string            `json:"status,omitempty"`
}

type link struct {
	Class string `json:"class"`
	Label string `json:"label"`
}

type inventory struct {
	Targets map[string]*target `json:"targets"`
	Links   map[string]link    `json:"links"`
}

func query(r io.Reader) (inventory, error) {
	q := inventory{map[string]*target{}, map[string]link{}}
	decode := json.NewDecoder(r)
	seen := map[string]bool{}
	for {
		var row struct {
			Type string
			Rule struct {
				Name, RuleClass string
				Attribute       []attribute
			}
		}
		if err := decode.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			return q, err
		}
		name, class := row.Rule.Name, row.Rule.RuleClass
		if row.Type != "RULE" || name == "" || class == "" || seen[name] {
			return q, fmt.Errorf("invalid or duplicate query rule %q", name)
		}
		seen[name] = true
		a := map[string]attribute{}
		for _, attr := range row.Rule.Attribute {
			if _, ok := a[attr.Name]; ok {
				return q, fmt.Errorf("duplicate %q on %s", attr.Name, name)
			}
			a[attr.Name] = attr
		}
		switch class {
		case "_theorem_test", "_verdict_test":
			ref := a["crate"]
			if class == "_verdict_test" {
				ref = a["program"]
			}
			if ref.Type != "LABEL" || ref.StringValue == "" {
				return q, fmt.Errorf("missing test subject for %s", name)
			}
			q.Links[name] = link{class, ref.StringValue}
			continue
		case "_library":
			// AnTT's standalone libraries use the same rule name.
			if a["project"].Type == "LABEL" && a["folder"].Type == "STRING" {
				continue
			}
		case "_binary", "_conditional_binary", "_hosted_binary":
		default:
			continue
		}

		t := &target{
			Class:         class,
			Proved:        a["proved"].BooleanValue,
			ProvesOnBuild: a["proves_on_build"].BooleanValue,
			Manual:        slices.Contains(a["tags"].StringListValue, "manual"),
			Unproved:      a["unproved"].StringListValue,
			Axioms:        a["axioms"].StringListValue,
			Tests:         map[string]string{},
		}
		if class != "_hosted_binary" && (t.Proved == nil || a["proved"].Type != "BOOLEAN" ||
			a["unproved"].Type != "STRING_LIST" || a["axioms"].Type != "STRING_LIST") {
			return q, fmt.Errorf("incomplete proof attributes on %s", name)
		}
		if (class == "_library" || class == "_binary") && (t.ProvesOnBuild == nil || a["proves_on_build"].Type != "BOOLEAN") {
			return q, fmt.Errorf("missing proves_on_build on %s", name)
		}
		q.Targets[name] = t
	}
	if len(q.Targets) == 0 || len(q.Links) == 0 {
		return q, fmt.Errorf("no targets or no direct proof tests")
	}
	return q, nil
}

// Compare the target declarations and test links before attaching evidence.
// json.Marshal orders map keys and the projection excludes Bazel's location.
func (q inventory) verify() error {
	projection, err := json.Marshal(q)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(projection)) != inventorySHA256 {
		return fmt.Errorf("query does not match the control A inventory")
	}
	return nil
}

func results(data []byte) (map[string]string, error) {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != proofLogSHA256 {
		return nil, fmt.Errorf("unexpected proof log, see ci/stand/upstream.sha256")
	}
	passed := map[string]string{}
	pattern := regexp.MustCompile(`(?m)^(//\S+) +(\(cached\) )?PASSED in [0-9.]+s$`)
	cached := 0
	for _, m := range pattern.FindAllSubmatch(data, -1) {
		name := string(m[1])
		if passed[name] != "" {
			return nil, fmt.Errorf("duplicate result for %s", name)
		}
		passed[name] = "passed"
		if len(m[2]) > 0 {
			passed[name] = "cached"
			cached++
		}
	}
	if len(passed) != 307 || cached != 3 {
		return nil, fmt.Errorf("expected 304 fresh test results and 3 cached")
	}
	return passed, nil
}

func (t *target) status() string {
	if t.Class == "_hosted_binary" || !*t.Proved {
		return "excluded"
	}
	cached := false
	for _, result := range t.Tests {
		if result == "passed" {
			switch {
			case len(t.Unproved) > 0:
				return "partial"
			case t.Class == "_conditional_binary" || len(t.Axioms) > 0:
				return "conditional"
			default:
				return "direct_pass"
			}
		}
		cached = cached || result == "cached"
	}
	if cached {
		return "cached"
	}
	return "unverified"
}

func (q inventory) summarize(passed map[string]string) (map[string]int, []string, error) {
	for test, ref := range q.Links {
		t := q.Targets[ref.Label]
		if t == nil || (ref.Class == "_theorem_test") != (t.Class == "_library") {
			return nil, nil, fmt.Errorf("unresolved or incompatible %s subject %s", test, ref.Label)
		}
		t.Tests[test] = "absent"
		if result, ok := passed[test]; ok {
			t.Tests[test] = result
		}
	}
	var other []string
	for test := range passed {
		if _, ok := q.Links[test]; !ok {
			other = append(other, test)
		}
	}
	slices.Sort(other)
	counts := map[string]int{}
	for _, t := range q.Targets {
		t.Status = t.status()
		counts[t.Status]++
	}
	return counts, other, nil
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: go run main.go query.jsonl results/proofs.log")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	q, err := query(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}
	if err := q.verify(); err != nil {
		log.Fatal(err)
	}
	data, err := os.ReadFile(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	passed, err := results(data)
	if err != nil {
		log.Fatal(err)
	}
	counts, other, err := q.summarize(passed)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"inventory_sha256": inventorySHA256, "proof_log_sha256": proofLogSHA256,
		"counts": counts, "other_tests": other, "targets": q.Targets,
	}); err != nil {
		log.Fatal(err)
	}
}
