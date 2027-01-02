// SPDX-License-Identifier: Apache-2.0

package main

import (
	"slices"
	"strings"
	"testing"
)

const rules = `{"type":"RULE","rule":{"name":"//a:lib","ruleClass":"_library","attribute":[
 {"name":"proved","type":"BOOLEAN","booleanValue":true},
 {"name":"proves_on_build","type":"BOOLEAN","booleanValue":false},
 {"name":"tags","type":"STRING_LIST","stringListValue":["manual"]},
 {"name":"unproved","type":"STRING_LIST"},{"name":"axioms","type":"STRING_LIST"}]}}
{"type":"RULE","rule":{"name":"//a:check","ruleClass":"_theorem_test","attribute":[
 {"name":"crate","type":"LABEL","stringValue":"//a:lib"}]}}
{"type":"RULE","rule":{"name":"//a:lib_test","ruleClass":"_run_test"}}
{"type":"RULE","rule":{"name":"//a:foreign","ruleClass":"_conditional_binary","attribute":[
 {"name":"proved","type":"BOOLEAN","booleanValue":true},{"name":"unproved","type":"STRING_LIST"},
 {"name":"axioms","type":"STRING_LIST","stringListValue":["ffi"]}]}}
{"type":"RULE","rule":{"name":"//a:verdict","ruleClass":"_verdict_test","attribute":[
 {"name":"program","type":"LABEL","stringValue":"//a:foreign"}]}}
{"type":"RULE","rule":{"name":"//a:host","ruleClass":"_hosted_binary"}}
{"type":"RULE","rule":{"name":"//a:antt","ruleClass":"_library","attribute":[
 {"name":"project","type":"LABEL"},{"name":"folder","type":"STRING"}]}}`

func TestJoinByAttribute(t *testing.T) {
	q, err := query(strings.NewReader(rules))
	if err != nil {
		t.Fatal(err)
	}
	passes := map[string]string{"//a:lib_test": "passed", "//a:verdict": "passed"}
	counts, other, err := q.summarize(passes)
	if err != nil {
		t.Fatal(err)
	}
	lib := q.Targets["//a:lib"]
	if len(q.Targets) != 3 || counts["unverified"] != 1 || counts["excluded"] != 1 ||
		counts["conditional"] != 1 || !slices.Equal(other, []string{"//a:lib_test"}) ||
		!lib.Manual || *lib.ProvesOnBuild || lib.Tests["//a:check"] != "absent" {
		t.Fatalf("unexpected summary %v, other tests %v, library %+v", counts, other, lib)
	}
	passes["//a:check"] = "passed"
	counts, _, err = q.summarize(passes)
	if err != nil || counts["direct_pass"] != 1 || lib.Status != "direct_pass" {
		t.Fatalf("missed an explicit manual test: %v, %v", counts, err)
	}
}

func TestDeclaredScopeAndEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, observed, want string
		proved               bool
		unproved, axioms     []string
	}{
		{"unused", "", "unverified", true, nil, nil},
		{"declaration only", "", "unverified", true, []string{"hidden"}, nil},
		{"cached", "cached", "cached", true, nil, nil},
		{"disabled", "passed", "excluded", false, nil, nil},
		{"axiom", "passed", "conditional", true, nil, []string{"A"}},
		{"exclusion", "passed", "partial", true, []string{"hidden"}, nil},
		{"both", "passed", "partial", true, []string{"hidden"}, []string{"A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := target{Class: "_binary", Proved: &tc.proved, ProvesOnBuild: &tc.proved,
				Unproved: tc.unproved, Axioms: tc.axioms, Tests: map[string]string{"//t:p": tc.observed}}
			if got := x.status(); got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestInvalidInputs(t *testing.T) {
	if q, err := query(strings.NewReader(rules)); err != nil || q.verify() == nil {
		t.Fatal("a valid synthetic inventory must fail the baseline pin")
	}
	for _, bad := range []string{"", rules + "{", rules + rules,
		strings.Replace(rules, "booleanValue", "missing", 1),
		strings.Replace(rules, "unproved", "missing", 1),
		strings.Replace(rules, "stringValue", "missing", 1),
		strings.Replace(rules, "program", "unused", 1),
	} {
		if _, err := query(strings.NewReader(bad)); err == nil {
			t.Errorf("accepted invalid rule inventory %q", bad)
		}
	}
	if _, err := results([]byte("//a:check PASSED in 0.0s\n")); err == nil {
		t.Fatal("accepted an unpinned proof log")
	}
}

func TestWrongSubject(t *testing.T) {
	for _, subject := range []string{"//a:missing", "//a:foreign"} {
		input := strings.Replace(rules, `"stringValue":"//a:lib"`, `"stringValue":"`+subject+`"`, 1)
		q, err := query(strings.NewReader(input))
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := q.summarize(map[string]string{"//a:check": "passed"}); err == nil {
			t.Fatalf("linked a theorem test to %s", subject)
		}
	}
}
