// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const (
	head      = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	evidence  = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	header    = "repo\tid\thead\tevidence\trun\trelease\tstand\n"
	self      = "rattler\t1520372976\tself\t-\t-\t-\t-\n"
	row       = "sample\t42\t" + head + "\t" + evidence + "\t3\tv1@" + evidence + "\tsample/stand\n"
	inventory = header + self + row
	blob      = host + "sample/blob/" + evidence + "/proofs/x.antt"
	details   = start + "\n[file](" + blob + "#L2-L3) [CI](" + host + "sample/actions/runs/3) [tag](" + host + "sample/releases/tag/v1)\n" + stop
)

func TestManifest(t *testing.T) {
	renamed := strings.Replace(inventory, "rattler", "qedran", 1)
	if _, err := manifest(renamed); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{
		strings.Replace(renamed, "1520372976", "1515572435", 1),
		strings.Replace(inventory, "sample", "qedran", 1),
		renamed + self,
		header + row, inventory + row, inventory + "other\t42\tempty\t-\t-\t-\t-",
		strings.Replace(inventory, "1520372976", "5", 1),
		strings.Replace(inventory, "self", head, 1),
		strings.Replace(inventory, head, "main", 1),
		strings.Replace(inventory, evidence, "-", 1),
		strings.Replace(inventory, evidence, evidence+","+evidence, 1),
		strings.Replace(inventory, "v1@"+evidence, "v1", 1),
		strings.Replace(inventory, "v1@"+evidence, "v1@main", 1),
		strings.Replace(inventory, "v1@", "../v1@", 1),
		strings.Replace(inventory, "sample/stand", "", 1),
		strings.Replace(inventory, "sample/stand", "one,two", 1),
	} {
		if _, err := manifest(data); err == nil {
			t.Errorf("invalid inventory accepted %q", data)
		}
	}
}

func TestSections(t *testing.T) {
	for _, text := range []string{
		details + start, start + stop, start + "[sample](" + host + "sample)" + stop,
		strings.Replace(details, "[CI]("+host+"sample/actions/runs/3)", "`[CI]("+host+"sample/actions/runs/3)`", 1),
		strings.Replace(details, stop, "[extra](https&#58;//example.invalid)\n"+stop, 1),
		strings.Replace(details, "[file]", "    [file]", 1),
		strings.Replace(details, "[CI]", "\n\n-     [CI]", 1),
		strings.Replace(details, stop, "www.example.invalid\n"+stop, 1),
		"~~~\n" + details + "\n~~~",
		strings.Replace(details, "[CI]", "![CI]", 1),
		strings.Replace(details, "[file]", "\\[file]", 1),
		strings.Replace(details, start, start+"\n~~~\n", 1),
		strings.Replace(details, stop, "[proof][ref]"+stop+"\n\n[ref]: "+host+"sample/blob/main/file", 1),
		strings.Replace(details, stop, "[proof]"+stop+"\n\n[proof]: "+host+"sample/blob/main/file", 1),
		strings.Replace(details, evidence, "main", 1),
		strings.Replace(details, blob, host+"rattler/blob/"+evidence+"/x", 1),
		strings.Replace(details, "runs/3", "runs/4", 1),
		strings.Replace(details, "tag/v1", "tag/v0", 1),
		strings.Replace(details, "/actions/runs/3", "", 1),
		strings.Replace(details, "/releases/tag/v1", "", 1),
		strings.Replace(details, blob+"#L2-L3", host+"sample", 1),
		strings.Replace(details, "L2-L3", "L3-L1", 1),
		strings.Replace(details, "proofs/", "../", 1),
		strings.Replace(details, "github.com", "github.com.example.invalid", 1),
		strings.Replace(details, "github.com", "github.com@example.invalid", 1),
	} {
		projects, err := manifest(inventory)
		if err != nil {
			t.Fatal(err)
		}
		if err := section(text, projects, true); err == nil {
			t.Errorf("invalid catalogue accepted %q", text)
		}
	}
}

type responses map[string]string

func (r responses) fetch(route string, out any) error {
	body, found := r[route]
	if !found {
		return fmt.Errorf("unexpected GET %s", route)
	}
	return json.Unmarshal([]byte(body), out)
}

const (
	profile     = "/users/glebvmx"
	repos       = profile + "/repos?type=owner&sort=full_name&direction=asc&per_page=100&page="
	accountJSON = `{"id":40228716,"login":"glebvmx"}`
	selfJSON    = `{"id":1520372976,"name":"rattler","private":false,"owner":` + accountJSON + `}`
)

func TestLive(t *testing.T) {
	// Both revisions have evidence. Only the first is the input to this run.
	projects, err := manifest(strings.Replace(inventory, evidence, evidence+","+head, 1))
	if err != nil {
		t.Fatal(err)
	}
	if err := section(start+"\n[folder]("+host+"sample/tree/"+evidence+"/proofs)\n"+stop, projects, false); err != nil {
		t.Fatal(err)
	}
	catalogue := strings.Replace(details, stop, "[source]("+host+"sample/blob/"+head+"/src.antt)\n"+stop, 1)
	if err := section(catalogue, projects, true); err != nil {
		t.Fatal(err)
	}
	const repo = "/repos/glebvmx/sample"
	const ref = repo + "/git/ref/heads/main"
	const tree = repo + "/git/trees/" + evidence + "?recursive=1"
	const source = repo + "/git/trees/" + head + "?recursive=1"
	const run = repo + "/actions/runs/3"
	const tags = repo + "/releases?per_page=100&page=1"
	const tag = repo + "/git/ref/tags/v1"
	const status = repo + "/commits/" + head + "/status"
	api := responses{
		profile:     `{"id":40228716,"login":"glebvmx","public_repos":2}`,
		repos + "1": `[` + selfJSON + `,{"id":42,"name":"sample","private":false,"owner":` + accountJSON + `,"default_branch":"main"}]`,
		ref:         `{"ref":"refs/heads/main","object":{"type":"commit","sha":"` + head + `"}}`,
		tree:        `{"sha":"` + evidence + `","truncated":false,"tree":[{"path":"proofs/x.antt","type":"blob"},{"path":"proofs","type":"tree"}]}`,
		source:      `{"sha":"` + head + `","truncated":false,"tree":[{"path":"src.antt","type":"blob"}]}`,
		run:         `{"id":3,"repository":{"id":42},"status":"completed","conclusion":"success","head_sha":"` + evidence + `"}`,
		tags:        `[{"tag_name":"draft","draft":true},{"tag_name":"v1","draft":false,"prerelease":true,"published_at":"2026-01-02T00:00:00Z"},{"tag_name":"v0","draft":false,"published_at":"2026-01-01T00:00:00Z"}]`,
		tag:         `{"ref":"refs/tags/v1","object":{"type":"commit","sha":"` + evidence + `"}}`,
		status:      `{"repository":{"id":42},"sha":"` + head + `","state":"pending","total_count":2,"statuses":[{"context":"review","state":"pending"},{"context":"sample/stand","state":"success"}]}`,
	}
	if err := live(projects, api.fetch); err != nil {
		t.Fatal(err)
	}
	for _, m := range []struct{ route, from, to string }{
		{profile, "40228716", "40228717"},
		{profile, "repos\":2", "repos\":3"},
		{repos + "1", "sample", "new"},
		{repos + "1", "false", "true"},
		{ref, head, evidence},
		{tree, evidence, head},
		{tree, "false", "true"},
		{tree, "proofs/x", "other/x"},
		{tree, "blob", "tree"},
		{tree, "proofs\"", "docs\""},
		{run, "42", "43"},
		{run, evidence, head},
		{run, evidence, strings.Repeat("c", 40)},
		{run, "success", "failure"},
		{tags, "01-01", "01-03"},
		{tag, evidence, head},
		{tag, "tags/v1", "tags/v2"},
		{tag, "commit", "tag"},
		{status, head, evidence},
		{status, "42", "43"},
		{status, "count\":2", "count\":3"},
		{status, "sample/stand", "different/stand"},
		{status, "success", "failure"},
	} {
		saved := api[m.route]
		api[m.route] = strings.Replace(saved, m.from, m.to, 1)
		if err := live(projects, api.fetch); err == nil {
			t.Errorf("accepted changed response %+v", m)
		}
		api[m.route] = saved
	}
	for _, body := range []string{
		`[{"context":"sample/stand","state":"failure"},{"context":"review","state":"success"}]`,
		`[{"context":"sample/stand","state":"success"},{"context":"sample/stand","state":"success"}]`,
	} {
		api[status] = `{"repository":{"id":42},"sha":"` + head + `","state":"success","total_count":2,"statuses":` + body + `}`
		if err := live(projects, api.fetch); err == nil {
			t.Error("accepted failed or duplicate stand context under a successful aggregate status")
		}
	}
}

func TestNoRunsRecorded(t *testing.T) {
	projects, err := manifest(header + self + "sample\t42\t" + head + "\t" + head + "\t-\t-\t-\n")
	if err != nil {
		t.Fatal(err)
	}
	const repo = "/repos/glebvmx/sample"
	const runs = repo + "/actions/runs?branch=stable%2Fv1&head_sha=" + head + "&per_page=1"
	api := responses{
		repo + "/git/ref/heads/stable/v1":      `{"ref":"refs/heads/stable/v1","object":{"type":"commit","sha":"` + head + `"}}`,
		repo + "/releases?per_page=100&page=1": "[]",
		runs:                                   `{"total_count":0,"workflow_runs":[]}`,
	}
	if err := projects["sample"].check(repo, "stable/v1", api.fetch); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`{"total_count":1,"workflow_runs":[]}`,
		`{"total_count":0,"workflow_runs":[{"id":1}]}`,
		`{"workflow_runs":[]}`,
		`{"total_count":0}`,
	} {
		api[runs] = body
		if err := projects["sample"].check(repo, "stable/v1", api.fetch); err == nil {
			t.Errorf("accepted incomplete or nonempty run list %s", body)
		}
	}
}

func TestPagesAndEmptyRepo(t *testing.T) {
	api := responses{profile: `{"id":40228716,"login":"glebvmx","public_repos":101}`}
	rows := header + self
	list := []string{selfJSON}
	for i := 1; i <= 100; i++ {
		rows += fmt.Sprintf("pkg%d\t%d\tempty\t-\t-\t-\t-\n", i, i)
		list = append(list, fmt.Sprintf(`{"name":"pkg%d","id":%d,"owner":%s,"private":false}`, i, i, accountJSON))
		api[fmt.Sprintf("/repos/glebvmx/pkg%d/branches?per_page=1", i)] = "[]"
	}
	api[repos+"1"] = "[" + strings.Join(list[:100], ",") + "]"
	api[repos+"2"] = "[" + list[100] + "]"
	projects, err := manifest(rows)
	if err != nil {
		t.Fatal(err)
	}
	if err := live(projects, api.fetch); err != nil {
		t.Fatal(err)
	}
	api["/repos/glebvmx/pkg100/branches?per_page=1"] = `[{"name":"main"}]`
	if err := live(projects, api.fetch); err == nil {
		t.Error("ignored new branch on second page")
	}
}
