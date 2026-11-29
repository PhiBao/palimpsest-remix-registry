# Onyx end-to-end proof (T19, 2026-11-29)

Registry: `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`
Fork: `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/onyxfork`

## Real actions
1. `palifork register-work --parent <registry> --title 'Registry as parent' --files palimpsest.gno` → `WorkRegistered` id 1, owner `g1gmh3z…pyt8`.
2. `palifork set-terms --parent <registry> --fee 1000` → work fee = 1000 ugnot.
3. Funded the registry realm account `g154rgg4lwc8ssf6vz5n66wern5am2wrktmphqly` with 100,000 ugnot (tx `JBR5XLW4G66wZHUkZLVewa86xwWbG2Xz53zVWePQyHM=`) so it can forward fees. This is testnet funding from the build key; it is disclosed, not counted as usage.
4. `palifork fork --parent <registry> --as gno.land/r/g1gmh3z9…/onyxfork`:
   - fetched 2 source files, canonical hash `99865c08d19110da069cbdaf586b8468dd5ebc9a6d62f8fbdcbe50899d1ea8bf`
   - deployed the child, tx `CRnXc86tPW91J7PWDAsssIf+2X3ZPdoTCp5/I3HWpR0=`
   - registered the fork and **forwarded 1000 ugnot to the author in the same transaction**, tx `3eVAkykeCj9FfdEuGpspr2Yoe02R+STXC7Ht29lBc8Q=`, height 1502085.
   - events: `FeeForwarded(id=1, to=<author>, amount=1000)`, `ForkRegistered(id=1, parent=<registry>, child=<child>, hash=…, fee=1000)`; bank events show user → realm → author, 1000 ugnot each.
5. All three gnoweb pages return HTTP 200: catalog, `w/1` ("Work № 1"), `f/1` ("Fork receipt № 1"), plus the child realm page.

## Independent verification (public RPC only)
```
python3 scripts/verify.py --child <child> --registry <registry> --rpc https://rpc.onyx.testnets.gno.land:443
```
Output: PASS for registry record, both realms have source, canonical hash (computed = recorded), child file set, fee recorded, `FeeForwarded` event at height 1502085, `ForkRegistered` event at height 1502085. Exit code 0. Evidence links: `…/palimpsest/v1:w/1` and `…/palimpsest/v1:f/1`.

## Honest limits
- The value is testnet ugnot with no monetary value; this proves the mechanism, not an economy.
- The author address here is the build key (same as the forker). A second-key fork was exercised on the local node in unit tests (`testutils.TestAddress("forker")`) where the balance delta was asserted.
- Lineage is self-attested on chain; the verifier re-derives it from RPC. It is not a plagiarism detector.
