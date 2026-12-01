# Upgrade plan (founder-approved 2026-11-29)

Goal: make Palimpsest competitive for 1st/2nd, not merely Builder Award caliber.

| Sprint | Task | Status |
|---|---|---|
| 1 | Independent author/forker demonstration — external humans still needed. Builder-run two-key cross-address mechanism test done and disclosed as **not independent usage** (`docs/cross-address.md`) | partial / needs-me |
| 2 | Generated forks import `p/lineage/v1` via a deterministic `attribution.gno`; verifier handles legacy + new bundles | done — U01, Onyx tx `vQxy47…g=` |
| 3 | `register-work` auto-fills the file manifest from live `vm/qfile` | done — U02 |
| 4 | `palifork doctor` and `fork --dry-run` | done — U03 |
| 5 | Parser/template tests, full suite, Onyx smoke fork | done — U01/U04, Go+Python golden test |

Explicit non-goals: no custom frontend, backend, token, AI feature, fake usage, or second team wallet presented as independent validation.
