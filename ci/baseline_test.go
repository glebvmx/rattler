// SPDX-License-Identifier: Apache-2.0
package main

import "testing"

func TestForkRepository(t *testing.T) {
	const id = "1520372976"
	for _, tc := range []struct {
		name, repo, id string
		allowed        bool
	}{
		{"old name", "glebvmx/rattle", id, false},
		{"renamed", "glebvmx/rattler", id, true},
		{"qedran", "glebvmx/qedran", id, true},
		{"qedran archive ID", "glebvmx/qedran", "1515572435", false},
		{"qedran missing ID", "glebvmx/qedran", "", false},
		{"qedran other owner", "other/qedran", id, false},
		{"qedran wrong case", "glebvmx/Qedran", id, false},
		{"qedran suffix", "glebvmx/qedran-test", id, false},
		{"original reused", "glebvmx/rattle", "1515572436", false},
		{"original ID", "glebvmx/rattler", "1515572435", false},
		{"wrong fork", "glebvmx/rattler", "1500835946", false},
		{"wrong owner", "other/rattler", id, false},
		{"wrong path", "glebvmx/rattler/../other", id, false},
		{"wrong case", "glebvmx/Rattler", id, false},
		{"missing ID", "glebvmx/rattler", "", false},
		{"missing name", "", id, false},
		{"missing both on Actions", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GITHUB_ACTIONS", "true")
			t.Setenv("GITHUB_REPOSITORY", tc.repo)
			t.Setenv("GITHUB_REPOSITORY_ID", tc.id)
			name := forkRepository()
			url, err := bundleURL()
			if !tc.allowed {
				if name != "" || url != "" || err == nil {
					t.Fatalf("unexpected repository %q or bundle %q, error %v", name, url, err)
				}
				return
			}
			want := "https://github.com/glebvmx/rattle/releases/download/" + tag + "/anthropics-rattle.bundle"
			if name != tc.repo || url != want || err != nil {
				t.Fatalf("got repository %q, bundle %q, error %v", name, url, err)
			}
		})
	}
}

func TestLocalBundleOnly(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITHUB_REPOSITORY", "")
	t.Setenv("GITHUB_REPOSITORY_ID", "")
	url, err := bundleURL()
	want := "https://github.com/glebvmx/rattle/releases/download/" + tag + "/anthropics-rattle.bundle"
	if err != nil || url != want || forkRepository() != "" {
		t.Fatalf("local recovery got repository %q, bundle %q, error %v", forkRepository(), url, err)
	}
}

func TestRevokedWithDifferentCase(t *testing.T) {
	good := status{Context: "rattle/lz4", State: "success", Description: "evidence=pin"}
	good.Creator.ID, good.Creator.Login, good.Creator.Type = 40228716, "glebvmx", "User"
	rejected := good
	rejected.Context, rejected.State = "Rattle/LZ4", "failure"
	if ok, err := verdict([]status{rejected, good}, good.Context, good.Description); ok || err == nil {
		t.Fatal("ignored the latest rejection")
	}
}

func TestVerdict(t *testing.T) {
	good := status{Context: "rattle/lz4", State: "success", Description: "evidence=pin"}
	good.Creator.ID, good.Creator.Login, good.Creator.Type = 40228716, "glebvmx", "User"
	for _, tc := range []struct {
		name       string
		mutate     func(*status)
		pass, fail bool
	}{
		{"approved", func(*status) {}, true, false},
		{"other suite", func(s *status) { s.Context = "rattle/acl" }, false, false},
		{"old evidence", func(s *status) { s.Description = "evidence=old" }, false, true},
		{"rejected", func(s *status) { s.State = "failure" }, false, true},
		{"pending", func(s *status) { s.State = "pending" }, false, false},
		{"app", func(s *status) { s.Creator.Type = "Bot" }, false, true},
		{"other actor", func(s *status) { s.Creator.ID++ }, false, true},
		{"other login", func(s *status) { s.Creator.Login = "other" }, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := good
			tc.mutate(&row)
			rows := []status{row}
			if row.Context == good.Context {
				rows = append(rows, good)
			}
			pass, err := verdict(rows, good.Context, good.Description)
			if pass != tc.pass || (err != nil) != tc.fail {
				t.Fatalf("pass=%v err=%v", pass, err)
			}
		})
	}
}

func TestFinalSnapshot(t *testing.T) {
	required := map[string]string{"rattle/upstream": "a", "rattle/lz4": "b", "rattle/acl": "c"}
	var rows []status
	for name, pin := range required {
		row := status{Context: name, State: "success", Description: pin}
		row.Creator.ID, row.Creator.Login, row.Creator.Type = 40228716, "glebvmx", "User"
		rows = append(rows, row)
	}
	if ok, err := allConfirmed(rows, required); !ok || err != nil {
		t.Fatal("rejected a complete snapshot")
	}
	for i, row := range rows {
		partial := append([]status{}, rows[:i]...)
		partial = append(partial, rows[i+1:]...)
		if ok, _ := allConfirmed(partial, required); ok {
			t.Fatal("accepted missing", row.Context)
		}
		row.State = "failure"
		if ok, err := allConfirmed(append([]status{row}, rows...), required); ok || err == nil {
			t.Fatal("accepted revoked", row.Context)
		}
	}
}
