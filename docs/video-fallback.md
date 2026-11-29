# Fallback recording script (single take, founder records)

Purpose: if wifi/RPC/gnoweb fails during any live judging or if the main video cannot be recorded in segments, this 60 s single take proves the same claim using already-live artifacts. No re-running of transactions.

Setup: one browser tab on the catalog, one terminal with the verifier command pre-typed but not executed. Both open before recording.

| Time | Narration | Shot |
|---|---|---|
| 0–8 s | "Palimpsest: fork a live realm, keep the author credited, pay them on-chain." | Catalog at `https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`. |
| 8–25 s | "This work plate is rendered by the realm itself. It has a maker, a fee, and a fork." | Scroll to `…/palimpsest/v1:w/1`; hold on the lineage SVG. |
| 25–45 s | "This receipt shows the fork, the source hash, and a payment that really happened on Onyx." | Open `…/palimpsest/v1:f/1`; hold on badge and fee line. |
| 45–58 s | "And the verifier re-derives it from public RPC. That's the whole product." | Run the pre-typed `python3 scripts/verify.py …` command; hold on all-PASS output. |

If RPC is down, switch to the saved positive verifier output in `docs/onyx-demo.md` and say explicitly: "Recorded earlier from public RPC; the page above is the live deployment." Never present a saved run as live.

No generated video, voiceover, or screen recording by the agent.
