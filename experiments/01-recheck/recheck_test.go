// SPDX-License-Identifier: Apache-2.0
package recheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Run just the original comparison in a scratch checkout. Neither the compiler
// nor a kernel runs here. A listing fixture is not proof evidence.
func comparison(t *testing.T, patched bool) string {
	t.Helper()
	const path = "rattle/bootstrap/recheck/recheck.sh"
	b, err := os.ReadFile("../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	if patched {
		d := t.TempDir()
		f := filepath.Join(d, path)
		if err := os.MkdirAll(filepath.Dir(f), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, b, 0600); err != nil {
			t.Fatal(err)
		}
		patch, err := filepath.Abs("candidate.patch")
		if err != nil {
			t.Fatal(err)
		}
		c := exec.Command("git", "apply", patch)
		c.Dir = d
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		b, err = os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, rest, ok := strings.Cut(string(b), "\nitems() {")
	body, _, end := strings.Cut(rest, "\n[ \"$2\" != - ]")
	if !ok || !end {
		t.Fatal("comparison boundaries changed")
	}
	return "items() {" + body + "\n"
}

func TestComparison(t *testing.T) {
	const claim = "header\nnative extensions enabled\n\"Listing.claim\" : A\n"
	const tail = "-- it rests on 1 item; axioms: none\n"
	for _, patch := range []bool{false, true} {
		body := comparison(t, patch)
		for _, tc := range []struct {
			name, final, fault string
			want               bool
		}{
			{"equal", claim + tail + tail, "", true},
			{"mismatch", strings.Replace(claim, ": A", ": B", 1) + tail + tail, "", false},
			{"axiom", claim + tail + strings.Replace(tail, "none", "X", 1), "", false},
			// Upstream first calls items to check the claim. If sort then
			// stops working, both process substitutions can look empty.
			{"sort-failed", claim + tail + tail, `sort() {
  if [[ -e seen ]]; then cat >/dev/null; echo "injected sort failure" >&2; return 27; fi
  touch seen
  command sort
}`, !patch},
		} {
			label := "original/"
			if patch {
				label = "candidate/"
			}
			t.Run(label+tc.name, func(t *testing.T) {
				d := t.TempDir()
				for path, content := range map[string]string{"claim.listing": claim, "final.listing": tc.final} {
					if err := os.WriteFile(filepath.Join(d, path), []byte(content), 0600); err != nil {
						t.Fatal(err)
					}
				}
				c := exec.Command("bash", "-c", "set -euo pipefail\nshopt -s inherit_errexit\n"+tc.fault+"\n"+body)
				c.Dir = d
				out, err := c.CombinedOutput()
				if (err == nil) != tc.want || (tc.fault != "" && !strings.Contains(string(out), "injected sort failure")) {
					t.Fatalf("want success %t, got %v, %s", tc.want, err, out)
				}
			})
		}
	}
}

// Even a complete stream is unusable when its producer exits unsuccessfully.
// Neither a subsequent comparison nor a mismatched output should mask this.
func TestFailedProducer(t *testing.T) {
	body := comparison(t, true)
	for _, call := range []string{"1", "2"} {
		t.Run(call, func(t *testing.T) {
			d := t.TempDir()
			const listing = "header\nnative extensions enabled\n\"Listing.claim\" : A\n"
			for _, f := range []string{"claim.listing", "final.listing"} {
				if err := os.WriteFile(filepath.Join(d, f), []byte(listing), 0600); err != nil {
					t.Fatal(err)
				}
			}
			const fault = `set -euo pipefail
sort() {
  command sort
  echo ok >> runs
  if [[ $(wc -l < runs) = "$1" ]]; then return 27; fi
}
diff() { echo unexpected-diff; return 99; }
`
			c := exec.Command("bash", "-c", strings.Replace(fault, "$1", call, 1)+body)
			c.Dir = d
			out, err := c.CombinedOutput()
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 27 || len(out) != 0 {
				t.Fatalf("expected exit 27 before diff, got %v %s", err, out)
			}
		})
	}
}
