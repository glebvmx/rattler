// SPDX-License-Identifier: Apache-2.0
// Inventory dynamic symbols in the pinned Debian extraction.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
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

// For an unversioned import, search only the importing object's own
// DT_NEEDED closure. A name match is not a loader decision.
type inventory struct {
	needs   map[string][]string        // object path -> SONAMEs
	paths   map[string]string          // SONAME -> object path
	exports map[string]map[string]bool // symbol -> set of SONAMEs
	imports map[string][]elf.Symbol
}

func (inv *inventory) report() {
	for path, imports := range inv.imports {
		reachable := map[string]bool{}
		queue := append([]string(nil), inv.needs[path]...)
		for len(queue) > 0 {
			lib := queue[0]
			queue = queue[1:]
			if reachable[lib] {
				continue
			}
			if inv.paths[lib] == "" {
				log.Fatalf("unknown candidate %s", lib)
			}
			reachable[lib] = true
			queue = append(queue, inv.needs[inv.paths[lib]]...)
		}
		for _, sym := range imports {
			var matches []string
			for lib := range inv.exports[sym.Name] {
				if reachable[lib] {
					matches = append(matches, lib)
				}
			}
			sort.Strings(matches)
			names := strings.Join(matches, ",")
			if len(matches) == 0 {
				names = "-"
			}
			_, err := fmt.Printf("%s\t%s\t%d\t%d\t%s\n", path, sym.Name, elf.ST_BIND(sym.Info), len(matches), names)
			check(err)
		}
	}
}

// Explicit requests can use non-default versions. Unversioned imports
// have index 1 or no version table and only consider plain/default exports.
func selected(sym elf.Symbol, unversioned bool) bool {
	if !unversioned {
		return sym.VersionIndex.Index() >= 2
	}
	if !sym.HasVersion {
		return true
	}
	if sym.VersionIndex.Index() == 0 || sym.VersionIndex.IsHidden() {
		return false
	}
	return sym.Section != elf.SHN_UNDEF || sym.VersionIndex.Index() == 1
}

func inspect(path, provider string, data []byte, inv *inventory) {
	f, err := elf.NewFile(bytes.NewReader(data))
	check(err)
	defer f.Close()
	if f.SectionByType(elf.SHT_DYNSYM) == nil {
		return
	}
	symbols, err := f.DynamicSymbols()
	check(err)
	versions := f.SectionByType(elf.SHT_GNU_VERSYM)
	if versions == nil && inv == nil {
		return
	}
	if versions != nil && versions.Size != uint64(2*(len(symbols)+1)) {
		log.Fatalf("%s: inconsistent version table", path)
	}
	for _, sym := range symbols {
		if versions != nil && !sym.HasVersion {
			log.Fatalf("%s: unresolved version for %q", path, sym.Name)
		}
		if !selected(sym, inv != nil) {
			continue
		}
		bind := elf.ST_BIND(sym.Info)
		vis := elf.ST_VISIBILITY(sym.Other)
		kind, lib := "I", sym.Library
		if sym.Section == elf.SHN_UNDEF {
			if (inv == nil && lib == "") || (bind != elf.STB_GLOBAL && bind != elf.STB_WEAK) {
				log.Fatalf("%s: unexpected import %q", path, sym.Name)
			}
			if inv != nil {
				inv.imports[path] = append(inv.imports[path], sym)
				continue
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
			if inv != nil {
				if inv.exports[sym.Name] == nil {
					inv.exports[sym.Name] = map[string]bool{}
				}
				inv.exports[sym.Name][provider] = true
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
	unversioned := flag.Bool("unversioned", false, "list unversioned imports and reachable candidate names")
	flag.Parse()
	if flag.NArg() != 3 {
		log.Fatal("usage: elf-symbols [-unversioned] PACKAGES packages.files INPUTS")
	}
	root, err := os.OpenRoot(flag.Arg(0))
	check(err)
	defer root.Close()
	hashes := map[string]string{}
	for _, line := range table(flag.Arg(1), "f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3") {
		digest, path, ok := strings.Cut(line, "  .")
		if !ok {
			log.Fatal("unexpected file manifest format")
		}
		hashes[path] = digest
	}
	inputs := flag.Arg(2)
	var inv *inventory
	if *unversioned {
		inv = &inventory{
			needs:   map[string][]string{},
			paths:   map[string]string{},
			exports: map[string]map[string]bool{},
			imports: map[string][]elf.Symbol{},
		}
	}
	paths := map[string]string{}
	for _, line := range table(filepath.Join(inputs, "elf-dynamic.tsv"), "f150ff3bd938e8635232d3da4128eff2fcd9c8409b6992864e823732c0be590c") {
		fields := strings.Split(line, "\t")
		path := strings.TrimPrefix(fields[0], ".")
		paths[path] = ""
		if inv != nil && fields[1] == "NEEDED" {
			inv.needs[path] = append(inv.needs[path], fields[2])
		}
	}
	for _, line := range table(filepath.Join(inputs, "elf-transitive.tsv"), "cc12a68ab976aa1db88bd872d02f90a194e23c6f13b1c9f22453c410935d6848") {
		fields := strings.Split(line, "\t")
		if hashes[fields[2]] != fields[3] {
			log.Fatal("candidate hash mismatch")
		}
		paths[fields[2]] = fields[1]
		if inv != nil {
			inv.paths[fields[1]] = fields[2]
			if fields[4] != "-" {
				inv.needs[fields[2]] = strings.Split(fields[4], ",")
			}
		}
	}
	if len(paths) != 387 {
		log.Fatal("unexpected path count")
	}
	for path, provider := range paths {
		data, err := root.ReadFile(strings.TrimPrefix(path, "/"))
		check(err)
		verify(path, data, hashes[path])
		inspect(path, provider, data, inv)
	}
	if inv != nil {
		inv.report()
	}
}
