# Onyx deployment log

## Network (confirmed T02)
- Chain ID: `onyx-1` (from `GET https://rpc.onyx.testnets.gno.land:443/status`, 2026-11-29, height 1500091)
- RPC: `https://rpc.onyx.testnets.gno.land:443`
- Alternate RPC: `https://rpc.latest.testnets.gno.land:443`
- gnoweb: `https://onyx.testnets.gno.land` / `https://latest.testnets.gno.land`
- Explorer: `https://gnoscan.io`
- Build key: `palimpsest` (local gnokey), address `g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8`
- Faucet: automatic agent faucet `https://faucet-agent.onyx.testnets.gno.land/fund` (JSON `{"address":...,"chain_id":"onyx-1"}`), grant tx `02133b2a8e654a3250b9c31c2b18691a47ce18eb0d52dd648620cd2238ae9317`, amount 50,000,000 ugnot
- Balance after funding: `50000000ugnot` (`gnokey query bank/balances/<addr> -remote $PALIMPSEREST_RPC`)

## Testnet-reset runbook
Onyx may reset at any time (event disclosure). If a deployed path stops resolving:
1. Confirm with `gnokey query vm/qfile -data '<path>' -remote $PALIMPSEREST_RPC`.
2. Re-deploy `p/lineage` then `r/palimpsest` with `sh scripts/deploy.sh`, using a freshly funded key (`https://faucet-agent.onyx.testnets.gno.land/fund`).
3. Re-register works/forks; old tx hashes remain historical evidence in this file but are no longer chain state.
4. Update `PALIMPSEREST_REGISTRY` and every link in the README/submission before re-submitting.
