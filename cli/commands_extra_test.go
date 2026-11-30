package main

import "testing"

func TestManifestFromListing(t *testing.T) {
	in := "gnomod.toml\nmain.gno\nutils.gno\nREADME.md\n"
	got := manifestFromListing(in)
	if got != "main.gno,utils.gno" {
		t.Fatalf("manifest = %q", got)
	}
	if manifestFromListing("") != "" {
		t.Fatal("empty listing should produce empty manifest")
	}
}

func TestFlagValue(t *testing.T) {
	args := []string{"--parent", "gno.land/r/test/p", "--fee", "12"}
	if got := flagValue(args, "--parent"); got != "gno.land/r/test/p" {
		t.Fatalf("parent = %q", got)
	}
	if got := flagValue(args, "--fee"); got != "12" {
		t.Fatalf("fee = %q", got)
	}
	if got := flagValue(args, "--missing"); got != "" {
		t.Fatalf("missing flag = %q", got)
	}
}
