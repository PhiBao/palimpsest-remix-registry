// Palimpsest is the on-chain remix registry for Gno.land: an author registers
// a deployed realm as a "work", sets an optional fork fee, and a builder
// registers a fork whose lineage and fee are recorded on-chain.
package palimpsest

import (
	"chain"
	"chain/banker"
	"chain/runtime"
	"chain/runtime/unsafe"
	"strconv"
	"strings"

	lineage "gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1"
)

// Work is a realm-declared data type: no /p/ package can forge one.
type Work struct {
	ID     int64
	Path   string
	Owner  string
	Title  string
	Medium string
	Fee    int64
	Files  string
	Height int64
}

// Fork is a realm-declared receipt for one registered derivative.
type Fork struct {
	ID         int64
	WorkID     int64
	ParentPath string
	ChildPath  string
	Forker     string
	Hash       string
	FeePaid    int64
	Height     int64
}

var (
	works     = map[int64]*Work{}
	workIDs   = map[string]int64{}
	forks     = map[int64]*Fork{}
	children  = map[int64][]int64{}
	nextWork  int64 = 1
	nextFork  int64 = 1
)

func callerOf(cur realm) string {
	if !cur.IsCurrent() {
		panic("palimpsest: stale realm value")
	}
	return cur.Previous().Address().String()
}

func jq(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return "\"" + s + "\""
}

// RegisterWork records a deployed realm as a work. Only the address that owns
// the realm's namespace may register it: a realm cannot verify named namespaces.
func RegisterWork(cur realm, workPath, title, medium, filesCSV string) int64 {
	caller := callerOf(cur)
	if !lineage.ValidRealmPath(workPath) {
		panic("palimpsest: work path must be an address-namespaced realm path")
	}
	if lineage.NamespaceOf(workPath) != caller {
		panic("palimpsest: work path is not in your namespace")
	}
	if len(title) == 0 || len(title) > 120 || len(medium) > 120 || len(filesCSV) > 4096 {
		panic("palimpsest: invalid title, medium or file manifest length")
	}
	if _, exists := workIDs[workPath]; exists {
		panic("palimpsest: work already registered")
	}
	id := nextWork
	nextWork++
	works[id] = &Work{
		ID: id, Path: workPath, Owner: caller, Title: title,
		Medium: medium, Fee: 0, Files: filesCSV, Height: runtime.ChainHeight(),
	}
	workIDs[workPath] = id
	children[id] = []int64{}
	chain.Emit("WorkRegistered", "id", strconv.FormatInt(id, 10), "path", workPath, "owner", caller)
	return id
}

// SetTerms lets a work owner set the exact ugnot fee a fork must attach.
// Terms apply to forks registered after the change, never retroactively.
func SetTerms(cur realm, workPath string, fee int64) {
	caller := callerOf(cur)
	if fee < 0 {
		panic("palimpsest: fee cannot be negative")
	}
	id, exists := workIDs[workPath]
	if !exists {
		panic("palimpsest: unknown work")
	}
	w := works[id]
	if w.Owner != caller {
		panic("palimpsest: only the work owner may set terms")
	}
	w.Fee = fee
	chain.Emit("TermsSet", "id", strconv.FormatInt(id, 10), "fee", strconv.FormatInt(fee, 10))
}

// FeeOf is a plain read for tools and other realms; it returns 0 for unknown works.
func FeeOf(workPath string) int64 {
	id, exists := workIDs[workPath]
	if !exists {
		return 0
	}
	return works[id].Fee
}

// RegisterFork records a child realm as a derivative of a registered work and
// forwards the exact attached fee to the work's author. The registry keeps
// nothing: overpayment is rejected rather than silently locked.
func RegisterFork(cur realm, parentPath, childPath, sourceHash string) int64 {
	if !cur.IsCurrent() {
		panic("palimpsest: stale realm value")
	}
	forker := cur.Previous().Address().String()
	if !cur.Previous().IsUserCall() {
		panic("palimpsest: fork must be a direct user call")
	}
	if !lineage.ValidRealmPath(childPath) {
		panic("palimpsest: child path must be an address-namespaced realm path")
	}
	if lineage.NamespaceOf(childPath) != forker {
		panic("palimpsest: child path is not in your namespace")
	}
	if !lineage.ValidHash(sourceHash) {
		panic("palimpsest: source hash must be 64 lowercase hex characters")
	}
	workID, exists := workIDs[parentPath]
	if !exists {
		panic("palimpsest: unknown parent work")
	}
	for _, fid := range children[workID] {
		if forks[fid].ChildPath == childPath {
			panic("palimpsest: child already registered")
		}
	}
	work := works[workID]
	sent := unsafe.OriginSend().AmountOf("ugnot")
	if sent != work.Fee {
		panic("palimpsest: attached fee does not match work terms")
	}
	if sent > 0 {
		b := banker.NewBanker(banker.BankerTypeRealmSend, cur)
		b.SendCoins(cur.Address(), address(work.Owner), chain.Coins{{"ugnot", sent}})
		chain.Emit("FeeForwarded", "id", strconv.FormatInt(workID, 10),
			"to", work.Owner, "amount", strconv.FormatInt(sent, 10))
	}
	id := nextFork
	nextFork++
	forks[id] = &Fork{
		ID: id, WorkID: workID, ParentPath: parentPath, ChildPath: childPath,
		Forker: forker, Hash: sourceHash, FeePaid: sent, Height: runtime.ChainHeight(),
	}
	children[workID] = append(children[workID], id)
	chain.Emit("ForkRegistered", "id", strconv.FormatInt(id, 10),
		"parent", parentPath, "child", childPath, "hash", sourceHash,
		"fee", strconv.FormatInt(sent, 10))
	return id
}

// ForkOf is a plain read for tools; returns nil when unknown.
func ForkOf(id int64) *Fork {
	f, ok := forks[id]
	if !ok {
		return nil
	}
	return &Fork{
		ID: f.ID, WorkID: f.WorkID, ParentPath: f.ParentPath,
		ChildPath: f.ChildPath, Forker: f.Forker, Hash: f.Hash,
		FeePaid: f.FeePaid, Height: f.Height,
	}
}
