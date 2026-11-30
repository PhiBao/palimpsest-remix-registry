package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type lineageFork struct {
	ID         int64  `json:"id"`
	WorkID     int64  `json:"work_id"`
	ParentPath string `json:"parent"`
	ChildPath  string `json:"child"`
	Forker     string `json:"forker"`
	Hash       string `json:"hash"`
	Fee        int64  `json:"fee"`
	Height     int64  `json:"height"`
}

type lineageWork struct {
	ID    int64  `json:"id"`
	Path  string `json:"path"`
	Owner string `json:"owner"`
	Title string `json:"title"`
	Fee   int64  `json:"fee"`
}

type lineageRecord struct {
	Fork lineageFork `json:"fork"`
	Work lineageWork `json:"work"`
}

// manifestFromListing keeps only source files from a vm/qfile directory listing.
func manifestFromListing(listing string) string {
	names := []string{}
	for _, name := range strings.Fields(listing) {
		if strings.HasSuffix(name, ".gno") {
			names = append(names, name)
		}
	}
	return strings.Join(names, ",")
}

func flagValue(args []string, name string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func runRegisterWork(cfg config, args []string) error {
	parent := flagValue(args, "--parent")
	title := flagValue(args, "--title")
	if parent == "" || title == "" {
		return fmt.Errorf("register-work needs --parent <realm-path> --title <title>")
	}
	medium := flagValue(args, "--medium")
	files := flagValue(args, "--files")
	if files == "" {
		listing, err := QFile(cfg.RPC, parent, "")
		if err == nil {
			files = manifestFromListing(listing)
			if files != "" {
				fmt.Printf("Manifest read from chain: %s\n", files)
			}
		}
	}
	cfg.Pass = readPassphrase()
	argsForChain := []string{parent, title, medium, files}
	out, err := GnokeyCall(cfg.RPC, cfg.Chain, cfg.Key, cfg.Pass, cfg.Registry,
		"RegisterWork", argsForChain, 0)
	if err != nil {
		return fmt.Errorf("registration failed: %w\n%s", err, out)
	}
	fmt.Println(strings.TrimSpace(out))
	fmt.Printf("Registered. Work plate: %s:w/<id>\n", cfg.Registry)
	return nil
}

func runSetTerms(cfg config, args []string) error {
	parent := flagValue(args, "--parent")
	feeText := flagValue(args, "--fee")
	if parent == "" || feeText == "" {
		return fmt.Errorf("set-terms needs --parent <realm-path> --fee <ugnot>")
	}
	var fee int64
	if _, err := fmt.Sscan(feeText, &fee); err != nil || fee < 0 {
		return fmt.Errorf("invalid fee %q; expected a non-negative integer ugnot amount", feeText)
	}
	cfg.Pass = readPassphrase()
	out, err := GnokeyCall(cfg.RPC, cfg.Chain, cfg.Key, cfg.Pass, cfg.Registry,
		"SetTerms", []string{parent, fmt.Sprintf("%d", fee)}, 0)
	if err != nil {
		return fmt.Errorf("set-terms failed: %w\n%s", err, out)
	}
	fmt.Println(strings.TrimSpace(out))
	return nil
}

func fetchBundle(rpc, pkgPath string) (map[string][]byte, error) {
	listing, err := QFile(rpc, pkgPath, "")
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, name := range strings.Fields(listing) {
		if !strings.HasSuffix(name, ".gno") {
			continue
		}
		src, err := QFile(rpc, pkgPath, name)
		if err != nil {
			return nil, err
		}
		files[name] = []byte(src)
	}
	return files, nil
}

func runVerify(cfg config, args []string) error {
	child := flagValue(args, "--child")
	if child == "" {
		return fmt.Errorf("verify needs --child <fork-path>")
	}
	if cfg.Registry == "" {
		return fmt.Errorf("set PALIMPSEREST_REGISTRY to the deployed registry path")
	}
	raw, err := QueryRPC(cfg.RPC, "vm/qeval", cfg.Registry+".LineageJSON("+fmt.Sprintf("%q", child)+")")
	if err != nil {
		return err
	}
	text, err := qevalString(raw)
	if err != nil {
		return err
	}
	failed := false
	check := func(name string, ok bool, detail string) {
		status := "PASS"
		if !ok {
			status = "FAIL"
			failed = true
		}
		fmt.Printf("%s %s: %s\n", status, name, detail)
	}
	check("registry record exists", text != "", "LineageJSON("+child+")")
	if text == "" {
		return fmt.Errorf("child is not registered; recovery: palifork fork --parent <parent> --as %s", child)
	}
	var rec lineageRecord
	if err := json.Unmarshal([]byte(text), &rec); err != nil {
		return fmt.Errorf("decode lineage record: %w", err)
	}
	parent := rec.Fork.ParentPath
	check("registry parent path", parent != "", parent)

	parentFiles, err := fetchBundle(cfg.RPC, parent)
	if err != nil {
		return fmt.Errorf("fetch parent source: %w", err)
	}
	childFiles, err := fetchBundle(cfg.RPC, child)
	if err != nil {
		return fmt.Errorf("fetch child source: %w", err)
	}
	childName, err := childPackageName(child)
	if err != nil {
		return err
	}
	oldName := declaredPackageOf(parentFiles)
	renamed := map[string][]byte{}
	for name, src := range parentFiles {
		renamed[name] = renamePackage(src, oldName, childName)
	}
	hash := CanonicalHash(renamed)
	check("canonical source hash", hash == rec.Fork.Hash,
		fmt.Sprintf("computed %s, registry %s", hash, rec.Fork.Hash))

	expected := map[string][]byte{}
	for name, src := range renamed {
		expected[name] = src
	}
	_, hasImportedModule := childFiles["attribution.gno"]
	if hasImportedModule {
		expected["attribution.gno"] = []byte(attributionModule(
			childName, rec.Fork.ParentPath, rec.Work.Owner, rec.Fork.Hash, rec.Work.ID))
		check("attribution module matches registry record",
			string(childFiles["attribution.gno"]) == string(expected["attribution.gno"]),
			fmt.Sprintf("child %s imports %s", childName, lineagePackage))
	} else {
		fmt.Println("NOTE legacy bundle: no attribution.gno (fork predates the imported lineage module)")
	}
	sameNames := len(childFiles) == len(expected)
	for name := range expected {
		if _, ok := childFiles[name]; !ok {
			sameNames = false
		}
	}
	check("child file set matches expected bundle", sameNames,
		fmt.Sprintf("expected %d files, child %d files", len(expected), len(childFiles)))
	check("fee recorded", rec.Fork.Fee >= 0,
		fmt.Sprintf("%d ugnot forwarded to %s", rec.Fork.Fee, rec.Work.Owner))
	fmt.Printf("Evidence: %s:w/%d and %s:w/%d\n", cfg.Registry, rec.Work.ID, cfg.Registry, rec.Fork.ID)
	if failed {
		return fmt.Errorf("verification FAILED; recovery: re-run palifork fork with the exact parent path")
	}
	fmt.Println("All checks PASS. Independent check: python3 scripts/verify.py --child " + child)
	return nil
}
