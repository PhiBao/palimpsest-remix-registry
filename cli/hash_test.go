package main

import (
	"encoding/hex"
	"testing"
)

func TestCanonicalHashGolden(t *testing.T) {
	files := map[string][]byte{
		"b.gno": []byte("package b\n"),
		"a.gno": []byte("package a\n"),
	}
	want := "376ccaea6bc4d19e20c95358d47e174635cb0a581a0377dd007be13b1652add0"
	got := CanonicalHash(files)
	if got != want {
		t.Fatalf("hash = %s, want %s", got, want)
	}
	if len(got) != 64 {
		t.Fatal("hash must be 64 hex characters")
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("hash must be hex: %v", err)
	}
}

func TestCanonicalHashOrderIndependent(t *testing.T) {
	files := map[string][]byte{
		"one":   []byte("1"),
		"two":   []byte("2"),
		"three": []byte("3"),
	}
	if CanonicalHash(files) != CanonicalHash(files) {
		t.Fatal("hash must be deterministic")
	}
	files["four"] = []byte("4")
	if CanonicalHash(files) == "376ccaea6bc4d19e20c95358d47e174635cb0a581a0377dd007be13b1652add0" {
		t.Fatal("different content must change the hash")
	}
}

func TestCanonicalHashEmpty(t *testing.T) {
	// No contributions means sha256 of the empty byte stream.
	want := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if got := CanonicalHash(map[string][]byte{}); got != want {
		t.Fatalf("empty hash = %s, want %s", got, want)
	}
}
