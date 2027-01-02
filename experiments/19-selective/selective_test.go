// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"strings"
	"testing"
)

func TestRecordedRun(t *testing.T) {
	paths, err := os.ReadFile("testdata/paths.json")
	if err != nil {
		t.Fatal(err)
	}
	chosen, err := selection(paths)
	if err != nil || len(chosen) != 7 {
		t.Fatalf("selection %v: %v", chosen, err)
	}
	raw, err := os.ReadFile("testdata/events.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	stream := string(raw)
	if err := verify(strings.NewReader(stream), chosen); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(stream), "\n")
	for name, broken := range map[string]string{
		"summary only":   strings.Join(lines[1:], "\n"),
		"repeated":       lines[0] + "\n" + stream,
		"missing finish": strings.Join(lines[:len(lines)-1], "\n"),
		"failed build":   strings.Replace(stream, `"overallSuccess":true`, `"overallSuccess":false`, 1),
		"local cache":    strings.Replace(stream, `"status":"PASSED"`, `"status":"PASSED","cachedLocally":true`, 1),
		"remote cache":   strings.Replace(stream, `"executionInfo":{`, `"executionInfo":{"cachedRemotely":true,`, 1),
		"cached summary": strings.Replace(stream, `"totalRunCount":1`, `"totalRunCount":1,"totalNumCached":1`, 1),
		"other config":   strings.Replace(stream, chosen["//tests/config:checked_test"], strings.Repeat("0", 64), 1),
		"other test":     strings.Replace(stream, "//tests/config:checked_test", "//compiler:lemmas_test", 1),
		"retried":        strings.Replace(stream, `"attempt":1`, `"attempt":2`, 1),
		"malformed":      stream + "{",
	} {
		t.Run(name, func(t *testing.T) {
			if broken == stream || verify(strings.NewReader(broken), chosen) == nil {
				t.Fatal("expected rejection")
			}
		})
	}
}

func TestRejectBadSelections(t *testing.T) {
	for _, raw := range []string{
		"{}", "{",
		`{"results":[{"target":{"rule":{"name":"//x:y","ruleClass":"sh_test"}},"configuration":{"checksum":"1234567"}}]}`,
	} {
		if _, err := selection([]byte(raw)); err == nil {
			t.Fatal("accepted missing or incomplete configuration")
		}
	}
}
