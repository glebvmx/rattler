// SPDX-License-Identifier: Apache-2.0
// Inventory versioned dynamic symbols in the pinned Debian extraction.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func verify(path string, data []byte, digest string) {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		log.Fatalf("unexpected SHA-256 for %s", path)
	}
}

func table(path, digest string) []string {
	data, err := os.ReadFile(path)
	check(err)
	verify(path, data, digest)
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func inspect(path, provider string, data []byte) {
	f, err := elf.NewFile(bytes.NewReader(data))
	check(err)
	defer f.Close()
	if f.SectionByType(elf.SHT_DYNSYM) == nil {
		return
	}
	symbols, err := f.DynamicSymbols()
	check(err)
	versions := f.SectionByType(elf.SHT_GNU_VERSYM)
	if versions == nil {
		return
	}
	if versions.Size != uint64(2*(len(symbols)+1)) {
		log.Fatalf("%s: inconsistent version table", path)
	}
	for _, sym := range symbols {
		if !sym.HasVersion {
			log.Fatalf("%s: unresolved version for %q", path, sym.Name)
		}
		if sym.VersionIndex.Index() < 2 {
			continue
		}
		bind := elf.ST_BIND(sym.Info)
		vis := elf.ST_VISIBILITY(sym.Other)
		kind, lib := "I", sym.Library
		if sym.Section == elf.SHN_UNDEF {
			if lib == "" || (bind != elf.STB_GLOBAL && bind != elf.STB_WEAK) {
				log.Fatalf("%s: unexpected import %q", path, sym.Name)
			}
		} else {
			// A definition must use this candidate's own version table.
			// Ignore absolute version labels emitted by the linker.
			if provider == "" || sym.Library != "" || (sym.Section == elf.SHN_ABS && sym.Name == sym.Version) {
				continue
			}
			const gnuUnique = 10
			if bind != elf.STB_GLOBAL && bind != elf.STB_WEAK && bind != gnuUnique {
				continue
			}
			if vis != elf.STV_DEFAULT && vis != elf.STV_PROTECTED {
				continue
			}
			kind, lib = "D", provider
		}
		// A non-default version is eligible for an explicit version request.
		_, err := fmt.Printf("%s\t%s\t%s\t%s\t%s\t%d\t%d\n", kind, path, lib, sym.Version, sym.Name, bind, vis)
		check(err)
	}
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 {
		log.Fatal("usage: elf-symbols PACKAGES packages.files INPUTS")
	}
	root, err := os.OpenRoot(os.Args[1])
	check(err)
	defer root.Close()
	hashes := map[string]string{}
	for _, line := range table(os.Args[2], "f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3") {
		digest, path, ok := strings.Cut(line, "  .")
		if !ok {
			log.Fatal("unexpected file manifest format")
		}
		hashes[path] = digest
	}
	inputs := os.Args[3]
	paths := map[string]string{}
	for _, line := range table(filepath.Join(inputs, "elf-dynamic.tsv"), "f150ff3bd938e8635232d3da4128eff2fcd9c8409b6992864e823732c0be590c") {
		path, _, _ := strings.Cut(line, "\t")
		paths[strings.TrimPrefix(path, ".")] = ""
	}
	for _, line := range table(filepath.Join(inputs, "elf-transitive.tsv"), "cc12a68ab976aa1db88bd872d02f90a194e23c6f13b1c9f22453c410935d6848") {
		fields := strings.Split(line, "\t")
		if hashes[fields[2]] != fields[3] {
			log.Fatal("candidate hash mismatch")
		}
		paths[fields[2]] = fields[1]
	}
	if len(paths) != 387 {
		log.Fatal("unexpected path count")
	}
	for path, provider := range paths {
		data, err := root.ReadFile(strings.TrimPrefix(path, "/"))
		check(err)
		verify(path, data, hashes[path])
		inspect(path, provider, data)
	}
}
