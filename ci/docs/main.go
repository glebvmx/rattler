// SPDX-License-Identifier: Apache-2.0

// Check the documentation in a full Qedran checkout. Read Git objects, never
// local files or symlinks supplied by the checkout under review.
package main

import (
	"flag"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	baseline = "3237c1496bb7566637d2bacf51c67d8c984d4e56"
	former   = "glebvmx/" + "rattle"
	actions  = "https://github.com/glebvmx/rattler/actions/workflows/baseline.yml"
	workflow = actions + "?query=branch%3Amain"
	badge    = actions + "/badge.svg?branch=main&event=push"
	logo     = "docs/brand/qedran/svg/vertical-light.svg"
	open     = "<details>\n<summary>Original README by Anthropic</summary>\n\n"
)

var (
	stale   = regexp.MustCompile(`(?i)glebvmx(/|%2f|:|%3a)rattle($|[^a-z0-9_-])`)
	lines   = regexp.MustCompile(`^L([1-9][0-9]*)(-L([1-9][0-9]*))?$`)
	heading = regexp.MustCompile(`^#{1,6}[ \t]+(.+)$`)
	inline  = regexp.MustCompile(`(!?)\[([^\[\]]*)\]\([ \t]*(<[^>]+>|([^()\s]|\([^()\s]*\))*)([ \t]+"[^"]*")?[ \t]*\)`)
	tag     = regexp.MustCompile(`(?i)^<[a-z][\w:-]*(?:\s+[\w:.-]+(?:\s*=\s*(?:"[^"]*"|'[^']*'))?)+\s*/?>`)
	attr    = regexp.MustCompile(`\s+([\w:.-]+)\s*=\s*("[^"]*"|'[^']*')`)
)

// Permit historical destinations only in the documents that cite them.
var archived = regexp.MustCompile(`\(https://github\.com/` + former +
	`/(?:pulls|pull/[0-9]+(?:#issuecomment-[0-9]+)?|actions/runs/[0-9]+(?:/job/[0-9]+)?|releases/(?:tag|download)/(?:v0\.1\.0|upstream-2026-12-17-3237c1496)(?:/rattler-0\.1\.0-source\.tar\.gz|/SHA256SUMS)?)\)`)

func archiveDoc(name string) bool {
	switch name {
	case "UPSTREAM.md", "RECOVERY.md", "VERIFICATION.md", "ROADMAP.md":
		return true
	}
	return false
}

// A new checkout URL on the same line or in a shell example must still fail.
func stalePath(name, data string) bool {
	if archiveDoc(name) {
		data = archived.ReplaceAllString(data, "")
	}
	switch name {
	case "UPSTREAM.md":
		data = strings.Replace(data, "renamed from `"+former+"` to `glebvmx/rattler`", "", 1)
	case "ci/baseline.go", "ci/baseline_test.go":
		data = strings.ReplaceAll(data, `"https://github.com/`+former+`/releases/download/" + tag + "/anthropics-rattle.bundle"`, "")
	}
	if name == "ci/baseline_test.go" {
		data = strings.Replace(data, `{"old name", "`+former+`", id, false},`, "", 1)
		data = strings.Replace(data, `{"original reused", "`+former+`", "1515572436", false},`, "", 1)
	}
	return stale.MatchString(data)
}

type document struct {
	anchors    map[string]bool
	links      []string
	images     map[string]bool
	disclosure int // byte offset of a visible upstream disclosure, or -1
	badgeLink  bool
}

// Consume a quoted attribute as part of its tag before interpreting comment
// delimiters. Leave bare angle-bracket destinations like <LICENSE> in text.
func visible(line string, hidden *bool) (string, []string) {
	var result strings.Builder
	var elements []string
	for {
		if *hidden {
			_, rest, ok := strings.Cut(line, "-->")
			if !ok {
				break
			}
			line, *hidden = rest, false
		}
		i := strings.IndexAny(line, "<`")
		if i < 0 {
			result.WriteString(line)
			break
		}
		result.WriteString(line[:i])
		line = line[i:]
		if line[0] == '`' {
			tail := strings.TrimLeft(line, "`")
			n := len(line) - len(tail)
			for j := 0; j < len(tail); {
				p := strings.IndexByte(tail[j:], '`')
				if p < 0 {
					break
				}
				p += j
				j = p + len(tail[p:]) - len(strings.TrimLeft(tail[p:], "`"))
				if j-p == n {
					// Preserve visible code in headings, but keep it out of link syntax.
					result.WriteString(strings.NewReplacer("[", "&#91;", "]", "&#93;", "(", "&#40;", ")", "&#41;").Replace(html.EscapeString(tail[:p])))
					tail = tail[j:]
					break
				}
			}
			line = tail
		} else if strings.HasPrefix(line, "<!--") {
			line, *hidden = line[4:], true
		} else if element := tag.FindString(line); element != "" {
			elements = append(elements, element)
			line = line[len(element):]
		} else {
			result.WriteByte('<')
			line = line[1:]
		}
	}
	return result.String(), elements
}

// Reduce inline images before resolving an enclosing link. Never turn a
// destination into new Markdown during this reduction.
func (d *document) collect(line string) string {
	for inline.MatchString(line) {
		for _, m := range inline.FindAllStringSubmatch(line, -1) {
			target := html.UnescapeString(strings.Trim(m[3], "<>"))
			d.links = append(d.links, target)
			if m[1] != "" {
				d.images[target] = true
			}
		}
		line = inline.ReplaceAllString(line, "$2")
	}
	return line
}

// The fork uses ATX headings, inline links and quoted HTML attributes.
// Ignore examples in fenced blocks and inline code when collecting links.
func parse(data string) document {
	d := document{anchors: make(map[string]bool), images: make(map[string]bool), disclosure: -1}
	var fence string
	var hidden bool
	next := 0
	for _, raw := range strings.Split(data, "\n") {
		start := next
		next += len(raw) + 1
		// A fourth space or a tab is part of the example, not a fence.
		line := strings.TrimRight(raw, " \t\r")
		for i := 0; i < 3; i++ {
			line = strings.TrimPrefix(line, " ")
		}
		if fence != "" {
			if strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if !hidden && (strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~")) {
			rest := strings.TrimLeft(line, line[:1])
			if line[0] == '~' || !strings.Contains(rest, "`") {
				fence = line[:len(line)-len(rest)]
				continue
			}
		}
		line, onLine := visible(line, &hidden)
		line = d.collect(line)
		if m := heading.FindStringSubmatch(line); m != nil {
			base := strings.Map(func(r rune) rune {
				switch {
				case r == ' ':
					return '-'
				case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r):
					return unicode.ToLower(r)
				}
				return -1
			}, html.UnescapeString(strings.TrimSpace(strings.TrimRight(m[1], "#"))))
			id := base
			for n := 1; d.anchors[id]; n++ {
				id = fmt.Sprintf("%s-%d", base, n)
			}
			d.anchors[id] = true
		}
		if raw == "<details>" && line == raw && strings.HasPrefix(data[start:], open) {
			d.disclosure = start
		}
		for i, element := range onLine {
			if i > 0 && onLine[i-1] == `<a href="`+workflow+`">` && strings.HasPrefix(element, `<img src="`+html.EscapeString(badge)+`"`) && strings.Contains(raw, onLine[i-1]+element+"</a>") {
				d.badgeLink = true
			}
			for _, m := range attr.FindAllStringSubmatch(element, -1) {
				key := strings.ToLower(m[1])
				if key != "src" && key != "href" && key != "srcset" {
					continue
				}
				target := html.UnescapeString(m[2][1 : len(m[2])-1])
				d.links = append(d.links, target)
				if key == "src" {
					d.images[target] = true
				}
			}
		}
	}
	return d
}

func checkAttribution(data, original string, doc document) error {
	if doc.disclosure < 0 || original == "" || strings.Count(data, open) != 1 || !strings.HasPrefix(data[doc.disclosure:], open+original+"\n</details>\n") {
		return fmt.Errorf("original README disclosure differs from %s", baseline)
	}
	return nil
}

func checkREADME(doc document) error {
	if doc.disclosure >= 0 || !slices.Contains(doc.links, "UPSTREAM.md") {
		return fmt.Errorf("link to UPSTREAM.md and keep the original README there")
	}
	if !doc.images[logo] || !doc.images[badge] || !doc.badgeLink {
		return fmt.Errorf("missing Qedran logo or main push badge")
	}
	for _, link := range doc.links {
		if link == workflow {
			return nil
		}
	}
	return fmt.Errorf("missing link to the baseline workflow on main")
}

type tree struct {
	rev      string
	paths    map[string]bool // true for regular files, false for directories
	docs     map[string]document
	external map[string]bool
	links    map[string]bool // tracked symlinks
}

// Read the targets of referenced links only. Never dereference the worktree.
func (t tree) resolve(file string, read func(string) string) (string, error) {
	parts := strings.Split(file, "/")
	dir, hops := ".", 0
	for len(parts) > 0 {
		part := parts[0]
		parts = parts[1:]
		switch part {
		case ".", "":
			continue
		case "..":
			if dir == "." {
				return "", fmt.Errorf("path leaves tree")
			}
			dir = path.Dir(dir)
			continue
		}
		name := path.Join(dir, part)
		if t.links[name] {
			hops++
			if hops > 40 {
				return "", fmt.Errorf("cyclic symlink %q", name)
			}
			target := read(name)
			if target == "" || path.IsAbs(target) {
				return "", fmt.Errorf("unsafe symlink %q", name)
			}
			parts = append(strings.Split(target, "/"), parts...)
			continue
		}
		if regular, ok := t.paths[name]; len(parts) > 0 && (!ok || regular) {
			return "", fmt.Errorf("no such directory %q", name)
		}
		dir = name
	}
	return dir, nil
}

func lineRange(fragment, content string) bool {
	m := lines.FindStringSubmatch(fragment)
	if m == nil || content == "" {
		return false
	}
	start, err := strconv.Atoi(m[1])
	if err != nil {
		return false
	}
	end := start
	if m[3] != "" {
		end, err = strconv.Atoi(m[3])
	}
	return err == nil && start <= end && end <= 1+strings.Count(strings.TrimSuffix(content, "\n"), "\n")
}

func (t tree) checkLink(from, target string) error {
	u, err := url.Parse(target)
	if err != nil || target == "" || u.User != nil || u.Opaque != "" {
		return fmt.Errorf("invalid URL")
	}
	if stale.MatchString(u.Path) && !(archiveDoc(from) && archived.FindString("("+target+")") == "("+target+")") {
		return fmt.Errorf("invalid URL")
	}
	if u.IsAbs() || u.Host != "" {
		if u.Scheme != "https" || u.Hostname() == "" {
			return fmt.Errorf("expected HTTPS")
		}
		u.Fragment, u.RawFragment = "", ""
		t.external[u.String()] = true
		return nil
	}
	file := from
	if u.Path != "" {
		if path.IsAbs(u.Path) {
			return fmt.Errorf("expected repository-relative link")
		}
		file = path.Dir(from) + "/" + u.Path
	}
	file, err = t.resolve(file, func(link string) string { return git("show", t.rev+":"+link) })
	if err != nil {
		return err
	}
	regular, exists := t.paths[file]
	if !exists {
		return fmt.Errorf("no tracked target %q", file)
	}
	if !regular && t.docs[from].images[target] {
		return fmt.Errorf("image points to a directory")
	}
	if u.Fragment != "" {
		if regular && !strings.HasSuffix(file, ".md") {
			if !lineRange(u.Fragment, git("show", t.rev+":"+file)) {
				return fmt.Errorf("invalid line range %q in %q", u.Fragment, file)
			}
			return nil
		}
		if !regular {
			file = path.Join(file, "README.md")
		}
		// Inspect protected documents only when a fork link needs their headings.
		if _, ok := t.docs[file]; !ok && t.paths[file] && frozen(file) && strings.HasSuffix(file, ".md") {
			t.docs[file] = parse(git("show", t.rev+":"+file))
		}
		if !t.docs[file].anchors[u.Fragment] {
			return fmt.Errorf("no heading %q in %q", u.Fragment, file)
		}
	}
	return nil
}

func git(args ...string) string {
	cmd := exec.Command("git", append([]string{"--no-replace-objects"}, args...)...)
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return string(b)
}

func frozen(name string) bool {
	switch strings.SplitN(name, "/", 2)[0] {
	case "antt", "rattle", "x86-model", "skills":
		return true
	}
	return false
}

// Pages publishes docs/ under /rattler/. Check the site's quoted, root-relative
// references against tracked files, including directory index pages.
var pageRef = regexp.MustCompile(`(?i)\b(?:href|src|srcset)\s*=\s*["']([^"']*)["']`)

func (t tree) checkPage(data string) error {
	for _, match := range pageRef.FindAllStringSubmatch(data, -1) {
		link := html.UnescapeString(match[1])
		if strings.HasPrefix(link, "#") || strings.HasPrefix(link, "https://") {
			continue
		}
		u, err := url.Parse(link)
		if err != nil || u.Host != "" || !strings.HasPrefix(u.Path, "/rattler/") {
			return fmt.Errorf("invalid site reference %q", link)
		}
		file := "docs/" + strings.TrimPrefix(u.Path, "/rattler/")
		if strings.HasSuffix(file, "/") {
			file += "index.html"
		}
		if !t.paths[file] || t.links[file] {
			return fmt.Errorf("missing site file for %q", link)
		}
	}
	return nil
}

func main() {
	external := flag.Bool("external", false, "also probe reviewed public HTTPS links outside CI")
	flag.Parse()
	if flag.NArg() != 0 || (*external && os.Getenv("GITHUB_ACTIONS") != "") {
		flag.Usage()
		os.Exit(2)
	}
	rev := strings.TrimSpace(git("rev-parse", "--verify", "HEAD"))
	original := git("show", baseline+":README.md")
	t := tree{rev, map[string]bool{".": false}, make(map[string]document), make(map[string]bool), make(map[string]bool)}
	var upstream string
	bad := false
	for _, row := range strings.Split(git("ls-tree", "-rtz", "--full-tree", rev), "\x00") {
		meta, name, ok := strings.Cut(row, "\t")
		if ok && strings.HasPrefix(meta, "120000 ") {
			t.links[name] = true
			continue
		}
		if !ok || !strings.HasPrefix(meta, "100") && !strings.HasPrefix(meta, "040000 ") {
			continue
		}
		t.paths[name] = strings.HasPrefix(meta, "100")
		if !t.paths[name] || frozen(name) || name == logo {
			continue
		}
		data := git("show", rev+":"+name)
		if stalePath(name, data) {
			fmt.Fprintf(os.Stderr, "%q: obsolete fork path\n", name)
			bad = true
		}
		if strings.HasSuffix(name, ".md") {
			t.docs[name] = parse(data)
		}
		if name == "UPSTREAM.md" {
			upstream = data
		}
	}
	if err := checkAttribution(upstream, original, t.docs["UPSTREAM.md"]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		bad = true
	}
	if err := checkREADME(t.docs["README.md"]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		bad = true
	}
	if !t.paths[".github/workflows/baseline.yml"] {
		fmt.Fprintln(os.Stderr, "missing workflow for baseline badge")
		bad = true
	}
	for name, regular := range t.paths {
		if regular && strings.HasPrefix(name, "docs/") && strings.HasSuffix(name, ".html") {
			if err := t.checkPage(git("show", rev+":"+name)); err != nil {
				fmt.Fprintf(os.Stderr, "%q: %v\n", name, err)
				bad = true
			}
		}
	}
	count := 0
	for name, doc := range t.docs {
		if frozen(name) {
			continue
		}
		for _, link := range doc.links {
			count++
			if err := t.checkLink(name, link); err != nil {
				fmt.Fprintf(os.Stderr, "%q: %q: %v\n", name, link, err)
				bad = true
			}
		}
	}
	fmt.Printf("%s: %d references, %d distinct external URLs\n", rev, count, len(t.external))
	if bad || (*external && !probe(t.external)) {
		os.Exit(1)
	}
}

func classify(status int, header http.Header) string {
	switch {
	case status >= 200 && status < 300:
		return "ok"
	case status == 404 || status == 410:
		return "missing"
	case status == 429 || (status == 403 && (header.Get("X-RateLimit-Remaining") == "0" || header.Get("Retry-After") != "")):
		return "rate-limited"
	default:
		return "inconclusive"
	}
}

func reviewedURL(target string) bool {
	// Only these pages have been reviewed on the publisher sites.
	switch target {
	case "https://forge.rust-lang.org/infra/other-installation-methods.html",
		"https://bazel.build/install/ubuntu",
		"https://www.google.com/linuxrepositories/":
		return true
	}
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "github.com", "rattle.onle.gs", "releases.bazel.build":
		return true
	}
	return false
}

// Run only by hand on reviewed URLs. Do not follow redirects or attach
// credentials. An unavailable public page is not proof of a missing Git object.
func probe(links map[string]bool) bool {
	client := http.Client{
		Timeout:       15 * time.Second,
		Transport:     &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var targets []string
	for target := range links {
		targets = append(targets, target)
	}
	sort.Strings(targets)
	ok := true
	for _, target := range targets {
		status, result := 0, "unreviewed-host"
		if reviewedURL(target) {
			result = "network-error"
			if r, err := client.Get(target); err == nil {
				status, result = r.StatusCode, classify(r.StatusCode, r.Header)
				r.Body.Close()
			}
		}
		fmt.Printf("%s\t%d\t%s\n", result, status, target)
		ok = ok && result == "ok"
	}
	return ok
}
