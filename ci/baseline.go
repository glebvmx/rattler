// SPDX-License-Identifier: Apache-2.0

// Baseline runs on disposable GitHub-hosted runners with read-only access.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	source   = "3237c1496bb7566637d2bacf51c67d8c984d4e56"
	tag      = "upstream-2026-12-17-3237c1496"
	bundle   = "876f402403dff73887087d40722ac24d5296bfe41920ddf827f811916625515f"
	compiler = "d1f3a4fe775e090cf5aea9930d5a35e694679372661772f3e90e0321d9f6937f"
	lz4      = "cf87893c62ecd02e38afd547baee3639db9272f0"
	acl      = "c013d7827a6eb3a6ec6624c62dda8d66d32caed7"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func run(dir, name string, args ...string) {
	log.Println(name, strings.Join(args, " "))
	start := time.Now()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
	check(cmd.Run())
	log.Printf("%s completed in %s", name, time.Since(start))
}

func head(dir, expected string) {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	check(err)
	if strings.TrimSpace(string(out)) != expected {
		log.Fatalf("expected %s, got %s", expected, out)
	}
	log.Println("commit", expected)
}

func verify(file, digest string) {
	f, err := os.Open(file)
	check(err)
	h := sha256.New()
	_, err = io.Copy(h, f)
	check(f.Close())
	check(err)
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != digest {
		log.Fatalf("%s: expected %s, got %s", file, digest, got)
	}
	log.Println(digest, file)
}

func download(file, url, digest string) {
	run(".", "curl", "--proto", "=https", "-fsSL", "-o", file, url)
	verify(file, digest)
}

func consumer(dir, name, pin string) {
	namePath := filepath.Join(dir, name)
	run(".", "git", "init", "-q", namePath)
	run(namePath, "git", "fetch", "--depth=1", "https://github.com/glebvmx/"+name+".git", pin)
	run(namePath, "git", "checkout", "--detach", "FETCH_HEAD")
	head(namePath, pin)
}

type status struct {
	Context, State, Description string
	Creator                     struct {
		ID          int64
		Type, Login string
	}
}

// The commit-specific endpoint returns newest first. Never fall back to
// an older success on a later rejection or an unrecognized author.
func verdict(rows []status, context, description string) (bool, error) {
	for _, row := range rows {
		if !strings.EqualFold(row.Context, context) {
			continue
		}
		if row.Creator.ID != 40228716 || row.Creator.Type != "User" || row.Creator.Login != "glebvmx" {
			return false, fmt.Errorf("untrusted author for %s", context)
		}
		if row.State == "pending" {
			return false, nil
		}
		if row.State != "success" || row.Description != description {
			return false, fmt.Errorf("latest %s status does not confirm these inputs", context)
		}
		return true, nil
	}
	return false, nil
}

// Evaluate the entire final decision against one GitHub response.
func allConfirmed(rows []status, required map[string]string) (bool, error) {
	if len(required) == 0 {
		return false, fmt.Errorf("no checks specified")
	}
	complete := true
	for context, digest := range required {
		ok, err := verdict(rows, context, digest)
		if err != nil {
			return false, err
		}
		complete = complete && ok
	}
	return complete, nil
}

// During the rename, accept either exact path only for the same repository.
func forkRepository() string {
	name := os.Getenv("GITHUB_REPOSITORY")
	if os.Getenv("GITHUB_REPOSITORY_ID") != "1520372976" {
		return ""
	}
	if name != "glebvmx/rattler" && name != "glebvmx/qedran" {
		return ""
	}
	return name
}

func bundleURL() (string, error) {
	name := forkRepository()
	if name == "" {
		// A local recovery may fetch the public bundle without GitHub metadata.
		// This fallback never authorizes a status request.
		if os.Getenv("GITHUB_ACTIONS") != "" || os.Getenv("GITHUB_REPOSITORY") != "" || os.Getenv("GITHUB_REPOSITORY_ID") != "" {
			return "", fmt.Errorf("wrong repository for source bundle")
		}
	}
	// Both immutable releases remain on the archived fork.
	return "https://github.com/glebvmx/rattle/releases/download/" + tag + "/anthropics-rattle.bundle", nil
}

func confirm(sha string, wait bool, suites ...string) {
	token := os.Getenv("GH_TOKEN")
	name := forkRepository()
	if token == "" || name == "" {
		log.Fatal("wrong repository or missing read token")
	}
	required := make(map[string]string)
	for _, suite := range suites {
		manifest, err := os.ReadFile("ci/stand/" + suite + ".sha256")
		check(err)
		if len(manifest) == 0 {
			log.Fatal("missing evidence pins")
		}
		context := "rattle/" + suite
		required[context] = fmt.Sprintf("evidence=%x", sha256.Sum256(manifest))
		log.Println(sha, context, required[context])
	}
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	url := "https://api.github.com/repos/" + name + "/commits/" + sha + "/statuses?per_page=100"
	deadline := time.Now().Add(45 * time.Minute)
	for {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		check(err)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := client.Do(req)
		check(err)
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			log.Fatalf("status API returned %d", res.StatusCode)
		}
		var rows []status
		err = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&rows)
		res.Body.Close()
		check(err)
		ok, err := allConfirmed(rows, required)
		check(err)
		if ok {
			log.Println("confirmed", sha, suites)
			return
		}
		if !wait || time.Until(deadline) < 30*time.Second {
			log.Fatal("missing recent confirmation for ", suites)
		}
		time.Sleep(30 * time.Second)
	}
}

// The Qedran snapshot starts a separate line of development. Reject unrelated
// roots, including a merge that would bring the old history back into HEAD.
func checkHistory() {
	const root = "d48cf27f3ca194407aef0a5d2ccafff062089e02"
	const previous = "f02b5b94df2cc488b106d8b60ede957c153b1c64"
	roots, err := exec.Command("git", "--no-replace-objects", "rev-list", "--max-parents=0", "HEAD").Output()
	check(err)
	if string(roots) != root+"\n" {
		log.Fatalf("expected the single Qedran root %s, got %q", root, roots)
	}
	run(".", "git", "--no-replace-objects", "merge-base", "--is-ancestor", source, previous)
	run(".", "git", "--no-replace-objects", "diff", "--exit-code", "--no-ext-diff", "--no-textconv", previous, root, "--")
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("expected integrity, [inputs-]upstream, [inputs-]lz4, [inputs-]acl, await or final")
	}
	sha := os.Getenv("EXPECTED_SHA")
	if !regexp.MustCompile("^[0-9a-f]{40}$").MatchString(sha) {
		log.Fatal("invalid commit")
	}
	head(".", sha)
	verify("ci/stand/compiler.sha256", "da5e2448ca2c705b4e5245e81a245f23aaa75d0c49912411729f4be997ead773")
	suite := os.Args[1]
	if suite == "final" || suite == "await" {
		confirm(sha, suite == "await", "upstream", "lz4", "acl")
		return
	}
	if suite == "integrity" {
		checkHistory()
		run(".", "git", "--no-replace-objects", "diff", "--exit-code", "--no-ext-diff", "--no-textconv", source, "HEAD", "--", "antt", "rattle", "skills", "x86-model", "AGENTS.md", "CLAUDE.md", "LICENSE", "NOTICE")
		run(".", "sha256sum", "--strict", "-c", "ci/build-inputs.sha256")
		return
	}
	tmp, err := os.MkdirTemp("", "rattle-")
	check(err)
	defer os.RemoveAll(tmp)
	// The public matrix verifies the inputs. Only the final job needs status access.
	name := strings.TrimPrefix(suite, "inputs-")
	switch name {
	case "upstream":
		archive := filepath.Join(tmp, "source.bundle")
		url, err := bundleURL()
		check(err)
		download(archive, url, bundle)
		run(tmp, "git", "clone", "-q", "-b", "main", archive, "source")
		root := filepath.Join(tmp, "source")
		head(root, source)
		run(root, "git", "fsck", "--full", "--strict")
	case "lz4":
		consumer(tmp, "rattle-rnd", lz4)
		root := filepath.Join(tmp, "rattle-rnd")
		verify(filepath.Join(root, "ci/stand/proofs.sha256"), "d0e1d125e9986aa4b347866af946c80fca4c210a6189af3d2630344c9b3a6c23")
		pin, err := os.ReadFile(filepath.Join(root, "ci/stand/toolchain.sha256"))
		check(err)
		if string(pin) != compiler+"  vendor/rattle/build/rattle\n" {
			log.Fatal("LZ4 requires a different compiler")
		}
		run(root, "sha256sum", "--strict", "-c", "delivery/inputs.sha256")
	case "acl":
		consumer(tmp, "rattle-acl-engine", acl)
		scripts := filepath.Join(tmp, "rattle-acl-engine", "scripts")
		toolchain := filepath.Join(scripts, "toolchain.sh")
		verify(toolchain, "40b4a978103b61632eebbfe877e94b5c3eb483a07243a2b4be9556511295fca6")
		verify(filepath.Join(scripts, "verify.sh"), "2808e117c946c9b86c5099857242fa3c6b579c3f64d9fe3022156ff04f95ead2")
		policy, err := os.ReadFile(toolchain)
		check(err)
		if !strings.Contains(string(policy), "\nsource_rev="+source+"\n") || !strings.Contains(string(policy), "\ncompiler="+compiler+"\n") {
			log.Fatal("ACL requires a different Rattle source or compiler")
		}
	default:
		log.Fatal("unknown suite")
	}
	if name == suite {
		confirm(sha, true, suite)
	}
}
