// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

const trust = `"trust":{"clean":true,"assumed":[],"native_extensions":[],"on_trust_by_module":[]},`
const library = `"cache_write_failure":null,"libraries":[{"files_that_are_no_modules":[],"not_checked":null,"reached_modules":[],`
const shared = `"admitted_by_signature":0,"errors_outside":0,"undetermined":0,"axioms":0,`
const clean = `{"exit_status":0,"verdict":"accepted","caught":[],` + trust + `
 ` + library + `"name":"identity","own_modules":["identity"]}],
 "modules":[{"stopped":null,"name":"identity","declaration_reports":[],
 "verdict":"accepted","kernel_checked":true,"elaborated_this_run":true,
 "counts":{` + shared + `"admitted":1,"rejected":0,"with_holes":0}}]}`

const rejected = `{"exit_status":1,"verdict":"rejected:user","caught":[],` + trust + `
 ` + library + `"name":"wrong","own_modules":["wrong"]}],
 "modules":[{"stopped":null,"name":"wrong","verdict":"rejected:user","elaborated_this_run":true,
 "counts":{` + shared + `"admitted":0,"rejected":1,"with_holes":0},
 "declaration_reports":[{"name":"keep","status":"rejected","errors":[{"kind":"TypeMismatch"}]}]}]}`

const hole = `{"exit_status":1,"verdict":"rejected:user","caught":[],` + trust + `
 ` + library + `"name":"hole","own_modules":["hole"]}],
 "modules":[{"stopped":null,"name":"hole","verdict":"rejected:user","elaborated_this_run":true,
 "counts":{` + shared + `"admitted":0,"rejected":0,"with_holes":1},
 "declaration_reports":[{"name":"keep","status":"has-holes","errors":[]}]}]}`

const limited = `{"exit_status":3,"verdict":"step-limit","caught":[],` + trust + `
 ` + library + `"name":"identity","own_modules":["identity"]}],
 "modules":[{"stopped":null,"name":"identity","verdict":"step-limit","elaborated_this_run":true,
 "counts":{` + shared + `"admitted":0,"rejected":1,"with_holes":0},
 "declaration_reports":[{"name":"keep","status":"rejected","errors":[{"kind":"ResourceLimit","limit":"steps"}]}]}]}`

func TestExpectedResults(t *testing.T) {
	for i, doc := range []string{clean, rejected, hole, limited} {
		ex := examples[i]
		if err := compare(ex, ex.exit, ex.exit, []byte(doc)); err != nil {
			t.Errorf("%s: %v", ex.dir, err)
		}
	}
}

func TestNeverCountAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		name               string
		row, check, report int
		doc                string
	}{
		{"no document", 0, 0, 0, ""},
		{"truncated", 0, 0, 0, clean[:len(clean)-1]},
		{"two documents", 0, 0, 0, clean + clean},
		{"missing status", 0, 0, 0, strings.Replace(clean, `"exit_status":0,`, "", 1)},
		{"mismatched status", 0, 0, 0, strings.Replace(clean, `"exit_status":0`, `"exit_status":1`, 1)},
		{"check interrupted", 0, -1, 0, clean},
		{"report interrupted", 0, 0, -1, clean},
		{"admitted hole", 0, 0, 0, strings.ReplaceAll(clean, "accepted", "accepted:with-holes")},
		{"admitted axiom", 0, 0, 0, strings.ReplaceAll(clean, "accepted", "accepted:with-axioms")},
		{"assumed", 0, 0, 0, strings.Replace(clean, `"assumed":[]`, `"assumed":["a"]`, 1)},
		{"missing assumptions", 0, 0, 0, strings.Replace(clean, "assumed", "missing", 1)},
		{"missing axioms", 0, 0, 0, strings.Replace(clean, "axioms", "missing", 1)},
		{"missing holes", 0, 0, 0, strings.Replace(clean, "with_holes", "missing", 1)},
		{"nonzero axioms", 0, 0, 0, strings.Replace(clean, `"axioms":0`, `"axioms":1`, 1)},
		{"nonzero holes", 0, 0, 0, strings.Replace(clean, `"with_holes":0`, `"with_holes":1`, 1)},
		{"cached", 0, 0, 0, strings.Replace(clean, "elaborated_this_run", "missing", 1)},
		{"unchecked", 0, 0, 0, strings.Replace(clean, "kernel_checked", "missing", 1)},
		{"module mismatch", 0, 0, 0, strings.Replace(clean, "identity", "other", 1)},
		{"panic", 0, 0, 0, strings.Replace(clean, `"caught":[]`, `"caught":[{}]`, 1)},
		{"limit on rejection", 1, 3, 3, limited},
		{"incorrect refusal", 1, 1, 1, strings.Replace(rejected, "TypeMismatch", "Parse", 1)},
		{"missing hole", 2, 1, 1, strings.Replace(hole, "with_holes", "other", 1)},
		{"mixed mismatch", 1, 1, 1, strings.Replace(rejected, `"errors":[`, `"errors":[{"kind":"Parse"},`, 1)},
		{"extra diagnostic", 1, 1, 1, strings.Replace(rejected, `"declaration_reports":[`, `"declaration_reports":[{},`, 1)},
		{"assumed mismatch", 1, 1, 1, strings.Replace(rejected, `"assumed":[]`, `"assumed":["a"]`, 1)},
		{"mixed hole", 2, 1, 1, strings.Replace(hole, `"errors":[]`, `"errors":[{"kind":"Parse"}]`, 1)},
		{"assumed hole", 2, 1, 1, strings.Replace(hole, `"assumed":[]`, `"assumed":["a"]`, 1)},
		{"outside error", 2, 1, 1, strings.Replace(hole, `"errors_outside":0`, `"errors_outside":1`, 1)},
		{"wrong limit", 3, 3, 3, strings.Replace(limited, "steps", "memory", 1)},
		{"assumed limit", 3, 3, 3, strings.Replace(limited, `"assumed":[]`, `"assumed":["a"]`, 1)},
		{"unexpected file", 1, 1, 1, strings.Replace(rejected, `"files_that_are_no_modules":[]`, `"files_that_are_no_modules":[{}]`, 1)},
		{"missing file diagnostic", 1, 1, 1, strings.Replace(rejected, "files_that_are_no_modules", "other", 1)},
		{"hole and stop", 2, 1, 1, strings.Replace(hole, `"stopped":null`, `"stopped":{}`, 1)},
		{"missing stop diagnostic", 2, 1, 1, strings.Replace(hole, "stopped", "other", 1)},
		{"unchecked library", 2, 1, 1, strings.Replace(hole, `"not_checked":null`, `"not_checked":"reason"`, 1)},
		{"cache failure", 3, 3, 3, strings.Replace(limited, `"cache_write_failure":null`, `"cache_write_failure":"error"`, 1)},
		{"killed on limit", 3, 3, -1, limited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if compare(examples[tc.row], tc.check, tc.report, []byte(tc.doc)) == nil {
				t.Fatal("accepted inconsistent result")
			}
		})
	}
}
