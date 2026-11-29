# T03 spike results (2026-11-29, gnodev local, gno v1.8.0)

Four unknowns, each with a pass/fail verdict and the exact evidence. Result: **all four PASS; no fallback needed** (the manifest fallback in D10 remains in the frozen interface as a safety net).

## 1. Generic source enumeration via `vm/qfile` — PASS
`gnokey query vm/qfile -data 'gno.land/r/spiketest' -remote 127.0.0.1:26657` returned the directory listing:
```
gnomod.toml
second.gno
spike.gno
```
Then `-data 'gno.land/r/spiketest/second.gno'` returned that file's exact source. **Implication:** the CLI can enumerate and fetch every source file of any deployed realm with `vm/qfile`; authors' `filesCSV` manifest is not required (D10 stays as a frozen optional interface).

## 2. Realm → arbitrary-address coin transfer + event — PASS
`gnokey maketx call ... -func Pay -args <addr> -send 100ugnot ...` on the scratch realm produced:
```
OK!
EVENTS: [{"from":"<signer>","to":"<realm-addr>","coins":[{"denom":"ugnot","amount":100}]},
         {"from":"<realm-addr>","to":"<recipient>","coins":[{"denom":"ugnot","amount":100}]},
         {"type":"Paid","attrs":[{"key":"to",...},{"key":"amount","value":"100"}],"pkg_path":"gno.land/r/spiketest"}]
TX HASH: jdJvLPTIsl2uV+Db8mWucXUgKFet+WfOTo91/7oOHpo=
```
**Implication:** 100%-to-author fee forwarding with an `Emit` audit trail is real (D7/D8).

## 3. Inline SVG rendered by gnoweb — PASS
`vm/qrender` returned the `data:image/svg+xml;base64,...` markdown image; the live gnoweb page contained `<img src="data:image/svg+xml;base64,...">`. **Implication:** lineage trees and badges can be on-chain SVG with no frontend (D3/D12).

## 4. Exact-fee guard rejects overpayment — PASS
Same call with `-send 101ugnot` failed at delivery: `panic: spike: need exactly 100ugnot`, tx not committed. **Implication:** no funds can be silently locked by overpaying (D8).

## Operational notes (not product decisions)
- `gnodev` needs the Gno source tree for stdlibs: `-root "$HOME/local/gno-src"` and `GNOROOT="$HOME/local/gno-src"` (binary installer alone is insufficient). Source pinned to v1.8.0.
- `gnokey query vm/qeval` requires `<pkgpath>.<expression>` (dot), e.g. `gno.land/r/spiketest.Read()`.
- Minimum gas fee is 1ugnot per 1000 gas; 3M gas needs ≥3000ugnot.
