// Command palifork is the Palimpsest CLI. It never holds a private key: all
// signatures are made by the user's local gnokey keybase.
package main

import (
	"fmt"
	"os"
)

type config struct {
	RPC      string
	Chain    string
	Registry string
	Key      string
}

func loadConfig() config {
	return config{
		RPC:      envOr("PALIMPSEREST_RPC", "https://rpc.onyx.testnets.gno.land:443"),
		Chain:    envOr("PALIMPSEREST_CHAIN", "onyx-1"),
		Registry: os.Getenv("PALIMPSEREST_REGISTRY"),
		Key:      envOr("PALIMPSEREST_KEY", "palimpsest"),
	}
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func banner() {
	fmt.Println("Palimpsest — the remix register")
	fmt.Println("Fork a live realm; the author stays credited and gets paid.")
}

func usage() {
	banner()
	fmt.Println(`
Usage:
  palifork catalog                    Print the registry's rendered catalog
  palifork hash <dir>                 Print the canonical source-bundle hash
  palifork register-work --parent P --title T [--medium M] [--files F]
  palifork set-terms --parent P --fee N
  palifork fork --parent P --as C
  palifork verify --child C [--registry R]`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cfg := loadConfig()
	cmd := os.Args[1]
	args := os.Args[2:]
	var err error
	switch cmd {
	case "catalog":
		err = runCatalog(cfg)
	case "hash":
		err = runHash(args)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "palifork:", err)
		os.Exit(1)
	}
}
