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
	dryRun := false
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
		case "--dry-run":
			dryRun = true
		}
	}
	if parent == "" || child == "" {
		return fmt.Errorf("fork needs --parent <deployed-path> --as <your-realm-path>")
	}
	if cfg.Registry == "" {
		return fmt.Errorf("set PALIMPSEREST_REGISTRY to the deployed registry path")
	}
	if !dryRun {
		cfg.Pass = readPassphrase()
	}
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
	if declaredPackageOf(files) == "" {
		return fmt.Errorf("could not read package declaration from parent source")
	}
	// The hash covers the exact bundle that will be deployed, including the
	// attribution module that imports p/lineage/v1. The child name is known
	// before hashing; the registry id is not, so the module uses the parent's
	// work id as a stable citation label.
	preHash := map[string][]byte{}
	for name, src := range files {
		preHash[name] = append([]byte{}, src...)
	}
	placeholder := ExpectedBundle(preHash, childName, parent, work.Owner, strings.Repeat("0", 64), work.ID)
	delete(placeholder, "attribution.gno")
	hash := CanonicalHash(placeholder)
	deployed := ExpectedBundle(preHash, childName, parent, work.Owner, hash, work.ID)
	if dryRun {
		fmt.Println("DRY RUN — nothing signed, nothing deployed, nothing registered")
		fmt.Printf("parent: %s (work №%d, author %s, fee %d ugnot)\n", parent, work.ID, work.Owner, work.Fee)
		fmt.Printf("child: %s (package %s)\n", child, childName)
		fmt.Printf("source files: %s\n", sortedKeys(preHash))
		fmt.Printf("source hash: %s\n", hash)
		fmt.Printf("bundle: %d files including attribution.gno importing %s\n", len(deployed), lineagePackage)
		fmt.Printf("deploy command: gnokey maketx addpkg -pkgpath %s -pkgdir forks/%s\n", child, childName)
		fmt.Printf("receipt after real run: %s:f/<id>\n", cfg.Registry)
		return nil
	}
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
	oldName := declaredPackageOf(files)
	attr := fmt.Sprintf("# Attribution\n\n- Parent: `%s`\n- Parent author: `%s`\n- Registry: `%s`\n- Canonical source hash (parent bundle): `%s`\n- Fork path: `%s`\n- Package declaration renamed from `%s` to `%s` to match the child path.\n- `attribution.gno` imports `p/lineage/v1` and serves the parent, hash and author from the child itself.\n\nLineage is registered on-chain. The verifier re-fetches both sources from RPC, applies the same rename, and recomputes this hash independently.\n",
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
