# T15 — Security review (checklist from Gno Security Guide §8)

Source: https://docs.gno.land/resources/gno-security-guide — every item below is checked against the shipped code. Verdicts are **Fact** (checked by test or grep), with the evidence command recorded.

| Check | Verdict | Evidence / note |
|---|---|---|
| All logic-data types declared in `/r/`, not shared `/p/` | PASS | `Work` and `Fork` in `realm/palimpsest.gno`; `p/lineage` declares only primitives. |
| `/p/` types with unexported fields but exported mutators not returned | PASS | `p/lineage` has no mutable types; only functions returning strings/bool. |
| Embed `/p/` type with concrete-callback higher-order methods | PASS | No embedding, no callback parameters anywhere. |
| Victim does not invoke caller-supplied function/interface under own authority | PASS | No `func` parameters in exported realm functions. |
| Every crossing function takes `cur realm` and authenticates via `IsCurrent()` | PASS | `RegisterWork`, `SetTerms`, `RegisterFork` all call `callerOf(cur)` which checks `cur.IsCurrent()`. Tests: non-owner, stranger, foreign-namespace cases abort. |
| Exported functions are pure reads (values) or authenticated | PASS | `FeeOf`, `ForkOf`, `WorkJSON`, `ForkJSON`, `CatalogJSON`, `ChildrenJSON`, `LineageJSON`, `FilesOf`, `Render` return strings/values; `ForkOf` returns a value copy (grep below). |
| No exported var/function returns aliased pointer to internal state | PASS | `grep -nE 'func [A-Z][A-Za-z0-9_]*\([^)]*\) \*' realm/*.gno` → NONE. `works`, `forks`, `children` are package-private and never returned. |
| Interface params gated with canonical-type assertion | PASS (N/A) | No interface parameters. |
| No `func(*MyPType)` callbacks from `/r/` | PASS | None. |
| No non-nil pointer treated as authorization | PASS | Authorization is `cur.Previous().Address()` inside `IsCurrent()` guard; no pointer-based checks. |
| Payment guards use `IsUserCall()`, not `IsUser()` | PASS | `RegisterFork` checks `cur.Previous().IsUserCall()` before reading `unsafe.OriginSend()`. Underpay and overpay both abort (`TestRegisterForkRejectsOverpay`, `...Underpay`). |
| No stored `realm` value | PASS | No realm-typed struct fields, map values, or package vars (grep in evidence below). |
| No `chain/runtime/unsafe.PreviousRealm()` alongside `cur` | PASS | The only unsafe call is `unsafe.OriginSend()`, required for payment guards; no `PreviousRealm` in the repo. |
| Does not import `r/tests/vm/test20` | PASS | `grep -rn 'test20\|r/tests' realm package cli scripts` → NONE. |

## Additional abuse cases reviewed

| Case | Verdict | Mitigation |
|---|---|---|
| Named-namespace work registration (taxing someone else's realm) | HANDLED | `lineage.NamespaceOf(path)` must equal caller address; named namespaces rejected (`TestRegisterWorkRejectsNamedNamespace`). |
| Duplicate work / duplicate child | HANDLED | `workIDs` and `children[workID]` checks; tests green. |
| Overpay silently locked in registry | HANDLED | Exact-fee rule panics before any state write; test proves author receives exactly the term amount. |
| False similarity claim (child not actually derived from parent) | DISCLOSED, not enforced on-chain | A realm cannot fetch another package's source. Registry stores self-attested hash + child path; `scripts/verify.py` recomputes from RPC and diffs. README states this split. |
| Fee avoids payment by registering a child under another namespace | HANDLED | Child namespace must equal caller address. |
| Registry spam | PRICED, not prevented | Every registration pays gas + 100 ugnot/byte storage deposit; no registry sustain cut. README discloses. |
| `p/lineage` import by a hostile realm | SAFE | Pure functions only; no state, no privileged path, no callbacks. |
| CLI mishandles key material | SAFE | Password read once from stdin into process memory, passed to `gnokey` via stdin; never logged, stored, or committed. `.gitignore` covers `.env` and `*.key`. |

## Evidence commands
```
grep -nE 'func [A-Z][A-Za-z0-9_]*\([^)]*\) \*' realm/*.gno        # NONE
grep -rn 'unsafe\.' realm/*.gno                                   # only OriginSend
grep -rn 'PreviousRealm' realm package cli scripts                # NONE
grep -rn 'test20\|r/tests' realm package cli scripts              # NONE
cd realm && gno test .                                            # ok
cd package && gno test .                                          # ok
```

## Known limitation (state honestly)
The registry cannot prove that a developer wrote the child by hand-copying the parent; it proves what it can — that the claimed parent, hash, author and fee were recorded on-chain at a height, and that anyone can re-derive the hash from chain data. This is a provenance record, not a plagiarism detector.
