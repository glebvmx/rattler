// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const reason = "## Soundness\nThe compiler and its TCB are unchanged. The stand checks both verifiers."

func TestPaths(t *testing.T) {
	for _, path := range []string{
		"ci/baseline.go", ".github/workflows/test.yml", ".github/actions/check/action.yml",
		"antt/kernels/main", "rattle/compiler/BUILD.bazel", "x86-model/README.md",
		"experiments/06-trusted-base/main.go", "experiments/go.mod", "LICENSE",
		"experiments/one.patch", "experiments/folder/sub\nname/one.PATCH",
	} {
		if !trusted(path) {
			t.Errorf("missed %q", path)
		}
	}
	for _, path := range []string{"README.md", "cider/test", "docs/ci/notes", "experiments/one.patch.md"} {
		if trusted(path) {
			t.Errorf("unexpected match for %q", path)
		}
	}
}

func TestSectionBoundary(t *testing.T) {
	for level := 1; level <= 6; level++ {
		for _, suffix := range []string{" Tests", " Tests <!-- note -->", " <!-- note -->", "\tTests <!-- note -->", ""} {
			next := strings.Repeat("#", level) + suffix
			outside := "\n   " + next + "\nThis change keeps the existing TCB unchanged."
			if explained("## Soundness\n" + outside) {
				t.Errorf("borrowed prose from %q", next)
			}
			if !explained(reason + outside + " TODO") {
				t.Errorf("borrowed a placeholder from %q", next)
			}
		}
	}
}

func TestCommentBoundaries(t *testing.T) {
	for _, prefix := range []string{
		"<!-- first --> <!-- second -->",
		"<!-- first\n--> <!-- second -->",
		"<!-- first --> <!-- second\n-->",
		"<!-- first --> <!-- second --> <!-- third -->",
		"> <!--",
	} {
		if !explained(prefix + "\n" + reason) {
			t.Errorf("hid soundness after %q", prefix)
		}
	}
	for _, quote := range []string{"> <!--", "  >> <!--", "> <!-- a --> <!-- b"} {
		if explained("## Soundness\n" + quote + "\n## Tests\n-->\nThis change preserves the existing TCB.") {
			t.Errorf("borrowed prose following %q", quote)
		}
	}
}

func TestProse(t *testing.T) {
	for _, body := range []string{
		"~~~go\ncode\n   ~~~  \n" + reason,
		reason, "## Details\r\nAn experiment.\r\n## Soundness\r\n" +
			"<!-- guidance -->\r\nThis change keeps the trusted computing base intact.\r\n## Tests",
	} {
		if !explained(body) {
			t.Errorf("rejected %q", body)
		}
	}
	for _, body := range []string{
		"", "## Soundness", "## Soundness\nTCB unchanged.", "### Soundness\nThis change preserves the existing TCB.",
		"## Soundness\n<!--\nDescribe what happens to the TCB.\n-->",
		"## Soundness\n<!-- more -->\n## Tests\nThis test preserves the current TCB.",
		"## Soundness\nTODO describe what happens to the TCB.",
		"## Soundness\nThis description never mentions the required topic.",
		"## Soundness\n> Explain how the changes affect the TCB.",
		"## Soundness\n    Explain how the changes affect the TCB.",
		"<!-- " + reason + " -->", "```md\n" + reason + "\n```",
		"## Soundness\n~~~\nExplain how the changes affect the TCB.\n~~~",
		"~~~\n~~~<!-- still code -->\n" + reason + "\n~~~",
		"```md\n```<!-- comment -->\n" + reason + "\n```",
		"## Soundness\n~~~\n~~~<!-- comment -->\nThe compiler TCB remains exactly the same.\n~~~",
		"<!-- first --> <!-- second\n" + reason + "\n-->",
		"<!--\n~~~\n" + reason + "\n~~~\n-->",
		"~~~go\n    ~~~\n" + reason + "\n~~~",
		"```go\n  \t```\n" + reason + "\n```",
		"## Soundness\n~~~\n    ~~~\nThis change preserves the existing TCB.\n~~~",
		"## Soundness\n  \tThis change preserves the existing TCB.",
	} {
		if explained(body) {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestReviewDiff(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %s", args, output)
		}
		return strings.TrimSpace(string(output))
	}
	tree := func() string {
		git("add", "-A")
		return git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
			"commit-tree", git("write-tree"), "-m", "fixture")
	}
	git("init", "-q")
	empty := tree()
	if err := os.WriteFile(filepath.Join(root, "safe"), []byte("same"), 0600); err != nil {
		t.Fatal(err)
	}
	plain := tree()
	if err := os.Mkdir(filepath.Join(root, "ci"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(root, "safe"), filepath.Join(root, "ci", "name\nwith whitespace")); err != nil {
		t.Fatal(err)
	}
	guarded := tree()
	for _, tc := range []struct {
		name, base, head, body string
		pass                   bool
	}{
		{"ordinary", empty, plain, "", true},
		{"rename in", plain, guarded, "", false},
		{"rename out", guarded, plain, "", false},
		{"deletion", guarded, empty, "", false},
		{"explained deletion", guarded, empty, reason, true},
		{"missing commit", strings.Repeat("a", 40), plain, reason, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var e event
			e.Repository.ID = 1520372976
			e.PR.Base.SHA, e.PR.Head.SHA, e.PR.Body = tc.base, tc.head, tc.body
			payload, err := json.Marshal(e)
			if err != nil {
				t.Fatal(err)
			}
			if err := check(root, payload, tc.base, tc.head); (err == nil) != tc.pass {
				t.Fatalf("unexpected result %v", err)
			}
			if check(root, payload, tc.head, tc.base) == nil {
				t.Fatal("accepted an event for different revisions")
			}
		})
	}
}
