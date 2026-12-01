# T20 — Proof links and event confirmation

All links checked 2026-11-29 (logged-in status not required for any of them).

| Artifact | Link | Status |
|---|---|---|
| Registry realm / catalog | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1 | 200 |
| Source of registry | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:$source | 200 |
| Importable package | https://onyx.testnets.gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1 | 200 |
| Work plate № 1 | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:w/1 | 200 |
| Fork receipt № 1 | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:f/1 | 200 |
| Forked child realm | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/onyxfork | 200 |
| Package deploy tx | https://gnoscan.io/transactions/details?txhash=8fTgEcza%2BQ1Cu17BhOVn0WoUFHqRB4EFOYt9xY6i%2FN8%3D | 200 |
| Registry deploy tx | https://gnoscan.io/transactions/details?txhash=gG4Zam4PeRzO693hQW5Cc53%2F1xwzkMinxN64aEa%2BQKk%3D | 200 |
| Child deploy tx | https://gnoscan.io/transactions/details?txhash=CRnXc86tPW91J7PWDAsssIf%2B2X3ZPdoTCp5%2FI3HWpR0%3D | 200 |
| Fee + registration tx | https://gnoscan.io/transactions/details?txhash=3eVAkykeCj9FfdEuGpspr2Yoe02R%2BSTXC7Ht29lBc8Q%3D | 200 |
| Realm funding tx | https://gnoscan.io/transactions/details?txhash=JBR5XLW4G66wZHUkZLVewa86xwWbG2Xz53zVWePQyHM%3D | 200 |
| Second-gen fork with imported lineage module | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:f/2 | 200 |
| Second-gen fee tx | https://gnoscan.io/transactions/details?txhash=vQxy47rboaSsTE%2BvwxLkRrBa4YpraRAYvxLCbxdQe8g%3D | 200 |
| Cross-address work plate (author key) | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:w/2 | 200 |
| Cross-address fork receipt (different author and forker) | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:f/3 | 200 |
| Cross-address fee tx | https://gnoscan.io/transactions/details?txhash=ZuPJqO68W5yoD3iC7KeOqfBjlst1katLog7fDF7ONes%3D | 200 |
| Cross-address author realm | https://onyx.testnets.gno.land/r/g1f42lumrc5mr6mu550nauc4d98glr5x45mzzjk0/sample | 200 |
| Cross-address forker realm | https://onyx.testnets.gno.land/r/g1x5jrtxkf40w09wnwzdys9yhd6mmqxq6ghsj5kg/crossremix | 200 |

## Event confirmation
`GET https://rpc.onyx.testnets.gno.land:443/block_results?height=1502085` lists, for the fee+registration transaction:
`Transfer`, `FeeAccrued`, `Staked`, `/tm.StorageUnlockEvent`, `/tm.StorageDepositEvent`, two `/bank.TransferEvent`s (user → realm → author, 1000 ugnot each), **`FeeForwarded`**, **`ForkRegistered`**, `/tm.StorageDepositEvent`.

The two domain events are emitted by `palimpsest.gno` and can be followed by any indexer without trusting the UI.
