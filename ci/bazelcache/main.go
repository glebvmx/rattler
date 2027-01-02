// SPDX-License-Identifier: Apache-2.0

// Verify the Rattle-only Bazel payloads from a trusted fork checkout.
package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// SHA-256 of the sorted, LF-terminated payload hashes from the second host.
const inventory = "ad67ddeebc03a1a76ce192dde42630b0eb94ea2bbb97bf36ee1e262bf21836ab"

var digest = regexp.MustCompile("^[0-9a-f]{64}$")

func pins(repo string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(repo, "rattle/MODULE.bazel.lock"))
	if err != nil {
		return nil, err
	}
	var lock struct {
		RegistryFileHashes map[string]string
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	const root = "https://bcr.bazel.build/bazel_registry.json"
	if lock.RegistryFileHashes[root] != "not found" {
		return nil, fmt.Errorf("unexpected registry root record")
	}
	want := make(map[string]string)
	for url, hash := range lock.RegistryFileHashes {
		if url != root {
			want[hash] = url
		}
	}
	if len(want) != 197 || len(lock.RegistryFileHashes) != 198 {
		return nil, fmt.Errorf("expected 197 distinct registry hashes and one absent root")
	}

	f, err := os.Open(filepath.Join(repo, "docs/inputs/artifacts.tsv"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		switch row[0] {
		case "crate":
			// Present in Cargo's inventory but absent from this Bazel fetch.
			switch row[1] {
			case "proc-macro2", "quote", "serde", "serde_derive", "syn", "unicode-ident":
				continue
			}
		case "crate-extra", "module", "patch", "rust-bazel":
		default:
			continue
		}
		if _, ok := want[row[3]]; ok {
			return nil, fmt.Errorf("duplicate payload hash for %s", row[1])
		}
		want[row[3]] = strings.Join(row[:3], " ")
	}
	var hashes []string
	for hash := range want {
		if !digest.MatchString(hash) {
			return nil, fmt.Errorf("invalid SHA-256 %q", hash)
		}
		hashes = append(hashes, hash)
	}
	sort.Strings(hashes)
	sum := sha256.Sum256([]byte(strings.Join(hashes, "\n") + "\n"))
	if len(want) != 240 || fmt.Sprintf("%x", sum) != inventory {
		return nil, fmt.Errorf("public pins differ from the Rattle-only inventory (%d hashes, %x)", len(want), sum)
	}
	return want, nil
}

func checkObject(dir, hash string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			return err
		}
		id, marker := strings.CutPrefix(file.Name(), "id-")
		emptyMarker := marker && digest.MatchString(id) && info.Size() == 0
		if !info.Mode().IsRegular() || (file.Name() != "file" && !emptyMarker) {
			return fmt.Errorf("unexpected entry %q", file.Name())
		}
	}
	f, err := os.Open(filepath.Join(dir, "file"))
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != hash {
		return fmt.Errorf("payload SHA-256 is %s", got)
	}
	return nil
}

func verify(root string, want map[string]string) error {
	// ReadDir follows the kernel path, while Join cleans it lexically.
	for _, part := range strings.Split(root, string(filepath.Separator)) {
		if part == ".." {
			return fmt.Errorf("cache path must not contain .. components")
		}
	}
	root = strings.TrimRight(root, "/")
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a SHA-256 cache directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, entry := range entries {
		hash := entry.Name()
		label, ok := want[hash]
		if !ok || !entry.IsDir() {
			return fmt.Errorf("unexpected cache entry %q", hash)
		}
		if err := checkObject(filepath.Join(root, hash), hash); err != nil {
			return fmt.Errorf("%s (%s): %w", hash, label, err)
		}
		seen[hash] = true
	}
	for hash, label := range want {
		if !seen[hash] {
			return fmt.Errorf("missing %s (%s)", hash, label)
		}
	}
	return nil
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 || os.Args[1] == "" {
		log.Fatal("usage: go run ci/bazelcache/main.go CACHE/repos/content_addressable/sha256")
	}
	want, err := pins(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := verify(os.Args[1], want); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Rattle-only Bazel cache: %d payloads verified, inventory %s\n", len(want), inventory)
}
