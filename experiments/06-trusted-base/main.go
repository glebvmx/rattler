// SPDX-License-Identifier: Apache-2.0

// Check the PR's explanation with the base revision's policy. Independent
// review of the exact head is a separate required status after CI.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func trusted(path string) bool {
	switch path {
	case "AGENTS.md", "CLAUDE.md", "LICENSE", "NOTICE", ".github/CODEOWNERS",
		"experiments/go.mod", "experiments/go.sum":
		return true
	}
	for _, dir := range []string{
		"antt", "rattle", "x86-model", "skills", "ci", ".github/workflows",
		".github/actions", "experiments/06-trusted-base",
	} {
		if path == dir || strings.HasPrefix(path, dir+"/") {
			return true
		}
	}
	return strings.HasPrefix(path, "experiments/") && strings.HasSuffix(strings.ToLower(path), ".patch")
}

var (
	commit      = regexp.MustCompile("^[0-9a-f]{40}$")
	heading     = regexp.MustCompile(`^#{1,6}([ \t]|$)`)
	tcb         = regexp.MustCompile(`(?i)\b(tcb|trusted (computing )?base)\b`)
	placeholder = regexp.MustCompile(`(?i)\b(todo|tbd|fixme)\b`)
	words       = regexp.MustCompile(`\p{L}+`)
)

// Process each comment delimiter in order without interpreting its contents.
func commentOpen(line string, open bool) bool {
	for {
		mark := "<!--"
		if open {
			mark = "-->"
		}
		_, rest, ok := strings.Cut(line, mark)
		if !ok {
			return open
		}
		line, open = rest, !open
	}
}

// A deliberately narrow format for prose. The reviewer judges the argument.
func explained(body string) bool {
	var text strings.Builder
	var fence string
	found, comment := false, false
	for _, raw := range strings.Split(body, "\n") {
		if comment {
			comment = commentOpen(raw, true)
			continue
		}
		// Four columns of indentation cannot close a Markdown fence.
		left := strings.TrimLeft(raw, " ")
		if len(raw)-len(left) > 3 || strings.HasPrefix(left, "\t") {
			continue
		}
		line := strings.TrimRight(left, " \t\r")
		if fence != "" {
			if strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		// A heading ends this section even if the rest of the heading
		// contains a comment. Never use prose from another section.
		if found && heading.MatchString(line) {
			break
		}
		if line == "## Soundness" {
			found = true
			continue
		}
		// Quoted text cannot open a comment or a fenced example.
		if strings.HasPrefix(line, ">") {
			continue
		}
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			info := strings.TrimLeft(line, line[:1])
			if line[0] == '`' && strings.Contains(info, "`") {
				return false
			}
			fence = line[:len(line)-len(info)]
			continue
		}
		if strings.Contains(line, "<!--") {
			comment = commentOpen(line, false)
			continue
		}
		if found {
			text.WriteString(line)
			text.WriteByte(' ')
		}
	}
	s := text.String()
	return tcb.MatchString(s) && !placeholder.MatchString(s) && len(words.FindAllStringIndex(s, 6)) == 6
}

type event struct {
	Repository struct {
		ID int64
	}
	PR struct {
		Base, Head struct{ SHA string }
		Body       string
	} `json:"pull_request"`
}

func check(root string, payload []byte, base, head string) error {
	var e event
	if json.Unmarshal(payload, &e) != nil || e.Repository.ID != 1520372976 ||
		!commit.MatchString(base) || !commit.MatchString(head) ||
		base != e.PR.Base.SHA || head != e.PR.Head.SHA {
		return errors.New("wrong repository, invalid event or mismatched PR revisions")
	}
	// Treat a rename as deletion plus addition so both paths are judged.
	// Inspect trees directly, including names with newlines. Never load PR code.
	cmd := exec.Command("git", "--no-replace-objects", "diff", "--name-only", "-z",
		"--no-renames", "--no-ext-diff", "--no-textconv", "--ignore-submodules=none", base, head, "--")
	cmd.Dir = root
	names, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("cannot compare base and head: %w", err)
	}
	for _, path := range strings.Split(string(names), "\x00") {
		if trusted(path) {
			if !explained(e.PR.Body) {
				return errors.New("add a ## Soundness section explaining the effect on the TCB")
			}
			break
		}
	}
	return nil
}

func run() error {
	root := os.Getenv("GITHUB_WORKSPACE")
	if len(os.Args) != 3 || root == "" || os.Getenv("GITHUB_EVENT_NAME") != "pull_request" {
		return errors.New("expected a pull_request event, workspace and base and head SHAs")
	}
	payload, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil {
		return err
	}
	return check(root, payload, os.Args[1], os.Args[2])
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
