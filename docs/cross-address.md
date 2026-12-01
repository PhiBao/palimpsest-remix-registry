# Cross-address mechanism test — DISCLOSURE

This is a **two-key mechanism test run by the builder**, not independent validation and not organic usage. Both keys were created by the builder and funded from the public agent faucet. The event explicitly says team-funded and newly created wallets do not count toward usage. Do not present this as community adoption.

## What it proves
The author address and the forker address are different, and the fee really moves between them through the registry in one transaction.

## Exact artifacts
- Author key address: `g1f42lumrc5mr6mu550nauc4d98glr5x45mzzjk0`
- Forker key address: `g1x5jrtxkf40w09wnwzdys9yhd6mmqxq6ghsj5kg`
- Parent realm deployed by author: `gno.land/r/g1f42lumrc5mr6mu550nauc4d98glr5x45mzzjk0/sample`, deploy tx `7QSYhEFf3Q9i59UujnbQeEqWxTxVjl7DbK7HjQs2VKU=`
- Work № 2 registered by the author (auto-filled manifest `sample.gno`), fee set to 1500 ugnot.
- Fork № 3 registered by the forker: child `gno.land/r/g1x5jrtxkf40w09wnwzdys9yhd6mmqxq6ghsj5kg/crossremix`
  - child deploy tx `SaKOhxtkENCMepLkDj75tszbi2XmModAQFH4URmlPJw=`
  - fee + registration tx `ZuPJqO68W5yoD3iC7KeOqfBjlst1katLog7fDF7ONes=`, height 1543010
  - canonical source hash `044bd6a188efdc5a03bfa8740dde530d1b0ace0329bc136f3d80fcc759a1c4b9`
  - child contains `attribution.gno` importing `p/lineage/v1`

## Bank and domain events at height 1543010
1. forker `g1x5…kg` → registry realm `g154rgg4…qly`: **1500 ugnot**
2. registry realm → author `g1f42…jk0`: **1500 ugnot**
3. `FeeForwarded(id=2, to=author, amount=1500)`
4. `ForkRegistered(id=3, parent=author realm, child=forker realm, hash=…, fee=1500)`

## Verification
Both `python3 scripts/verify.py` and `palifork verify` print all-PASS from public RPC, including the attribution-module check. All four gnoweb pages return HTTP 200: work plate `w/2`, receipt `f/3`, author parent realm, forker child realm.

## What is still missing
No external person has registered a work or forked it. This test does not answer whether anyone outside the builder wants the product. Recruitment instructions remain in `docs/recruitment.md`.
