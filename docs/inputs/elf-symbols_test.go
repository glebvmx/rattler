// SPDX-License-Identifier: Apache-2.0
package main

import (
	"debug/elf"
	"testing"
)

func TestSelected(t *testing.T) {
	for _, tc := range []struct {
		label           string
		sym             elf.Symbol
		plain, explicit bool
	}{
		{"no table", elf.Symbol{}, true, false},
		{"local", elf.Symbol{HasVersion: true}, false, false},
		{"global", elf.Symbol{HasVersion: true, VersionIndex: 1}, true, false},
		{"versioned import", elf.Symbol{HasVersion: true, VersionIndex: 2}, false, true},
		{"default export", elf.Symbol{Section: 1, HasVersion: true, VersionIndex: 2}, true, true},
		{"non-default export", elf.Symbol{Section: 1, HasVersion: true, VersionIndex: 0x8002}, false, true},
	} {
		if selected(tc.sym, true) != tc.plain || selected(tc.sym, false) != tc.explicit {
			t.Errorf("wrong selection for %s", tc.label)
		}
	}
}

// Two paths lead to C. D exports the same names but is unreachable.
func Example() {
	inv := inventory{
		needs: map[string][]string{"/app": {"B", "A"}, "/a": {"C"}, "/b": {"C"}},
		paths: map[string]string{"A": "/a", "B": "/b", "C": "/c", "D": "/d"},
		exports: map[string]map[string]bool{
			"outside":   {"D": true},
			"indirect":  {"C": true, "D": true},
			"ambiguous": {"A": true, "C": true, "D": true},
		},
		imports: map[string][]elf.Symbol{"/app": {
			{Name: "outside", Info: elf.ST_INFO(elf.STB_WEAK, elf.STT_FUNC)},
			{Name: "indirect", Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_FUNC)},
			{Name: "ambiguous", Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_FUNC)},
		}},
	}
	inv.report()
	// Output:
	// /app	outside	2	0	-
	// /app	indirect	1	1	C
	// /app	ambiguous	1	2	A,C
}
