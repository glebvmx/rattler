// SPDX-License-Identifier: Apache-2.0

// Check the pinned external links in the two catalogue sections at HEAD.
// The general documentation check covers relative links and local fragments.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/url"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	owner     = "glebvmx"
	ownerID   = 40228716
	projectID = 1520372976
	host      = "https://github.com/" + owner + "/"
	start     = "<!-- catalog:begin -->"
	stop      = "<!-- catalog:end -->"
)

var (
	identifier = regexp.MustCompile("^[a-zA-Z0-9_.-]+$")
	revision   = regexp.MustCompile("^[0-9a-f]{40}$")
	lines      = regexp.MustCompile("^L([1-9][0-9]*)(-L([1-9][0-9]*))?$")
	link       = regexp.MustCompile(`\[[^\[\]\n]+\]\(([^()\s]+)\)`)
)

type project struct {
	id      int64
	head    string
	proofs  map[string]bool // evidence revision -> blob linked from the detailed catalogue
	run     int64
	runHead string // the first evidence revision names the exact CI input
	release string
	tagHead string                       // lightweight release tags may point to older commits
	stand   string                       // exact commit status context on the default branch
	files   map[string]map[string]string // revision -> path -> blob or tree
}

func manifest(data string) (map[string]*project, error) {
	header, data, _ := strings.Cut(data, "\n")
	if header != "repo\tid\thead\tevidence\trun\trelease\tstand" {
		return nil, fmt.Errorf("unexpected projects.tsv header")
	}
	results := make(map[string]*project)
	ids := make(map[int64]bool)
	for i, row := range strings.Split(strings.TrimSuffix(data, "\n"), "\n") {
		f := strings.Split(row, "\t")
		if len(f) != 7 || !identifier.MatchString(f[0]) || f[0] == "." || f[0] == ".." {
			return nil, fmt.Errorf("invalid projects.tsv row %d", i+2)
		}
		name := f[0]
		id, err := strconv.ParseInt(f[1], 10, 64)
		isCompiler := name == "rattler" || name == "qedran"
		if err != nil || id <= 0 || ids[id] || results[name] != nil || isCompiler != (id == projectID) {
			return nil, fmt.Errorf("%s: invalid or duplicate project", name)
		}
		ids[id] = true
		p := &project{
			id: id, head: f[2], release: f[5], stand: f[6],
			proofs: make(map[string]bool),
			files:  make(map[string]map[string]string),
		}
		results[name] = p
		if (p.head == "self") != (id == projectID) || (p.head != "self" && p.head != "empty" && !revision.MatchString(p.head)) {
			return nil, fmt.Errorf("%s: missing or invalid head", name)
		}
		if f[3] == "-" {
			if f[4] != "-" || p.release != "-" || p.stand != "-" {
				return nil, fmt.Errorf("%s: missing evidence revision", name)
			}
			continue
		}
		for _, sha := range strings.Split(f[3], ",") {
			_, duplicate := p.proofs[sha]
			if p.head == "empty" || !revision.MatchString(sha) || duplicate {
				return nil, fmt.Errorf("%s: invalid or repeated evidence revision", name)
			}
			p.proofs[sha] = false
		}
		if f[4] != "-" {
			p.runHead, _, _ = strings.Cut(f[3], ",")
			p.run, err = strconv.ParseInt(f[4], 10, 64)
			if err != nil || p.run <= 0 {
				return nil, fmt.Errorf("%s: invalid run ID", name)
			}
		}
		if p.release != "-" {
			p.release, p.tagHead, _ = strings.Cut(f[5], "@")
			if !identifier.MatchString(p.release) || p.release == "-" || p.release == "." || p.release == ".." || !revision.MatchString(p.tagHead) {
				return nil, fmt.Errorf("%s: invalid release tag or commit", name)
			}
		}
		if p.stand != "-" && (!revision.MatchString(p.head) || p.stand == "" || strings.TrimSpace(p.stand) != p.stand || strings.Contains(p.stand, ",")) {
			return nil, fmt.Errorf("%s: expected one stand context at a pinned head", name)
		}
	}
	if !ids[projectID] {
		return nil, fmt.Errorf("compiler repository missing from inventory")
	}
	return results, nil
}

// Parse the full document so enclosing code blocks and reference definitions
// have their real scope. The rendered destinations must match the literal
// inline links in order, including duplicates and relative links.
func checkRendered(text string, expected [][]string) error {
	cmd := exec.Command("cmark-gfm", "--to", "xml", "-e", "table", "-e", "autolink", "-e", "strikethrough")
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("cmark-gfm: %w", err)
	}
	doc := xml.NewDecoder(bytes.NewReader(out))
	active := false
	for {
		token, err := doc.Token()
		if err == io.EOF {
			return fmt.Errorf("missing rendered catalogue markers")
		}
		if err != nil {
			return err
		}
		node, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if node.Name.Local == "html_block" {
			var comment string
			if err := doc.DecodeElement(&comment, &node); err != nil {
				return err
			}
			switch strings.TrimSpace(comment) {
			case start:
				active = true
			case stop:
				if !active || len(expected) != 0 {
					return fmt.Errorf("missing rendered links or opening marker")
				}
				return nil
			}
		}
		if active && node.Name.Local == "link" {
			var destination string
			for _, attr := range node.Attr {
				if attr.Name.Local == "destination" {
					destination = attr.Value
				}
			}
			if len(expected) == 0 || destination != expected[0][1] {
				return fmt.Errorf("unexpected rendered link %q", destination)
			}
			expected = expected[1:]
		}
	}
}

// Only single-line inline links are supported here. Reject unsupported external
// destinations instead of silently skipping a URL in a different notation.
func section(text string, projects map[string]*project, detailed bool) error {
	if strings.Count(text, start) != 1 || strings.Count(text, stop) != 1 {
		return fmt.Errorf("expected one marked catalogue")
	}
	_, rest, _ := strings.Cut(text, start)
	body, _, closed := strings.Cut(rest, stop)
	if !closed || strings.TrimSpace(body) == "" {
		return fmt.Errorf("empty or unclosed catalogue")
	}
	if strings.ContainsAny(body, "\\<>") || strings.Contains(body, "![") {
		return fmt.Errorf("unsupported catalogue markup")
	}
	if rest := link.ReplaceAllString(body, ""); strings.Contains(rest, "://") || strings.ContainsAny(rest, "[]") {
		return fmt.Errorf("unsupported catalogue link syntax")
	}
	matches := link.FindAllStringSubmatch(body, -1)
	if err := checkRendered(text, matches); err != nil {
		return err
	}
	external := make(map[string]bool)
	for _, match := range matches {
		href := html.UnescapeString(match[1])
		if href != match[1] || strings.ContainsAny(href, "&%") {
			return fmt.Errorf("use literal catalogue destinations")
		}
		if !strings.Contains(href, ":") && !strings.HasPrefix(href, "/") {
			continue
		}
		url, fragment, hasFragment := strings.Cut(href, "#")
		ref, ok := strings.CutPrefix(url, host)
		name, rest, _ := strings.Cut(ref, "/")
		p := projects[name]
		if !ok || p == nil || strings.ContainsAny(ref, "%?#\\") || path.Clean(ref) != ref {
			return fmt.Errorf("unexpected external URL %q", href)
		}
		// The trees API provides paths, not file contents or line counts.
		if hasFragment {
			m := lines.FindStringSubmatch(fragment)
			if m == nil || !strings.HasPrefix(rest, "blob/") {
				return fmt.Errorf("unsupported fragment %q", fragment)
			}
			first, firstErr := strconv.Atoi(m[1])
			last, lastErr := strconv.Atoi(m[3])
			if firstErr != nil || m[3] != "" && (lastErr != nil || last < first) {
				return fmt.Errorf("invalid line range %q", fragment)
			}
		}
		external[ref] = true
		if rest == "" || rest == "actions/runs/"+strconv.FormatInt(p.run, 10) && p.run > 0 ||
			rest == "releases/tag/"+p.release && p.release != "-" {
			continue
		}
		kind, tail, _ := strings.Cut(rest, "/")
		sha, file, _ := strings.Cut(tail, "/")
		_, proof := p.proofs[sha]
		if !revision.MatchString(sha) || (!proof && sha != p.head) {
			return fmt.Errorf("unpinned link %q", href)
		}
		if p.files[sha] == nil {
			p.files[sha] = make(map[string]string)
		}
		if (kind == "commit" || kind == "tree") && file == "" {
			continue
		}
		if file == "" || kind != "blob" && kind != "tree" {
			return fmt.Errorf("unexpected GitHub path %q", href)
		}
		if last := p.files[sha][file]; last != "" && last != kind {
			return fmt.Errorf("conflicting link kinds for %q", href)
		}
		p.files[sha][file] = kind
		if detailed && proof && kind == "blob" {
			p.proofs[sha] = true
		}
	}
	if len(external) == 0 {
		return fmt.Errorf("no external project links")
	}
	if detailed {
		for name, p := range projects {
			if p.run != 0 && !external[name+"/actions/runs/"+strconv.FormatInt(p.run, 10)] {
				return fmt.Errorf("%s: expected a link to run %d", name, p.run)
			}
			if p.release != "-" && !external[name+"/releases/tag/"+p.release] {
				return fmt.Errorf("%s: expected a link to release %s", name, p.release)
			}
			for sha, present := range p.proofs {
				if !present {
					return fmt.Errorf("%s: expected a file link at %s", name, sha)
				}
			}
		}
	}
	return nil
}

// An operator-selected executable receives the GET path as its last argument.
// There is no shell interpolation and adapter stderr is never copied to logs.
type get func(string, any) error

func adapter(cmd []string) get {
	return func(route string, response any) error {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		raw, err := exec.CommandContext(ctx, cmd[0], append(cmd[1:], route)...).Output()
		if err != nil {
			return fmt.Errorf("GET %s failed", route)
		}
		if json.Unmarshal(raw, response) != nil {
			return fmt.Errorf("invalid JSON for GET %s", route)
		}
		return nil
	}
}

type account struct {
	ID    int64
	Login string
}

type repository struct {
	ID      int64
	Name    string
	Owner   account
	Private *bool
	Branch  string `json:"default_branch"`
}

func live(projects map[string]*project, fetch get) error {
	var user struct {
		account
		Count int `json:"public_repos"`
	}
	if err := fetch("/users/"+owner, &user); err != nil {
		return err
	}
	expected := account{ownerID, owner}
	if user.account != expected {
		return fmt.Errorf("unexpected account")
	}
	seen := make(map[string]bool)
	for page := 1; ; page++ {
		var repos []repository
		if err := fetch("/users/"+owner+"/repos?type=owner&sort=full_name&direction=asc&per_page=100&page="+strconv.Itoa(page), &repos); err != nil {
			return err
		}
		if repos == nil || len(repos) > 100 {
			return fmt.Errorf("invalid repository list")
		}
		for _, r := range repos {
			p := projects[r.Name]
			if p == nil || seen[r.Name] || p.id != r.ID || r.Owner != expected || r.Private == nil || *r.Private {
				return fmt.Errorf("new, duplicate or changed repository %q", r.Name)
			}
			seen[r.Name] = true
			if err := p.check("/repos/"+owner+"/"+r.Name, r.Branch, fetch); err != nil {
				return fmt.Errorf("%s: %w", r.Name, err)
			}
		}
		if len(repos) < 100 {
			break
		}
	}
	if len(seen) != len(projects) || len(seen) != user.Count {
		return fmt.Errorf("public inventory mismatch, listed %d, recorded %d, owner reports %d", len(seen), len(projects), user.Count)
	}
	return nil
}

func checkRef(repo, ref, sha string, fetch get) error {
	var result struct {
		Ref    string
		Object struct{ Type, SHA string }
	}
	if err := fetch(repo+"/git/ref/"+ref, &result); err != nil {
		return err
	}
	if result.Ref != "refs/"+ref || result.Object.Type != "commit" || result.Object.SHA != sha {
		return fmt.Errorf("expected %s to point directly to commit %s, got %s %s", ref, sha, result.Object.Type, result.Object.SHA)
	}
	return nil
}

func (p *project) check(repo, branch string, fetch get) error {
	switch p.head {
	case "self":
		// Pinning the commit containing the inventory would be circular.
	case "empty":
		var branches []any
		if err := fetch(repo+"/branches?per_page=1", &branches); err != nil {
			return err
		}
		if branches == nil || len(branches) != 0 {
			return fmt.Errorf("expected empty repository")
		}
	default:
		for _, part := range strings.Split(branch, "/") {
			if !identifier.MatchString(part) || part == "." || part == ".." {
				return fmt.Errorf("unsupported branch")
			}
		}
		if err := checkRef(repo, "heads/"+branch, p.head, fetch); err != nil {
			return err
		}
	}
	for sha, paths := range p.files {
		var listing struct {
			SHA       string
			Truncated *bool
			Tree      []struct{ Path, Type string }
		}
		if err := fetch(repo+"/git/trees/"+sha+"?recursive=1", &listing); err != nil {
			return err
		}
		if listing.Truncated == nil || *listing.Truncated || listing.SHA != sha || listing.Tree == nil {
			return fmt.Errorf("incomplete or incorrect tree at %s", sha)
		}
		index := make(map[string]string)
		for _, item := range listing.Tree {
			index[item.Path] = item.Type
		}
		for file, kind := range paths {
			if index[file] != kind {
				return fmt.Errorf("missing %s %s at %s", kind, file, sha)
			}
		}
	}
	if len(p.proofs) == 0 {
		return nil
	}
	if p.run != 0 {
		var run struct {
			ID                 int64
			Repository         repository
			Status, Conclusion string
			Head               string `json:"head_sha"`
		}
		if err := fetch(repo+"/actions/runs/"+strconv.FormatInt(p.run, 10), &run); err != nil {
			return err
		}
		if run.ID != p.run || run.Repository.ID != p.id || run.Status != "completed" || run.Conclusion != "success" ||
			run.Head != p.runHead {
			return fmt.Errorf("run %d is not successful at %s", p.run, p.runHead)
		}
	} else if p.head != "self" {
		var runs struct {
			Total *int              `json:"total_count"`
			Runs  []json.RawMessage `json:"workflow_runs"`
		}
		if err := fetch(repo+"/actions/runs?branch="+url.QueryEscape(branch)+"&head_sha="+p.head+"&per_page=1", &runs); err != nil {
			return err
		}
		if runs.Total == nil || *runs.Total != 0 || runs.Runs == nil || len(runs.Runs) != 0 {
			return fmt.Errorf("expected no Actions runs on %s at %s", branch, p.head)
		}
	}
	if p.stand != "-" {
		var result struct {
			SHA        string
			Repository repository
			Total      int `json:"total_count"`
			Statuses   []struct{ Context, State string }
		}
		if err := fetch(repo+"/commits/"+p.head+"/status", &result); err != nil {
			return err
		}
		if result.SHA != p.head || result.Repository.ID != p.id || result.Total != len(result.Statuses) {
			return fmt.Errorf("incorrect or incomplete commit statuses at %s", p.head)
		}
		// The aggregate state also accounts for unrelated contexts.
		matches := 0
		for _, status := range result.Statuses {
			if status.Context == p.stand {
				if status.State != "success" {
					return fmt.Errorf("stand context %q did not succeed at %s", p.stand, p.head)
				}
				matches++
			}
		}
		if matches != 1 {
			return fmt.Errorf("expected exactly one stand context %q at %s", p.stand, p.head)
		}
	}
	tag := "-"
	var latest time.Time
	seen := make(map[string]bool)
	for page := 1; ; page++ {
		var releases []struct {
			Tag       string    `json:"tag_name"`
			Published time.Time `json:"published_at"`
			Draft     *bool
		}
		if err := fetch(repo+"/releases?per_page=100&page="+strconv.Itoa(page), &releases); err != nil {
			return err
		}
		if releases == nil || len(releases) > 100 {
			return fmt.Errorf("invalid release list")
		}
		for _, r := range releases {
			if r.Draft == nil || r.Tag == "" || seen[r.Tag] || !*r.Draft && r.Published.IsZero() {
				return fmt.Errorf("incomplete or duplicate release record")
			}
			seen[r.Tag] = true
			if !*r.Draft && r.Published.After(latest) {
				tag, latest = r.Tag, r.Published
			}
		}
		if len(releases) < 100 {
			break
		}
	}
	if tag != p.release {
		return fmt.Errorf("latest publication is %s, expected %s", tag, p.release)
	}
	if p.release != "-" {
		return checkRef(repo, "tags/"+p.release, p.tagHead, fetch)
	}
	return nil
}

func main() {
	log.SetFlags(0)
	online := flag.Bool("live", false, "query GitHub through a read-only JSON adapter after --")
	flag.Parse()
	if *online != (flag.NArg() > 0) {
		log.Fatal("usage: go run ci/catalog/main.go [-live -- ADAPTER [args...]]")
	}
	git := func(args ...string) string {
		b, err := exec.Command("git", append([]string{"--no-replace-objects"}, args...)...).Output()
		if err != nil {
			log.Fatalf("git %s failed", args[0])
		}
		return string(b)
	}
	rev := strings.TrimSpace(git("rev-parse", "--verify", "HEAD"))
	projects, err := manifest(git("show", rev+":ci/catalog/projects.tsv"))
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range []string{"README.md", "docs/ECOSYSTEM.md"} {
		if err := section(git("show", rev+":"+file), projects, file != "README.md"); err != nil {
			log.Fatalf("%s: %v", file, err)
		}
	}
	if *online {
		if err := live(projects, adapter(flag.Args())); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("%s: %d inventory rows, API checks enabled=%t\n", rev, len(projects), *online)
}
