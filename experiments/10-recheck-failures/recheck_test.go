// SPDX-License-Identifier: Apache-2.0

// Exercise the complete bootstrap recheck driver with synthetic subprocesses.
package failures

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func mark(stage string) {
	log, err := os.OpenFile(os.Getenv("TRACE"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	must(err)
	_, err = fmt.Fprintln(log, stage)
	must(err)
	must(log.Close())
	if os.Getenv("FAULT") == stage {
		fmt.Fprintln(os.Stderr, "fixture refused "+stage)
		os.Exit(42)
	}
}

// These records only exercise the driver's text processing. They carry no proof.
func quoted() {
	fmt.Println(`"Quoted-1.item" : "Prim.Unit"
"Quoted-1.item" = record {}
"Quoted-1.code" = record {}`)
}

func listing() {
	fmt.Println("fixture\nnative extensions enabled")
	fmt.Println(`"Listing.claim" : placeholder`)
}

// Invoke this test binary under each tool's name, with no external build tools.
func TestMain(m *testing.M) {
	args := os.Args[1:]
	cache := func(name string) {
		must(os.WriteFile(filepath.Join(os.Getenv("ANTT_CACHE_DIR"), name+".oantt"), nil, 0600))
	}
	switch filepath.Base(os.Args[0]) {
	case "sed":
		// Deliver the complete listing before failing the first command of
		// the items pipeline. The subsequent awk and sort can both succeed.
		cmd := exec.Command("/usr/bin/sed", args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		must(cmd.Run())
		if len(args) == 3 && args[0] == "-n" && args[2] == os.Getenv("FAULT") {
			fmt.Fprintln(os.Stderr, "fixture refused "+args[2])
			os.Exit(42)
		}
	case "generate.sh":
		mark("mounts")
	case "antt-tool":
		switch args[len(args)-1] {
		case "claim/Claim/src/All.antt":
			mark("claim")
			cache("Claim.Wanted")
		case "src/Loaded.antt":
			mark("terms")
		case "src/All.antt":
			mark("backend")
			for _, name := range []string{"Whole", "Statics", "Indices", "Mir1"} {
				cache("Build." + name)
			}
		default:
			if args[0] != "print" {
				panic("unexpected antt command")
			}
			mark("statement")
			fmt.Println(`sealed "Program.theorem" "Quoted-1.code" "Fixture.main-guarantee" max_type_depth (lit nat [2])) (lit nat [1])`)
		}
	case "antt-core":
		if args[0] != "--kernel" || args[1] != "both" {
			panic("driver did not request both kernels")
		}
		switch args[len(args)-1] {
		case "claim.core.antt":
			mark("claim-core")
			listing()
		case "quoted.core.antt":
			mark("quote")
			quoted()
		case "final.core.antt":
			mark("final")
			listing()
			fmt.Print(strings.Repeat("-- it rests on placeholder; axioms: none\n", 2))
		default:
			panic("unexpected core command")
		}
	case "listing":
		if args[0] == "file" {
			mark("file")
			_, err := io.Copy(os.Stdout, os.Stdin)
			must(err)
		} else if args[0] == "terms" {
			mark("terms-mir")
			quoted()
		} else {
			panic("unexpected listing command")
		}
	case "assemble.sh":
		must(os.WriteFile(args[0], []byte("placeholder"), 0600))
		mark("assemble")
		if os.Getenv("FAULT") == "changed" {
			must(os.WriteFile("src/Indices.antt", []byte("changed"), 0600))
		}
	default:
		os.Exit(m.Run())
	}
	os.Exit(0)
}

func fixture(t *testing.T) string {
	root := t.TempDir()
	for _, dir := range []string{"bootstrap/recheck/claims", "bootstrap/mounts", "bootstrap/proof",
		"logic/generated", "compiler", "antt/lib", "antt/port", "verdict"} {
		must(os.MkdirAll(filepath.Join(root, dir), 0700))
	}
	for _, file := range []string{"imports", "modules.sh", "recheck/recheck.sh", "recheck/claim.sh",
		"recheck/Terms.antt", "recheck/Result.antt", "recheck/quote.awk",
		"recheck/claims/verified.same", "recheck/claims/verified.antt"} {
		data, err := os.ReadFile(filepath.Join("../../rattle/bootstrap", file))
		must(err)
		must(os.WriteFile(filepath.Join(root, "bootstrap", file), data, 0700))
	}
	for _, file := range []string{"bootstrap/recheck/claims/verified.crates", "verdict/Quoted-1.oantt", "verdict/Program.oantt"} {
		must(os.WriteFile(filepath.Join(root, file), nil, 0600))
	}
	for _, dir := range []string{"bootstrap/proof", "logic/generated"} {
		body := fmt.Sprintf("{\n  \"name\": \"%s\",\n  \"mounts\": {}\n}\n", filepath.Base(dir))
		must(os.WriteFile(filepath.Join(root, dir, "antt-project.json"), []byte(body), 0600))
	}
	self, err := os.Executable()
	must(err)
	for _, name := range []string{"antt-tool", "antt-core", "listing", "bootstrap/mounts/generate.sh", "bootstrap/assemble.sh"} {
		must(os.Symlink(self, filepath.Join(root, name)))
	}
	return root
}

func TestRecheck(t *testing.T) {
	exerciseDriver(t, false)
}

func TestRND01Candidate(t *testing.T) {
	exerciseDriver(t, true)
}

func exerciseDriver(t *testing.T, candidate bool) {
	stages := strings.Fields("mounts claim claim-core statement terms quote file terms-mir backend final assemble")
	// The original script compares the emitted bytes and ignores the failed
	// producer in process substitution. Record this as a regression witness.
	last, exit := "assemble", 0
	if candidate {
		last, exit = "final", 42
	}
	for _, tc := range []struct {
		fault, last, diagnostic string
		exit                    int
	}{
		{"control", "assemble", " meets ", 0},
		{"link", "", "a cache has a link or a special file", 1},
		{"claim", "claim", "fixture refused claim", 1},
		{"claim-core", "claim-core", "fixture refused claim-core", 42},
		{"quote", "quote", "fixture refused quote", 42},
		{"mir", "terms-mir", "the file's limits or main aren't the proof's", 1},
		{"depth", "terms-mir", "the proof isn't for a type depth of 3", 1},
		{"backend", "backend", "fixture refused backend", 1},
		{"final", "final", "fixture refused final", 42},
		{"claim.listing", last, "fixture refused claim.listing", exit},
		{"final.listing", last, "fixture refused final.listing", exit},
		{"assemble", "assemble", "fixture refused assemble", 42},
		{"changed", "assemble", "the program has changed", 1},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			root := fixture(t)
			if candidate {
				patch, err := filepath.Abs("../01-recheck/candidate.patch")
				must(err)
				// The fixture root corresponds to the rattle/ subdirectory.
				apply := exec.Command("git", "apply", "--no-index", "-p2", patch)
				apply.Dir = root
				if out, err := apply.CombinedOutput(); err != nil {
					t.Fatalf("apply candidate: %v\n%s", err, out)
				}
			}
			out := root + "/output"
			// A caller may select an output inside WORK. No intermediate
			// listing may occupy that name when the second producer fails.
			if tc.fault == "final.listing" {
				must(os.MkdirAll(root+"/work", 0700))
				out = root + "/work/claim.items"
			}
			must(os.WriteFile(out, []byte("stale"), 0700))
			header := []byte{2, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0}
			depth := "2"
			path := "/usr/bin:/bin"
			switch tc.fault {
			case "claim.listing", "final.listing":
				self, err := os.Executable()
				must(err)
				must(os.Symlink(self, root+"/sed"))
				path = root + ":" + path
			case "link":
				must(os.Symlink("Program.oantt", root+"/verdict/link"))
			case "mir":
				header[4]++
			case "depth":
				depth = "3"
			}
			must(os.WriteFile(root+"/mir", header, 0600))
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, root+"/bootstrap/recheck/recheck.sh", "verified", out, root+"/verdict")
			cmd.Dir = root
			cmd.Env = []string{"PATH=" + path, "TMPDIR=" + root, "WORK=" + root + "/work",
				"ANTT=" + root + "/antt-tool", "ANTT_CORE=" + root + "/antt-core", "KERNEL=both",
				"MIR=" + root + "/mir", "LISTING=" + root + "/listing", "RUN_UNDER=", "MAX_TYPE_DEPTH=" + depth,
				"TRACE=" + root + "/trace", "FAULT=" + tc.fault}
			b, err := cmd.CombinedOutput()
			if files, err := filepath.Glob(root + "/work/.items.*"); err != nil || len(files) != 0 {
				t.Fatalf("unexpected extraction scratch space: %v (%v)", files, err)
			}
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.exit || !strings.Contains(string(b), tc.diagnostic) {
				t.Fatalf("want exit %d and %q, got %v\n%s", tc.exit, tc.diagnostic, err, b)
			}
			trace, err := os.ReadFile(root + "/trace")
			if err != nil && !(tc.last == "" && os.IsNotExist(err)) {
				t.Fatal(err)
			}
			if want := stages[:slices.Index(stages, tc.last)+1]; !slices.Equal(strings.Fields(string(trace)), want) {
				t.Fatalf("want stages %v, got %s", want, trace)
			}
			if tc.exit == 0 {
				got, err := os.ReadFile(out)
				if err != nil || string(got) != "placeholder" || !strings.Contains(string(b), " meets ") {
					t.Fatalf("expected published marker and success message: %v\n%s", err, b)
				}
			} else if _, err := os.Lstat(out); !os.IsNotExist(err) || strings.Contains(string(b), " meets ") {
				t.Fatalf("output or success message survived refusal: %v\n%s", err, b)
			}
		})
	}
}
