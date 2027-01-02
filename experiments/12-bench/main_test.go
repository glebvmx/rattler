package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestFixture(t *testing.T) {
	b := block()
	if !bytes.HasPrefix(b, []byte{0x1f, 'R', 1, 0}) {
		t.Fatal("expected offset one")
	}
	n := 1 + 15 + 4
	b = b[4:]
	for {
		n += int(b[0])
		last := b[0] != 255
		b = b[1:]
		if last {
			break
		}
	}
	if n+5 != size || string(b) != "\x50RRRRR" {
		t.Fatal("wrong LZ4 length or ending")
	}
}

func TestMedian(t *testing.T) {
	if median([]float64{9, 1, 3, 2}) != 2.5 || median([]float64{8, 2, 3}) != 3 {
		t.Fatal("wrong median")
	}
}

func TestPin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "decompress"), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := pinned(dir, "decompress", "wrong"); err == nil {
		t.Fatal("accepted invalid executable")
	}
}
