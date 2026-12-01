# Validation log (honest, as of 2026-11-29)

| Validation | Outcome | Evidence |
|---|---|---|
| Spike: generic source enumeration, banker fee split, inline SVG render, exact-fee guard | 4/4 PASS before product code was written | `docs/spike.md` |
| Unit/integration behavior: ownership, fee guards, duplicates, namespaces, JSON reads, balance delta | All `gno test` green | `realm/palimpsest_test.gno`, `package/lineage_test.gno` |
| Core flow on local gnodev | Real fork deployed + registered | `docs/local-fork.md` |
| Core flow on Onyx testnet | Real fork with 1000 ugnot forwarded in the same tx | `docs/onyx-demo.md`, tx `3eVAky…8Q=` |
| Second-generation fork with imported lineage module | PASS on Onyx: child imports `p/lineage/v1`; both verifiers all-PASS; legacy fork still verifies | `docs/upgrade-results.md`, tx `vQxy47…g=` |
| CLI doctor / dry-run | PASS on Onyx: all doctor checks green; dry-run produced plan with no signing | `docs/upgrade-results.md` |
| Independent verification | All checks PASS from public RPC, exit 0; negative case fails correctly | `scripts/verify.py` output in `docs/onyx-demo.md`, T14 negative run |
| Browser design review | First pass FAIL (mobile tables), fixed, second pass PASS at 390/1440 px | `docs/design-review.md`, `docs/review/` |
| Founder direction approval | Gate 1 and Gate 2 approved by the founder | discovery notes |
| Cross-address fee payment (two builder-created keys, own faucet grants) | PASS: 1500 ugnot moved forker → realm → different author address; both verifiers all-PASS | `docs/cross-address.md`, tx `ZuPJqO68…es=` — **not independent usage** |
| Builder conversations in `#gnome-tavern-hackathon` | **0 so far** — not attempted without founder direction; planned after the submission draft is reviewed | **needs-me** |
| Sponsor-mentor feedback | Not available (no named sponsors) | — |

The one assumption that matters most — that Gno.land judges value automated attribution as a product — has **not** yet been tested with a real builder or judge. The early technical test (deploy + fork on Onyx) passed; the user-value test remains open and is recorded honestly rather than invented.
