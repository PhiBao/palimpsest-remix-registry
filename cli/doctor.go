package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// runDoctor checks everything the CLI needs, without signing anything.
func runDoctor(cfg config) error {
	failures := 0
	report := func(name string, ok bool, detail string) {
		status := "PASS"
		if !ok {
			status = "FAIL"
			failures++
		}
		fmt.Printf("%s %s: %s\n", status, name, detail)
	}

	chainID, height, err := RPCStatus(cfg.RPC)
	report("RPC reachable", err == nil, cfg.RPC)
	if err == nil {
		report("chain id", chainID == cfg.Chain,
			fmt.Sprintf("node=%s configured=%s (fix: export PALIMPSEREST_CHAIN=%s)", chainID, cfg.Chain, chainID))
		fmt.Println("INFO latest height:", height)
	} else {
		fmt.Println("Fix: check PALIMPSEREST_RPC or try https://rpc.onyx.testnets.gno.land:443")
	}

	if cfg.Registry != "" {
		page, err := QRender(cfg.RPC, cfg.Registry, "")
		report("registry renders", err == nil && strings.Contains(page, "Palimpsest"), cfg.Registry)
	} else {
		report("registry renders", false, "set PALIMPSEREST_REGISTRY to the deployed realm path")
	}

	listOut, err := exec.Command("gnokey", "list").CombinedOutput()
	keyFound := err == nil && strings.Contains(string(listOut), cfg.Key)
	report("gnokey key exists", keyFound, cfg.Key)
	if keyFound {
		address := ""
		for _, line := range strings.Split(string(listOut), "\n") {
			if strings.Contains(line, cfg.Key) {
				if idx := strings.Index(line, "addr: "); idx >= 0 {
					rest := line[idx+6:]
					if end := strings.IndexAny(rest, " \t"); end > 0 {
						address = rest[:end]
					} else {
						address = strings.TrimSpace(rest)
					}
				}
				break
			}
		}
		if address != "" {
			bal, berr := exec.Command("gnokey", "query", "bank/balances/"+address,
				"-remote", cfg.RPC).CombinedOutput()
			report("key funded", berr == nil && strings.Contains(string(bal), "ugnot"),
				strings.TrimSpace(string(bal)))
		}
	}

	if failures > 0 {
		return fmt.Errorf("%d doctor check(s) failed; fix the items above before forking", failures)
	}
	fmt.Println("All checks PASS. Run `palifork fork --dry-run --parent ... --as ...` next.")
	return nil
}
