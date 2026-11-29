package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// runCatalog prints the registry's own rendered catalog. No hosted service.
func runCatalog(cfg config) error {
	if cfg.Registry == "" {
		return fmt.Errorf("set PALIMPSEREST_REGISTRY to the deployed registry path")
	}
	page, err := QRender(cfg.RPC, cfg.Registry, "")
	if err != nil {
		return err
	}
	fmt.Println(page)
	return nil
}

// runHash prints the canonical hash of every source file in a directory.
func runHash(args []string) error {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read %s: %w", dir, err)
	}
	files := map[string][]byte{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".gno") && name != "gnomod.toml" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		files[name] = data
	}
	if len(files) == 0 {
		return fmt.Errorf("no .gno files found in %s", dir)
	}
	fmt.Println(CanonicalHash(files))
	return nil
}
