# Upgrade results (2026-11-29)

## Done
- Generated forks now include `attribution.gno`, which imports the deployed `p/lineage/v1` package and serves parent path, source hash, author and badge from the child itself. The canonical hash is taken over the renamed parent files; the module records that hash.
- `palifork register-work` fills the file manifest from live `vm/qfile` when `--files` is omitted.
- `palifork doctor` checks RPC, chain id, registry render, key presence and funding, with exact fixes.
- `palifork fork --dry-run` prints parent, fee, hash, file set and the deploy command without signing, writing or broadcasting.
- Go and Python attribution templates are golden-tested against each other; parser and manifest helpers have unit tests.

## Live Onyx proof (second-generation fork)
- Child `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineagefork`
- Deploy tx `OzHCWmfG3TVMBy5OlddJOz0QTkW5vIEMMwGc0TINixM=`
- Fee + registration tx `vQxy47rboaSsTE+vwxLkRrBa4YpraRAYvxLCbxdQe8g=`, height 1527964, 1000 ugnot forwarded
- Source hash `cf16b25c95f3195ad6e2c4ef1837ef419b474c5dfe4c7b372da707bf9e9bcd13`
- Deployed child source contains `import lineage "gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1"` (queried via `vm/qfile`)
- Both `palifork verify` and `scripts/verify.py` print all-PASS; legacy fork `onyxfork` still verifies with an explicit "legacy bundle" note.
- Receipt `https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:f/2` — HTTP 200.

## Still needs external humans
- Independent author + independent forker demonstration (Sprint 1). The second-generation fork above is still first-party and is **not** presented as independent validation.
- External downstream import of `p/lineage/v1` beyond our own generated children.
- Additional real works in the catalog from consenting authors.
