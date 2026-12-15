# Mainnet deployment (gnoland-1)

Deadline: Friday, December 18, 2026 01:00 UTC. Rule update: builds must be deployed on mainnet to be eligible; screening GNOT was sent to the testnet deployer address.

## Screening payment — received
- Address (testnet deployer / build key): `g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8`
- Mainnet balance before deployment: `50000000ugnot` (50 GNOT) at https://rpc.gno.land:443
- This address never held mainnet funds before and was never funded on mainnet by the builder.

## Package — LIVE on mainnet
- Path: `gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1`
- Submit tx: `GR4TGtMelTv2cqs5Nq5vW6lB0QkASFZkzHrHi8jEMro=` at height 2211153
- Review verdict: 2026-12-11T17:47:14Z (gpas.gno.land), enabling at 18:47:14Z
- Verified live: `vm/qfile` returns `gnomod.toml`, `lineage.gno`, `lineage_test.gno`
- Balance after enabling: `49222100ugnot`

## Realm — LIVE on mainnet
- Path: `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`
- Submit tx: `ITume2xaSpA127cHLEX3zAsjsW8Fsy0Bdpm9w21wPZ8=` at height 2211246 (2026-12-11 ~17:52 UTC)
- Review queue until 2026-12-15; gpas status `passed` by 2026-12-15T09:35Z
- Verified live 2026-12-15T09:35Z: `vm/qrender` returns the catalog ("Palimpsest — the remix register", empty accession register), `vm/qfile` returns `gnomod.toml`, `palimpsest.gno`, `palimpsest_test.gno`
- gnoweb: https://gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1 — HTTP 200
- Balance after realm enabling: `46440400ugnot`

## Smoke registration — committed after chain resume
- A `RegisterWork` call for this realm was simulated successfully (returns work id 1) and broadcast into the mempool on 2026-12-15.
- The chain halted at height 2300800 (last block time 2026-12-15T09:16:26Z; indexer agrees) and resumed later that day. The pending transaction committed on resume: by 2026-12-15T11:06Z the catalog contained work № 1 and the account sequence had advanced to 3. Its broadcast response was lost during the halt, so no tx hash was captured for that first call; the committed state (work № 1, balance delta 237300 ugnot = 30000 gas fee + 207300 storage deposit) is the evidence.
- `SetTerms(1000)` then committed as tx `Uu0Bc0KQFoqpMCpbo9cRd1IlvsFVnNLVTcW5PAJcZAc=` at height 2302419 (`TermsSet` event, fee 1000).
- Final catalog: work № 1 "Registry as parent", owner = deployer address, fee 1000 ugnot, forks 0. Work plate https://gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:w/1 — HTTP 200.
- Balance after smoke registration and terms: `46172100ugnot`.

## Lines for DoraHacks (paste at top of Edit > Details once realm is live)
```
Mainnet deployment link: https://gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
Mainnet realm or package path: gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
```

Mainnet deployment is complete. Nothing has been edited on DoraHacks by the agent — paste the two lines above and save before 2026-12-18T01:00Z.
