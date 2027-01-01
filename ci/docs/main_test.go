// SPDX-License-Identifier: Apache-2.0
package main

import (
	"html"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	files := tree{links: map[string]bool{"dir/link": true}, paths: map[string]bool{"dir": false}}
	name, err := files.resolve("dir/link", func(string) string { return "../README.md" })
	if err != nil || name != "README.md" {
		t.Fatal(name, err)
	}
	for _, target := range []string{"../../etc/passwd", "/outside", "link", ""} {
		if _, err := files.resolve("dir/link", func(string) string { return target }); err == nil {
			t.Errorf("accepted %q", target)
		}
	}
	files.links["dir/escape"] = true
	read := func(name string) string {
		if name == "dir/escape" {
			return "../../outside"
		}
		return "escape/../README.md"
	}
	for _, file := range []string{"dir/link", "dir/escape/../README.md"} {
		if _, err := files.resolve(file, read); err == nil {
			t.Errorf("ignored intermediate symlink %q", file)
		}
	}
}

func TestFenceIndentation(t *testing.T) {
	for _, marker := range []string{"```", "~~~~"} {
		for _, indent := range []string{"    ", "\t", "  \t"} {
			raw := marker + "text\n" + indent + marker + "\n[example](skip)\n   " + marker + "\n[Guide](missing.md)"
			if got := parse(raw).links; !reflect.DeepEqual(got, []string{"missing.md"}) {
				t.Fatalf("links for %q: %v", raw, got)
			}
		}
	}
}

func TestFenceAndLinkedHeading(t *testing.T) {
	doc := parse("~~~\n<!--\n~~~\n[broken](absent)\n~~~\n-->\n~~~\n## [Build](BUILD.md)")
	if !reflect.DeepEqual(doc.links, []string{"absent", "BUILD.md"}) {
		t.Fatalf("lost visible link between examples: %v", doc.links)
	}
	files := tree{paths: map[string]bool{"README.md": true}, docs: map[string]document{"README.md": doc}}
	if files.checkLink("README.md", "#build") != nil || files.checkLink("README.md", "#buildbuildmd") == nil || files.checkLink("README.md", "absent") == nil {
		t.Fatal("incorrect link or heading decision")
	}
}

func TestLineRange(t *testing.T) {
	for fragment, want := range map[string]bool{"L1": true, "L1-L2": true, "L0": false, "L2-L1": false, "L2-L3": false, "L2-L": false} {
		if lineRange(fragment, "a\nb\n") != want {
			t.Errorf("bad line decision %q", fragment)
		}
	}
}

func TestLocalLinks(t *testing.T) {
	const from = "docs/README.md"
	doc := parse("# Bootstrap A/B\n## Quick Start\n## Quick Start\n" +
		"~~~sh\n# Example\n[example](absent)\n~~~\n" +
		"`[example](absent)` <!-- ![comment](absent) -->\n" +
		"[first](#quick-start) [second](#quick-start-1) [table](#bootstrap-ab)\n" +
		"[other](../BUILD.md#a-projects-check-as-json-as-built)\n" +
		"[dir](../docs/#quick-start) ![logo](brand/logo.png)\n" +
		"<img src='brand/logo.png'> <a href='../LICENSE'>license</a>")
	want := []string{"#quick-start", "#quick-start-1", "#bootstrap-ab", "../BUILD.md#a-projects-check-as-json-as-built", "../docs/#quick-start", "brand/logo.png", "brand/logo.png", "../LICENSE"}
	if !reflect.DeepEqual(doc.links, want) {
		t.Fatalf("links = %q", doc.links)
	}
	files := tree{
		paths:    map[string]bool{from: true, "BUILD.md": true, "LICENSE": true, "docs": false, "docs/brand": false, "docs/brand/logo.png": true},
		docs:     map[string]document{from: doc, "BUILD.md": parse("## A project's check as JSON (as built)")},
		external: make(map[string]bool),
	}
	for _, link := range doc.links {
		if err := files.checkLink(from, link); err != nil {
			t.Errorf("rejected %q: %v", link, err)
		}
	}
	for _, link := range []string{"#quick-start-2", "#example", "../BUILD.md#missing", "#broken", "brand/missing.png", "%2e%2e/%2e%2e/etc/passwd", "/LICENSE", "file:///etc/passwd", "https://user@github.com/"} {
		if files.checkLink(from, link) == nil {
			t.Errorf("accepted %q", link)
		}
	}
	delete(files.paths, "docs/brand/logo.png")
	if files.checkLink(from, "brand/logo.png") == nil {
		t.Error("accepted removed image")
	}
	files.docs[from] = parse("![logo](../docs) [guide]()")
	if len(files.docs[from].links) != 2 || files.checkLink(from, "../docs") == nil || files.checkLink(from, "") == nil {
		t.Error("accepted a directory image or an empty destination")
	}
}

func TestEmbeddedLinks(t *testing.T) {
	stray := parse("<span title=\"`\">A</span> <img src=\"missing.png\"> <span title=\"`\">B</span> " +
		"``<img src='example.png'>`` [next](next.md)")
	if !stray.images["missing.png"] || stray.images["example.png"] || len(stray.links) != 2 {
		t.Fatal(stray.links)
	}
	doc := parse("[![logo](ok.png)](missing.md)\n[License](<LICENSE>)\n" +
		`<img src="missing.png" title="<!--">` + "\n[still visible](absent)")
	if !reflect.DeepEqual(doc.links, []string{"ok.png", "missing.md", "LICENSE", "missing.png", "absent"}) || !doc.images["missing.png"] || !doc.images["ok.png"] {
		t.Fatalf("links=%q images=%v", doc.links, doc.images)
	}
}

func TestRootLinks(t *testing.T) {
	files := tree{paths: map[string]bool{".": false, "docs": false}, docs: map[string]document{"README.md": parse("# Welcome")}}
	for from, link := range map[string]string{"README.md": "./", "docs/README.md": "../", "docs/index.md": "../#welcome"} {
		if err := files.checkLink(from, link); err != nil {
			t.Fatal(from, err)
		}
	}
	if files.checkLink("docs/index.md", "../../") == nil {
		t.Fatal("escaped root")
	}
}

func TestReadme(t *testing.T) {
	attrs := parse(`<a href="BUILD.md" title="example href='missing.md' [text](absent) > end">Build</a><a data-href="false">extra</a>`)
	if !reflect.DeepEqual(attrs.links, []string{"BUILD.md"}) {
		t.Fatal(attrs.links)
	}
	ok := `<img src="` + logo + `"><a href="` + workflow + `"><img src="` + html.EscapeString(badge) + `"></a>` +
		"\n[Attribution](UPSTREAM.md)\n"
	if err := checkREADME(parse(ok)); err != nil {
		t.Fatal(err)
	}
	if checkREADME(parse(ok+open+"original\n</details>\n")) == nil {
		t.Fatal("accepted the original disclosure on the project page")
	}
	for _, change := range [][2]string{
		{logo, "missing.png"}, {"branch=main", "branch=develop"}, {workflow, "elsewhere"},
		{" href=", " data-href="}, {" src=", " data-src="}, {"UPSTREAM.md", "other.md"},
	} {
		bad := strings.Replace(ok, change[0], change[1], 1)
		if checkREADME(parse(bad)) == nil {
			t.Errorf("accepted change %q", change)
		}
	}
}

func TestAttribution(t *testing.T) {
	const original = "# Rattle\n\nAn original line.\n"
	const ok = "# Attribution\n\n" + open + original + "\n</details>\n"
	if err := checkAttribution(ok, original, parse(ok)); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"line.", "line. "}, {"</details>", ""}, {"<summary>", "<summary>Other "},
		{"<details>", "    <details>"}, {open, "<!--\n" + open}, {open, "~~~\n" + open},
		{open, open + open},
	} {
		bad := strings.Replace(ok, change[0], change[1], 1)
		if checkAttribution(bad, original, parse(bad)) == nil {
			t.Errorf("accepted disclosure change %q", change)
		}
	}
}

func TestStalePaths(t *testing.T) {
	record := "renamed from `" + former + "` to `glebvmx/rattler`"
	rejected := `{"old name", "` + former + `", id, false},`
	for _, tc := range []struct {
		name string
		data string
		bad  bool
	}{
		{"README.md", "glebvmx/rattler glebvmx/rattle-rnd glebvmx/rattle-acl-engine", false},
		{"README.md", "[old](https://github.com/" + former + "/issues)", true},
		{"README.md", "[release](https://github.com/" + former + "/releases/tag/v0.1.0)", true},
		{"UPSTREAM.md", "[release](https://github.com/" + former + "/releases/tag/v0.1.0)", false},
		{"README.md", "[unpublished](https://github.com/" + former + "/releases/tag/v9)", true},
		{"README.md", "[review](https://github.com/" + former + "/pull/1) " + former, true},
		{"ci/check.sh", "git clone https://github.com/" + former + ".git", true},
		{"docs/plan.yaml", strings.Replace(former, "/", "%2F", 1), true},
		{"UPSTREAM.md", record, false},
		{"UPSTREAM.md", record + " " + former, true},
		{"ci/baseline_test.go", rejected, false},
		{"ci/baseline_test.go", strings.Replace(rejected, "false", "true", 1), true},
		{"example.md", record, true},
	} {
		if stalePath(tc.name, tc.data) != tc.bad {
			t.Errorf("unexpected stale path decision for %+v", tc)
		}
	}
}

func TestReviewedURL(t *testing.T) {
	for _, page := range []string{
		"https://forge.rust-lang.org/infra/other-installation-methods.html",
		"https://bazel.build/install/ubuntu",
		"https://www.google.com/linuxrepositories/",
	} {
		if !reviewedURL(page) {
			t.Errorf("rejected %q", page)
		}
		for _, suffix := range []string{"other", "?next=elsewhere", "/../another"} {
			if reviewedURL(page + suffix) {
				t.Errorf("accepted %q", page+suffix)
			}
		}
	}
	for _, host := range []string{"github.com", "rattle.onle.gs", "releases.bazel.build"} {
		if !reviewedURL("https://" + host + "/example") {
			t.Errorf("rejected reviewed host %q", host)
		}
	}
	for _, target := range []string{
		"https://bazel.build:443/install/ubuntu",
		"https://bazel.build.example.org/install/ubuntu",
		"https://user@github.com/", "http://github.com/", "https://%zz",
	} {
		if reviewedURL(target) {
			t.Errorf("accepted %q", target)
		}
	}
}

func TestExternal(t *testing.T) {
	files := tree{external: make(map[string]bool)}
	for _, fragment := range []string{"#one", "#two"} {
		if err := files.checkLink("README.md", workflow+fragment); err != nil {
			t.Fatal(err)
		}
	}
	if len(files.external) != 1 || !files.external[workflow] {
		t.Fatalf("unexpected requests %v", files.external)
	}
	for code, want := range map[int]string{200: "ok", 404: "missing", 410: "missing", 429: "rate-limited", 403: "inconclusive", 503: "inconclusive", 302: "inconclusive"} {
		if got := classify(code, nil); got != want {
			t.Errorf("HTTP %d: got %s, want %s", code, got, want)
		}
	}
	h := make(http.Header)
	h.Set("X-RateLimit-Remaining", "0")
	if classify(403, h) != "rate-limited" {
		t.Error("an exhausted quota is not a missing page")
	}
}

func TestPictureSource(t *testing.T) {
	doc := parse(`<picture><source srcset="dark.svg"><img src="light.svg"></picture>`)
	if len(doc.links) != 2 || doc.links[0] != "dark.svg" || doc.links[1] != "light.svg" {
		t.Fatalf("picture references: %v", doc.links)
	}
	if (tree{}).checkPage(`<source srcset="/qedran/missing.svg">`) == nil {
		t.Fatal("accepted a missing picture source")
	}
}

func TestPages(t *testing.T) {
	files := tree{paths: map[string]bool{
		"docs/index.html": true, "docs/articles/example/index.html": true, "docs/site.css": true,
	}}
	if err := files.checkPage(`<a href="/qedran/"><a href='/qedran/articles/example/#about'><link href="/qedran/site.css?v=1">`); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"/rattler/site.css", "/qedran/missing/", "/site.css", "/qedran/../README.md", "/qedran/no.png"} {
		if files.checkPage(`<img src="`+bad+`">`) == nil {
			t.Fatal("accepted", bad)
		}
	}
}

func TestArchivedDestinations(t *testing.T) {
	files := tree{external: map[string]bool{}}
	root := "https://github.com/" + former
	for _, link := range []string{"/pull/1#issuecomment-8164433080", "/actions/runs/52383975754", "/releases/tag/v0.1.0"} {
		if err := files.checkLink("VERIFICATION.md", root+link); err != nil {
			t.Fatal(err)
		}
		if files.checkLink("example.md", root+link) == nil {
			t.Fatal("archive outside historical documents", link)
		}
	}
	for _, link := range []string{"", ".git", "/pull/1/extra", "/releases/download/v0.1.0/..", "/releases/tag/v0.1.0?x"} {
		if files.checkLink("README.md", root+link) == nil {
			t.Fatal("unexpected archive destination", link)
		}
	}
}
