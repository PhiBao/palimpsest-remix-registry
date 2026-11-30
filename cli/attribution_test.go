package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestAttributionModuleGolden(t *testing.T) {
	want := attributionModule("remixone", "gno.land/r/test/parent", "g1author", strings.Repeat("a", 64), 7)
	py := `
import importlib.util, sys
spec = importlib.util.spec_from_file_location("v", "../scripts/verify.py")
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
sys.stdout.write(m.attribution_module("remixone", "gno.land/r/test/parent", "g1author", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", 7))
`
	cmd := exec.Command("python3", "-c", py)
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("python helper failed: %v", err)
	}
	if string(got) != want {
		t.Fatalf("Go and Python templates disagree\nGO:\n%s\nPY:\n%s", want, string(got))
	}
}

func TestExpectedBundle(t *testing.T) {
	parent := map[string][]byte{"main.gno": []byte("package parent\n\nfunc F() string { return \"x\" }\n")}
	bundle := ExpectedBundle(parent, "childone", "gno.land/r/test/parent", "g1author", strings.Repeat("b", 64), 3)
	if len(bundle) != 2 {
		t.Fatalf("expected 2 files, got %d", len(bundle))
	}
	if !strings.Contains(string(bundle["main.gno"]), "package childone") {
		t.Fatal("package declaration was not renamed")
	}
	if !strings.Contains(string(bundle["attribution.gno"]), lineagePackage) {
		t.Fatal("attribution module must import the pure lineage package")
	}
}
