package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// CanonicalHash hashes a source bundle deterministically: files in sorted
// name order, each contribution name + "\n" + content + "\n". The result is
// the same whether files came from vm/qfile or a local directory.
func CanonicalHash(files map[string][]byte) string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		h.Write([]byte(name))
		h.Write([]byte("\n"))
		h.Write(files[name])
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}
