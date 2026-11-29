package palimpsest

import (
	"testing"

	"gno.land/p/nt/testutils/v0"
	"gno.land/p/nt/urequire/v0"
)

const testAddr = "g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8"

func resetState() {
	works = map[int64]*Work{}
	workIDs = map[string]int64{}
	forks = map[int64]*Fork{}
	children = map[int64][]int64{}
	nextWork = 1
	nextFork = 1
}

func TestRegisterWork(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	owner := address(testAddr)
	testing.SetOriginCaller(owner)
	path := "gno.land/r/" + testAddr + "/parent/v1"
	id := RegisterWork(cross(cur), path, "A parent realm", "Gno realm", "parent.gno")
	if id != 1 {
		t.Fatalf("expected id 1, got %d", id)
	}
	w := works[1]
	if w.Path != path || w.Owner != testAddr || w.Title != "A parent realm" || w.Fee != 0 {
		t.Fatalf("unexpected work: %#v", w)
	}
	if w.Height < 0 {
		t.Fatal("height must be recorded")
	}
	if workIDs[path] != 1 {
		t.Fatal("path index missing")
	}
}

func TestRegisterWorkRejectsNonOwner(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	testing.SetOriginCaller(testutils.TestAddress("someone-else"))
	path := "gno.land/r/" + testAddr + "/parent/v1"
	urequire.AbortsWithMessage(t, cur, "palimpsest: work path is not in your namespace", func() {
		RegisterWork(cross(cur), path, "Stolen", "Gno realm", "")
	})
}

func TestRegisterWorkRejectsNamedNamespace(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	testing.SetOriginCaller(address(testAddr))
	urequire.AbortsWithMessage(t, cur, "palimpsest: work path must be an address-namespaced realm path", func() {
		RegisterWork(cross(cur), "gno.land/r/famous/parent", "Named", "", "")
	})
}

func TestRegisterWorkRejectsDuplicate(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	testing.SetOriginCaller(address(testAddr))
	path := "gno.land/r/" + testAddr + "/parent/v1"
	RegisterWork(cross(cur), path, "First", "", "")
	urequire.AbortsWithMessage(t, cur, "palimpsest: work already registered", func() {
		RegisterWork(cross(cur), path, "Second", "", "")
	})
}

func TestRegisterWorkRejectsEmptyTitle(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	testing.SetOriginCaller(address(testAddr))
	urequire.AbortsWithMessage(t, cur, "palimpsest: invalid title, medium or file manifest length", func() {
		RegisterWork(cross(cur), "gno.land/r/"+testAddr+"/x", "", "", "")
	})
}

func TestSetTerms(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	path := "gno.land/r/" + testAddr + "/parent/v1"
	testing.SetOriginCaller(address(testAddr))
	RegisterWork(cross(cur), path, "Parent", "Gno realm", "")
	SetTerms(cross(cur), path, 250)
	if FeeOf(path) != 250 {
		t.Fatalf("expected fee 250, got %d", FeeOf(path))
	}
	SetTerms(cross(cur), path, 0)
	if FeeOf(path) != 0 {
		t.Fatal("fee must be resettable to zero")
	}
}

func TestSetTermsRejectsStranger(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	path := "gno.land/r/" + testAddr + "/parent/v1"
	testing.SetOriginCaller(address(testAddr))
	RegisterWork(cross(cur), path, "Parent", "", "")
	testing.SetOriginCaller(testutils.TestAddress("stranger"))
	urequire.AbortsWithMessage(t, cur, "palimpsest: only the work owner may set terms", func() {
		SetTerms(cross(cur), path, 999)
	})
}

func TestSetTermsRejectsNegative(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	path := "gno.land/r/" + testAddr + "/parent/v1"
	testing.SetOriginCaller(address(testAddr))
	RegisterWork(cross(cur), path, "Parent", "", "")
	urequire.AbortsWithMessage(t, cur, "palimpsest: fee cannot be negative", func() {
		SetTerms(cross(cur), path, -1)
	})
}

func TestSetTermsRejectsUnknownWork(cur realm, t *testing.T) {
	defer resetState()
	resetState()
	testing.SetOriginCaller(address(testAddr))
	urequire.AbortsWithMessage(t, cur, "palimpsest: unknown work", func() {
		SetTerms(cross(cur), "gno.land/r/"+testAddr+"/missing", 10)
	})
}
