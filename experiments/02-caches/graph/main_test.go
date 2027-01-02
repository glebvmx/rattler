// SPDX-License-Identifier: Apache-2.0
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const prefix = "bazel-out/k8-fastbuild/bin/"

func example(t *testing.T) graph {
	t.Helper()
	// Both labels in package "pair" are built from the same BUILD file.
	// Only the selected, configured action determines which needs typing.
	const raw = `{
    "targets":[{"id":1,"label":"//compiler/cli/verified:verified"}],
    "actions":[{"targetId":1,"mnemonic":"RattleVerdict","arguments":[
      "bazel-out/k8-fastbuild/bin/rattle","verdict","--crate-name","verified",
      "--output","bazel-out/k8-fastbuild/bin/compiler/cli/verified/verified.verdict",
      "--checked-logic","bazel-out/k8-fastbuild/bin/compiler/logic",
      "--bodies","bazel-out/k8-fastbuild/bin/compiler/pair/left.bodies",
      "bazel-out/k8-fastbuild/bin/library/core/core.theorem",
      "bazel-out/k8-fastbuild/bin/compiler/pair/left.typing",
      "bazel-out/k8-fastbuild/bin/compiler/pair/right.theorem",
      "bazel-out/k8-fastbuild/bin/compiler/cli/verified/verified.theorem"
    ]}]
  }`
	var result graph
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestConfiguredInputs(t *testing.T) {
	g := example(t)
	plan, err := g.plan(verified)
	want := []string{
		"bazel/checked_linux_logic", "compiler/backend_logic", "compiler/front_logic", "compiler/logic",
		"library/core/core.contracts.cache", "library/core/core.theorem.cache",
		"compiler/pair/left.contracts.cache", "compiler/pair/left.theorem.cache", "compiler/pair/left.typing.cache",
		"compiler/pair/right.contracts.cache", "compiler/pair/right.theorem.cache",
		"compiler/cli/verified/verified.theorem.cache", "compiler/cli/verified/verified.verdict.cache",
	}
	if err != nil || !slices.Equal(plan, want) {
		t.Fatalf("plan = %q, %v", plan, err)
	}

	// Simulate a computed attribute selecting the other configuration.
	g.Actions[0].Arguments[11] = prefix + "compiler/pair/left.theorem"
	next, err := g.plan(verified)
	if err != nil || !slices.Equal(next, slices.Delete(want, 8, 9)) {
		t.Fatalf("configured plan = %q, %v", next, err)
	}
}

func TestProgramLibraries(t *testing.T) {
	for program, library := range map[string]string{"boxes": "arena", "bare": "bump"} {
		g := example(t)
		folder := "tests/programs/" + program
		own := folder + "/" + program
		lib := "library/" + library + "/" + library
		g.Targets[0].Label = "//" + folder + ":" + program
		g.Actions[0].Arguments = []string{
			prefix + "rattle", "verdict", "--crate-name", program,
			"--output", prefix + own + ".verdict", "--checked-logic", prefix + "bazel/checked_linux_logic",
			prefix + "library/core/core.theorem", prefix + lib + ".typing", prefix + own + ".theorem",
		}
		got, err := g.plan(folder)
		want := []string{
			"bazel/checked_linux_logic", "library/core/core.contracts.cache", "library/core/core.theorem.cache",
			lib + ".contracts.cache", lib + ".theorem.cache", lib + ".typing.cache",
			own + ".theorem.cache", own + ".verdict.cache",
		}
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%s: %q, %v", program, got, err)
		}
	}
}

func TestRefuseMalformedGraph(t *testing.T) {
	for name, change := range map[string]func(*graph){
		"ambiguous verdict": func(g *graph) { g.Actions = append(g.Actions, g.Actions[0]) },
		"duplicate id":      func(g *graph) { g.Targets = append(g.Targets, g.Targets[0]) },
		"wrong target":      func(g *graph) { g.Targets[0].Label = "//compiler/cli/rattle:rattle" },
		"missing command":   func(g *graph) { g.Actions[0].Arguments = nil },
		"wrong action":      func(g *graph) { g.Actions[0].Mnemonic = "RattlePublish" },
		"missing logic":     func(g *graph) { g.Actions[0].Arguments[6] = "--unchecked" },
		"axiom":             func(g *graph) { g.Actions[0].Arguments[8] = "--axiom" },
		"missing core":      func(g *graph) { g.Actions[0].Arguments[10] = prefix + "library/odd/odd.theorem" },
		"mixed config":      func(g *graph) { g.Actions[0].Arguments[11] = "bazel-out/other/bin/compiler/a/b.typing" },
		"traversal":         func(g *graph) { g.Actions[0].Arguments[11] = prefix + "compiler/../outside.typing" },
		"duplicate owner":   func(g *graph) { g.Actions[0].Arguments[11] = prefix + "compiler/pair/right.typing" },
		"missing program":   func(g *graph) { g.Actions[0].Arguments = g.Actions[0].Arguments[:13] },
		"typing program":    func(g *graph) { g.Actions[0].Arguments[13] = prefix + "compiler/cli/verified/verified.typing" },
		"unknown artifact":  func(g *graph) { g.Actions[0].Arguments[11] = prefix + "compiler/pair/left.other" },
	} {
		t.Run(name, func(t *testing.T) {
			g := example(t)
			change(&g)
			if _, err := g.plan(verified); err == nil {
				t.Fatal("accepted unexpected graph")
			}
		})
	}
}

func TestReplay(t *testing.T) {
	plan, err := example(t).plan(verified)
	if err != nil {
		t.Fatal(err)
	}
	data := strings.Join(plan, "\n") + "\n"
	tmp := t.TempDir()
	const script = "rattle/bootstrap/recheck/caches.sh"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(tmp, script), read("../../../"+script))
	patch := read("candidate.patch")
	apply := exec.Command("git", "apply", "--no-index", "--whitespace=error-all", "-")
	apply.Dir = tmp
	apply.Stdin = strings.NewReader(patch)
	if out, err := apply.CombinedOutput(); err != nil {
		t.Fatalf("apply: %v\n%s", err, out)
	}

	// Pin only the synthetic plan in this disposable copy.
	path := filepath.Join(tmp, script)
	line := regexp.MustCompile(`compiler/cli/verified\) pin=[a-f0-9]{64} ;;`)
	source := read(path)
	if len(line.FindAllString(source, -1)) != 1 {
		t.Fatal("expected one reviewed plan pin")
	}
	write(path, line.ReplaceAllString(source, fmt.Sprintf("compiler/cli/verified) pin=%x ;;", sha256.Sum256([]byte(data)))))
	bin := filepath.Join(tmp, "bazel-bin")
	cacheFile := filepath.Join(tmp, "query.plan")
	write(cacheFile, data)
	var want []string
	for _, name := range plan {
		if err := os.MkdirAll(filepath.Join(bin, name), 0700); err != nil {
			t.Fatal(err)
		}
		want = append(want, filepath.Join(bin, name))
	}
	// This stale directory is not an input of the configured verdict.
	if err := os.Mkdir(filepath.Join(bin, "compiler/pair/right.typing.cache"), 0700); err != nil {
		t.Fatal(err)
	}
	check := func(program, expected string) {
		t.Helper()
		cmd := exec.Command("bash", path, program)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "BIN=" + bin, "RATTLE_CACHE_PLAN=" + cacheFile}
		got, err := cmd.Output()
		if (err == nil) != (expected != "") || string(got) != expected {
			t.Fatalf("replay %q got %q, %v", program, got, err)
		}
	}
	check(verified, strings.Join(want, "\n")+"\n")
	check("other", "")
	check("tests/programs/bare", "")
	write(cacheFile, strings.Replace(data, "compiler/pair/left.typing.cache\n", "", 1))
	check(verified, "")
	write(cacheFile, strings.TrimSuffix(data, "\n"))
	check(verified, "")
	write(cacheFile, data)
	for _, i := range []int{0, 2, 8, len(want) - 1} {
		if err := os.Remove(want[i]); err != nil {
			t.Fatal(err)
		}
		check(verified, "")
		if err := os.Mkdir(want[i], 0700); err != nil {
			t.Fatal(err)
		}
	}
	// A terminal LF is part of the canonical name, even if it would
	// disappear from the output of a shell command substitution.
	for _, dir := range []string{want[len(want)-1], bin} {
		if err := os.Rename(dir, dir+"\n"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(dir+"\n", dir); err != nil {
			t.Fatal(err)
		}
		check(verified, "")
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(dir+"\n", dir); err != nil {
			t.Fatal(err)
		}
		check(verified, strings.Join(want, "\n")+"\n")
	}
	library := filepath.Join(bin, "library")
	if err := os.Rename(library, library+"-other"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(library+"-other", library); err != nil {
		t.Fatal(err)
	}
	check(verified, "")
}
