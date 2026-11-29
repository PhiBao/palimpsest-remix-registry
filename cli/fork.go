package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type catalogWork struct {
	ID    int64  `json:"id"`
	Path  string `json:"path"`
	Title string `json:"title"`
	Owner string `json:"owner"`
	Fee   int64  `json:"fee"`
}

// qevalString strips the VM's `(<value> <type>)` envelope around a string.
func qevalString(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "(\"") && strings.HasSuffix(raw, "\" string)") {
		literal := raw[2 : len(raw)-9]
		// The envelope quotes were stripped; restore them so the JSON
		// decoder unescapes the embedded string correctly.
		literal = "\"" + literal + "\""
		var s string
		if err := json.Unmarshal([]byte(literal), &s); err != nil {
			return "", fmt.Errorf("decode qeval string: %w", err)
		}
		return s, nil
	}
	return "", fmt.Errorf("unexpected qeval response: %s", raw)
}

func readWork(cfg config, parent string) (catalogWork, error) {
	raw, err := QueryRPC(cfg.RPC, "vm/qeval", cfg.Registry+".CatalogJSON()")
	if err != nil {
		return catalogWork{}, err
	}
	jsonText, err := qevalString(raw)
	if err != nil {
		return catalogWork{}, err
	}
	var works []catalogWork
	if err := json.Unmarshal([]byte(jsonText), &works); err != nil {
		return catalogWork{}, fmt.Errorf("decode catalog: %w", err)
	}
	for _, w := range works {
		if w.Path == parent {
			return w, nil
		}
	}
	return catalogWork{}, fmt.Errorf("parent is not registered in %s: %s", cfg.Registry, parent)
}

func childPackageName(child string) (string, error) {
	parts := strings.Split(child, "/")
	name := parts[len(parts)-1]
	if name == "" {
		return "", fmt.Errorf("child path has no package name")
	}
	for i, r := range name {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_'
		digit := r >= '0' && r <= '9'
		if !(letter || (i > 0 && digit)) {
			return "", fmt.Errorf("child package name %q must be a Go identifier (letters, digits, underscore; no hyphen)", name)
		}
	}
	return name, nil
}

// renamePackage changes only the package declaration so the forked source can
// be deployed at the child path. The canonical hash is taken afterwards, so it
// describes exactly the bytes that go on chain.
func renamePackage(src []byte, oldName, newName string) []byte {
	from := []byte("package " + oldName)
	to := []byte("package " + newName)
	idx := strings.Index(string(src), string(from))
	if idx < 0 {
		return src
	}
	out := append([]byte{}, src[:idx]...)
	out = append(out, to...)
	out = append(out, src[idx+len(from):]...)
	return out
}

func declaredPackage(src []byte) string {
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			return strings.Fields(line)[1]
		}
	}
	return ""
}

// runFork enumerates a deployed parent's source, deploys a verbatim fork under
// the user's own namespace, and registers the lineage with the exact fee.
func runFork(cfg config, args []string) error {
	parent, child := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--parent":
			i++
			if i < len(args) {
				parent = args[i]
			}
		case "--as":
			i++
			if i < len(args) {
				child = args[i]
			}
		}
	}
	if parent == "" || child == "" {
		return fmt.Errorf("fork needs --parent <deployed-path> --as <your-realm-path>")
	}
	if cfg.Registry == "" {
		return fmt.Errorf("set PALIMPSEREST_REGISTRY to the deployed registry path")
	}
	cfg.Pass = readPassphrase()
	work, err := readWork(cfg, parent)
	if err != nil {
		return err
	}

	listing, err := QFile(cfg.RPC, parent, "")
	if err != nil {
		return fmt.Errorf("cannot read parent source at %s (expected a deployed realm path without render args). Check it in gnoweb at %s/r/%s, then retry palifork fork: %w",
			parent, publicWeb(cfg.RPC), strings.TrimPrefix(parent, "gno.land"), err)
	}
	names := strings.Fields(listing)
	files := map[string][]byte{}
	for _, name := range names {
		if !strings.HasSuffix(name, ".gno") {
			continue
		}
		src, err := QFile(cfg.RPC, parent, name)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", name, err)
		}
		files[name] = []byte(src)
	}
	if len(files) == 0 {
		return fmt.Errorf("no .gno source files found at %s", parent)
	}
	childName, err := childPackageName(child)
	if err != nil {
		return err
	}
	oldName := ""
	for _, src := range files {
		if oldName = declaredPackage(src); oldName != "" {
			break
		}
	}
	if oldName == "" {
		return fmt.Errorf("could not read package declaration from parent source")
	}
	deployed := map[string][]byte{}
	for name, src := range files {
		deployed[name] = renamePackage(src, oldName, childName)
	}
	hash := CanonicalHash(deployed)
	dir := filepath.Join("forks", childName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	mod := "module = " + fmt.Sprintf("%q", child) + "\n\ngno = \"0.9\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte(mod), 0o644); err != nil {
		return err
	}
	for name, src := range deployed {
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o644); err != nil {
			return err
		}
	}
	attr := fmt.Sprintf("# Attribution\n\n- Parent: `%s`\n- Parent author: `%s`\n- Registry: `%s`\n- Canonical source hash (deployed bundle): `%s`\n- Fork path: `%s`\n- Package declaration renamed from `%s` to `%s` to match the child path.\n\nLineage is registered on-chain. The verifier re-fetches both sources from RPC, applies the same rename, and recomputes this hash independently.\n",
		parent, work.Owner, cfg.Registry, hash, child, oldName, childName)
	if err := os.WriteFile(filepath.Join(dir, "ATTRIBUTION.md"), []byte(attr), 0o644); err != nil {
		return err
	}
	fmt.Printf("1/3 fetched %d source files from %s; hash %s\n", len(files), parent, hash)
	fmt.Printf("2/3 deploying %s from %s\n", child, dir)
	out, err := GnokeyAddPkg(cfg.RPC, cfg.Chain, cfg.Key, cfg.Pass, child, dir)
	if err != nil {
		return fmt.Errorf("addpkg failed for %s (check faucet balance with `gnokey query bank/balances/<your-address> -remote %s`, and confirm PALIMPSEREST_CHAIN matches the node). Recovery: retry palifork fork. %w\n%s",
			child, cfg.RPC, err, out)
	}
	fmt.Println(strings.TrimSpace(out))
	fmt.Printf("3/3 registering fork with exact fee %d ugnot\n", work.Fee)
	out, err = GnokeyCall(cfg.RPC, cfg.Chain, cfg.Key, cfg.Pass, cfg.Registry,
		"RegisterFork", []string{parent, child, hash}, work.Fee)
	if err != nil {
		return fmt.Errorf("fork was deployed but registration failed. If the work fee changed, re-read terms and retry palifork fork; if the child is already registered, open %s/r/%s:w/<id>. %w\n%s",
			publicWeb(cfg.RPC), strings.TrimPrefix(cfg.Registry, "gno.land"), err, out)
	}
	fmt.Println(strings.TrimSpace(out))
	fmt.Printf("Fork complete. Receipt: %s:w/<id>\n", cfg.Registry)
	return nil
}
