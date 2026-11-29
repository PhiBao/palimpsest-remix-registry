# T16 — Failure and empty states (observed, not hypothetical)

| Case | Observed behavior | Evidence |
|---|---|---|
| Empty catalog | Render prints the header, an empty table, `_No works registered yet._` and a copy-pasteable `palifork register-work` command. | Observed on a fresh local node before seeding (T10). |
| Unknown work id | `# Work not found` with the requested accession and a catalog link. | `docs/render-w-999.txt` |
| Unknown fork id | `# Fork not found` with a catalog link. | `Render` code path; same shape as work-not-found. |
| Malformed render path | `# Not found — Use w/<id> or f/<id>` with catalog link. | `Render` code path. |
| RPC outage | `palifork catalog` prints the failing RPC, the expected registry path, a gnoweb fallback URL and the underlying dial error. | `PALIMPSEREST_RPC=http://127.0.0.1:1 palifork catalog` → `catalog unavailable from http://127.0.0.1:1 ... Try the same page in gnoweb ... connection refused` |
| Unregistered parent | `cannot read parent source at <path> (expected a deployed realm path without render args)` + gnoweb check URL + retry hint. | `runFork` before any state change. |
| Fee mismatch / overpay | Realm aborts with `palimpsest: attached fee does not match work terms`; nothing recorded. | `gno test`: `TestRegisterForkRejectsOverpay`, `TestRegisterForkRejectsUnderpay`. |
| Duplicate child | `palimpsest: child already registered`. | `TestRegisterForkRejectsDuplicateChild`. |
| Bad source hash | `palimpsest: source hash must be 64 lowercase hex characters`. | `TestRegisterForkRejectsBadHash`. |
| Foreign namespace | `palimpsest: child path is not in your namespace`. | `TestRegisterForkRejectsForeignChildNamespace`. |
| Named namespace work | `palimpsest: work path must be an address-namespaced realm path`. | `TestRegisterWorkRejectsNamedNamespace`. |
| Unknown lineage in verifier | `FAIL registry record exists` + recovery command; exit 1. | `python3 scripts/verify.py --child <unknown>` observed in T14. |
| Generic error strings | None in code. | Repo-wide grep for three common generic phrases matches only this documentation row; code directories are clean. |

## Testnet-reset runbook (`docs/onyx.md`)
Onyx may reset at any time (event disclosure). If a deployed path stops resolving:
1. Confirm with `gnokey query vm/qfile -data '<path>' -remote $PALIMPSEREST_RPC`.
2. Re-deploy `p/lineage` then `r/palimpsest` with `sh scripts/deploy.sh`, using a freshly funded key (`https://faucet-agent.onyx.testnets.gno.land/fund`).
3. Re-register works/forks; old tx hashes stay in `docs/onyx.md` as historical evidence but are no longer chain state.
4. Update `PALIMPSEREST_REGISTRY` and every link in the README/submission before re-submitting.
