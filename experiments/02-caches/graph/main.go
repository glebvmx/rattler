// SPDX-License-Identifier: Apache-2.0

// Project configured RattleVerdict inputs onto the cache directories read
// by the independent rechecker. Run in QA, never in the kernel sandbox.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"
	"regexp"
	"strings"
)

const verified = "compiler/cli/verified"

type action struct {
	TargetID  json.Number
	Mnemonic  string
	Arguments []string
}

type target struct {
	ID    json.Number
	Label string
}

type graph struct {
	Actions []action
	Targets []target
}

// Only these three programs have a pinned replay policy.
// Their ordinary compiler logic caches extend the checked Linux logic.
func (g graph) plan(program string) ([]string, error) {
	list := []string{"bazel/checked_linux_logic"}
	logic := list[0]
	switch program {
	case verified:
		logic = "compiler/logic"
		list = append(list, "compiler/backend_logic", "compiler/front_logic", logic)
	case "tests/programs/boxes", "tests/programs/bare":
	default:
		return nil, fmt.Errorf("unsupported recheck program %q", program)
	}

	labels := make(map[json.Number]string)
	for _, t := range g.Targets {
		if t.ID == "" || t.Label == "" || labels[t.ID] != "" {
			return nil, fmt.Errorf("invalid or duplicate target %q", t.Label)
		}
		labels[t.ID] = t.Label
	}
	name := path.Base(program)
	root := program + "/" + name
	label := "//" + program + ":" + name
	var args []string
	for _, a := range g.Actions {
		if a.Mnemonic != "RattleVerdict" || labels[a.TargetID] == "" {
			return nil, fmt.Errorf("unexpected action %q on target %q", a.Mnemonic, a.TargetID)
		}
		if labels[a.TargetID] == label {
			if args != nil || len(a.Arguments) < 2 || a.Arguments[1] != "verdict" {
				return nil, fmt.Errorf("ambiguous or malformed verdict on %s", label)
			}
			args = a.Arguments
		}
	}
	if args == nil {
		return nil, fmt.Errorf("no configured verdict for %s", label)
	}

	// The stand uses the checked-off configuration with the separately
	// pinned compiler. Reject cross-configuration and nonlocal operands.
	prefix, ok := strings.CutSuffix(args[0], "/rattle")
	if !ok || !bin.MatchString(prefix) {
		return nil, fmt.Errorf("unrecognized compiler path %q", args[0])
	}
	prefix += "/"
	options := map[string]string{
		"--crate-name":    name,
		"--output":        prefix + root + ".verdict",
		"--checked-logic": prefix + logic,
	}
	for i, arg := range args {
		switch arg {
		case "--crate-name", "--output", "--checked-logic":
			if i+1 == len(args) || options[arg] == "" || args[i+1] != options[arg] {
				return nil, fmt.Errorf("unexpected %s for %s", arg, label)
			}
			delete(options, arg)
		case "--axiom":
			return nil, fmt.Errorf("unexpected axiom on %s", label)
		}
	}
	if len(options) != 0 {
		return nil, fmt.Errorf("incomplete verdict options for %s", label)
	}

	// proofs.bzl places proof.theorems at the end, in depset postorder.
	// The entry for a sliced library is the theorem, even when a stale
	// typing cache happens to exist beside it. A binary checks its own
	// contracts and types as part of the theorem and verdict respectively.
	linked := false
	seen := map[string]bool{}
	for i, arg := range args {
		step := path.Ext(arg)
		if step != ".typing" && step != ".theorem" {
			if linked {
				return nil, fmt.Errorf("unexpected operand after linked proofs %q", arg)
			}
			continue
		}
		linked = true
		own, ok := strings.CutPrefix(strings.TrimSuffix(arg, step), prefix)
		if !ok || seen[own] || (own != root && !crate.MatchString(own)) {
			return nil, fmt.Errorf("unexpected or duplicate proof %q", arg)
		}
		seen[own] = true
		if own == root {
			if i != len(args)-1 || step != ".theorem" {
				return nil, fmt.Errorf("expected the program theorem last")
			}
			list = append(list, own+".theorem.cache", own+".verdict.cache")
			continue
		}
		list = append(list, own+".contracts.cache", own+".theorem.cache")
		if step == ".typing" {
			list = append(list, own+".typing.cache")
		}
	}
	if !seen[root] || !seen["library/core/core"] {
		return nil, fmt.Errorf("incomplete proof list for %s", label)
	}
	return list, nil
}

var (
	bin   = regexp.MustCompile(`^bazel-out/[a-zA-Z0-9][-+._a-zA-Z0-9]*/bin$`)
	crate = regexp.MustCompile(`^(compiler|library)/([-_a-zA-Z0-9]+/)+[-_a-zA-Z0-9]+$`)
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: cache-plan PROGRAM verdict.json")
	}
	data, err := os.ReadFile(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	var g graph
	if err := json.Unmarshal(data, &g); err != nil {
		log.Fatal(err)
	}
	list, err := g.plan(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if _, err := fmt.Fprintln(os.Stdout, strings.Join(list, "\n")); err != nil {
		log.Fatal(err)
	}
}
