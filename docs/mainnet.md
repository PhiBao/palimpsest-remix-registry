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

## Realm — submitted, in review queue
- Path: `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`
- Submit tx: `ITume2xaSpA127cHLEX3zAsjsW8Fsy0Bdpm9w21wPZ8=` at height 2211246 (2026-12-11 ~17:52 UTC)
- Status at 2026-12-12T06:51Z: still `in review queue` at https://gpas.gno.land/ (parked list position 47 of 100; the queue tripled after the screening payments)
- Compatibility check: mainnet realms enabled on 2026-12-11/12 (e.g. `stemma/lineage`) use the same `func X(cur realm, ...)` / `cross(cur)` crossing style as this realm, so the delay is review throughput, not a compile incompatibility.
- Enabling lag after verdict is ~1 hour (observed on the package and other realms).
- Expected gnoweb URL once enabled: https://gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1

## Lines for DoraHacks (paste at top of Edit > Details once realm is live)
```
Mainnet deployment link: https://gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
Mainnet realm or package path: gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
```

An hourly monitor checks enablement and will finish the smoke registration and this file when the realm goes live. Nothing has been edited on DoraHacks by the agent.
