// SPDX-License-Identifier: Apache-2.0

// Stage the reviewed Rattler changes in a fresh upstream checkout.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const upstream = "3237c1496bb7566637d2bacf51c67d8c984d4e56"

type change struct{ patch, tree string }

var profile = []change{
	{"01-recheck/candidate.patch", "d204d08ab6a7445d200cb21eb6484e2913d3d8b7"},
	{"02-caches/graph/candidate.patch", "e17b835298c643df3d648feee5a9455ef049cf49"},
	{"07-from-mut/candidate.patch", "ad8a54a0f1b2c86bd6bcc18c708bb2aab7eb74a1"},
	{"08-as-mut-slice/candidate.patch", "23c058c4cb97310477f1db0296e625855709c1c0"},
	{"09-fill-with/candidate.patch", "38d89cfa37bd69625c386158ae068c137b0a6311"},
}

var plus = change{"11-compiler-fix/candidate.patch", "2c5a0f9d04ec4736c6e705c6a2e578acd03a5333"}

var rc2 = []change{
	{"13-includes/candidate.patch", "a9c20fb99a02c74749a171edc59df4a80ceac891"},
	{"14-fn-promotion/candidate.patch", "0b8caa8b896fc69d02247e559cad8c463ae6338d"},
	{"15-specialization/candidate.patch", "563b1e5546aaed5fea1824b90bed6537fed8f58b"},
	{"16-subtract/candidate.patch", "b8b2b3c427a6e3e7309cd456ff78afa415e1e11c"},
	{"17-guard-lets/candidate.patch", "0910be818f0d294300395cfba2a0c40d577af4f7"},
}

func selection(args []string) (string, []change) {
	switch {
	case len(args) == 1 && filepath.IsAbs(args[0]):
		return args[0], profile
	case len(args) == 2 && args[0] == "-rc2" && filepath.IsAbs(args[1]):
		return args[1], append(profile, rc2...)
	case len(args) == 2 && args[0] == "-plus" && filepath.IsAbs(args[1]):
		return args[1], append(append(profile, rc2...), plus)
	}
	return "", nil
}

func git(dir string, input []byte, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects"}, args...)...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(input)
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, diagnostics.String())
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

func stage(dir, base string, changes []change) (string, error) {
	if !filepath.IsAbs(dir) || len(changes) == 0 {
		return "", fmt.Errorf("need an absolute disposable checkout path and a profile")
	}
	for _, key := range []string{"GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE", "GIT_COMMON_DIR"} {
		if _, ok := os.LookupEnv(key); ok {
			return "", fmt.Errorf("unset %s", key)
		}
	}
	for _, check := range []struct {
		args []string
		want string
	}{
		{[]string{"rev-parse", "--show-prefix"}, ""},
		{[]string{"rev-parse", "HEAD"}, base},
		{[]string{"status", "--porcelain", "--ignored", "--untracked-files=all"}, ""},
	} {
		got, err := git(dir, nil, check.args...)
		if err != nil {
			return "", err
		}
		if got != check.want {
			return "", fmt.Errorf("expected a fresh checkout root at %s with no local or ignored files", base)
		}
	}
	for _, step := range changes {
		b, err := os.ReadFile(step.patch)
		if err != nil {
			return "", err
		}
		if _, err := git(dir, b, "apply", "--index", "-"); err != nil {
			return "", err
		}
		tree, err := git(dir, nil, "write-tree")
		if err != nil {
			return "", err
		}
		if tree != step.tree {
			return "", fmt.Errorf("unexpected source tree %s after %s", tree, step.patch)
		}
	}
	if _, err := git(dir, nil, "diff", "--exit-code", "--"); err != nil {
		return "", err
	}
	return changes[len(changes)-1].tree, nil
}

func main() {
	log.SetFlags(0)
	dir, changes := selection(os.Args[1:])
	if dir == "" {
		log.Fatal("from experiments: go run ./candidate [-rc2|-plus] /absolute/path/to/fresh-upstream")
	}
	tree, err := stage(dir, upstream, changes)
	if err != nil {
		log.Fatalf("%v. Do not use this checkout", err)
	}
	fmt.Println(tree)
}
