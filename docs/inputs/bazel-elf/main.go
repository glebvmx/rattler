// SPDX-License-Identifier: Apache-2.0
// Inspect the pinned Bazel launcher and outer ZIP members without running them.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"sort"
	"strings"
)

const (
	bazelPin    = "7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c"
	manifestPin = "f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3"
	dir         = "usr/lib/x86_64-linux-gnu/"
	loader      = "ld-linux-x86-64.so.2"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func pinned(file, pin string) []byte {
	data := must(os.ReadFile(file))
	if digest(data) != pin {
		log.Fatalf("unexpected digest for %s", file)
	}
	return data
}

func parse(data []byte) *elf.File {
	f := must(elf.NewFile(bytes.NewReader(data)))
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_X86_64 {
		log.Fatal("unexpected ELF architecture")
	}
	return f
}

func field(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ",")
}

type candidate struct{ file, hash string }

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 {
		log.Fatal("usage: main BAZEL PACKAGES packages.files")
	}
	data := pinned(os.Args[1], bazelPin)
	root := must(os.OpenRoot(os.Args[2]))
	defer root.Close()
	hashes := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(pinned(os.Args[3], manifestPin))), "\n") {
		hash, file, ok := strings.Cut(line, "  ./")
		if !ok {
			log.Fatal("bad manifest line")
		}
		hashes[file] = hash
	}

	var rows []string
	needs := map[string]int{}
	bundled := map[string][]candidate{}
	inspect := func(name string, b []byte) {
		f := parse(b)
		defer f.Close()
		interp := "-"
		for _, p := range f.Progs {
			if p.Type == elf.PT_INTERP {
				if interp != "-" || string(must(io.ReadAll(p.Open()))) != "/lib64/"+loader+"\x00" {
					log.Fatalf("unexpected interpreter in %s", name)
				}
				interp = "/lib64/" + loader
			}
		}
		soname := field(must(f.DynString(elf.DT_SONAME)))
		if soname != "-" && soname == path.Base(name) {
			bundled[soname] = append(bundled[soname], candidate{name, digest(b)})
		}
		libs := must(f.DynString(elf.DT_NEEDED))
		for _, lib := range libs {
			needs[lib]++
		}
		rows = append(rows, strings.Join([]string{name, interp, soname, field(must(f.DynString(elf.DT_RPATH))), field(must(f.DynString(elf.DT_RUNPATH))), field(libs)}, "\t"))
	}
	inspect("bazel", data)
	z := must(zip.NewReader(bytes.NewReader(data), int64(len(data))))
	for _, member := range z.File {
		r := must(member.Open())
		b := must(io.ReadAll(r))
		if err := r.Close(); err != nil {
			log.Fatal(err)
		}
		if bytes.HasPrefix(b, []byte(elf.ELFMAG)) {
			inspect(member.Name, b)
		}
	}

	// The pinned package set uses two relative links for the interpreter
	// and at most one same-directory link for a library name.
	if must(root.Readlink("lib64")) != "usr/lib64" || must(root.Readlink("usr/lib64/"+loader)) != "../lib/x86_64-linux-gnu/"+loader {
		log.Fatal("unexpected loader links")
	}
	var providers []string
	for lib, count := range needs {
		var c candidate
		switch len(bundled[lib]) {
		case 0:
			file := dir + lib
			if must(root.Lstat(file)).Mode()&os.ModeSymlink != 0 {
				target := must(root.Readlink(file))
				if target != path.Base(target) {
					log.Fatal("unexpected library link")
				}
				file = dir + target
			}
			b := must(root.ReadFile(file))
			if digest(b) != hashes[file] {
				log.Fatalf("unexpected package bytes for %s", lib)
			}
			f := parse(b)
			if f.Type != elf.ET_DYN || field(must(f.DynString(elf.DT_SONAME))) != lib {
				log.Fatalf("unexpected candidate for %s", lib)
			}
			f.Close()
			c = candidate{"/" + file, hashes[file]}
		case 1:
			c = bundled[lib][0]
		default:
			log.Fatalf("multiple embedded candidates for %s", lib)
		}
		providers = append(providers, fmt.Sprintf("%s\t%d\t%s\t%s", lib, count, c.file, c.hash))
	}
	sort.Strings(providers)
	sort.Strings(rows)
	out := must(os.OpenFile("providers.tsv", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	must(fmt.Fprintln(out, strings.Join(providers, "\n")))
	if err := out.Close(); err != nil {
		log.Fatal(err)
	}
	must(fmt.Println(strings.Join(rows, "\n")))
}
