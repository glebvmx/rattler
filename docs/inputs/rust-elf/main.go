// SPDX-License-Identifier: Apache-2.0
// Inventory regular ELF members without installing or executing Rust.
package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func pinned(file, hash string) []byte {
	b := must(os.ReadFile(file))
	if digest(b) != hash {
		log.Fatalf("unexpected digest for %s", file)
	}
	return b
}

func field(ss []string) string {
	if len(ss) == 0 {
		return "-"
	}
	return strings.Join(ss, ",")
}

func object(group, archive, name string, b []byte) string {
	f := must(elf.NewFile(bytes.NewReader(b)))
	defer f.Close()
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_X86_64 {
		log.Fatalf("unexpected ELF architecture for %s", name)
	}
	interp := "-"
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			if interp != "-" || string(must(io.ReadAll(p.Open()))) != "/lib64/ld-linux-x86-64.so.2\x00" {
				log.Fatalf("unexpected interpreter for %s", name)
			}
			interp = "/lib64/ld-linux-x86-64.so.2"
		}
	}
	fields := []string{group, archive, name, digest(b), strings.TrimPrefix(f.Type.String(), "ET_"), interp}
	for _, tag := range []elf.DynTag{elf.DT_SONAME, elf.DT_RPATH, elf.DT_RUNPATH, elf.DT_NEEDED} {
		fields = append(fields, field(must(f.DynString(tag))))
	}
	return strings.Join(fields, "\t")
}

func scan(group, archive string, data []byte) []string {
	decoder := "/usr/bin/xz"
	if strings.HasSuffix(archive, ".gz") {
		decoder = "/usr/bin/gzip"
	}
	cmd := exec.Command(decoder, "-dc")
	cmd.Env = []string{"LC_ALL=C"}
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = os.Stderr
	stream := must(cmd.StdoutPipe())
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	tr := tar.NewReader(stream)
	var rows []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		if h.Typeflag != tar.TypeReg {
			log.Fatalf("unexpected member type for %s", h.Name)
		}
		prefix := must(io.ReadAll(io.LimitReader(tr, 4)))
		if string(prefix) != elf.ELFMAG {
			continue
		}
		b := append(prefix, must(io.ReadAll(tr))...)
		rows = append(rows, object(group, archive, h.Name, b))
	}
	// Consume tar padding before checking the decompressor's exit status.
	must(io.Copy(io.Discard, stream))
	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
	return rows
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: main artifacts.tsv ARCHIVES")
	}
	table := pinned(os.Args[1], "b048d4ada324242de5532154c54ca79aef5a2f15270d9cfd124c5651f2440960")
	var rows []string
	for _, line := range strings.Split(string(table), "\n") {
		f := strings.Split(line, "\t")
		if f[0] != "rust-installer" && f[0] != "rust-bazel" {
			continue
		}
		if f[2] != "2026-08-15" {
			log.Fatal("unexpected channel date")
		}
		b := pinned(filepath.Join(os.Args[2], f[3]), f[3])
		rows = append(rows, scan(f[0], f[1], b)...)
	}
	sort.Strings(rows)
	must(fmt.Println(strings.Join(rows, "\n")))
}
