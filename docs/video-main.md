# Main demo video

The finished 85-second 1080p video is at `demo/palimpsest-demo.mp4` with burned-in subtitles and a sidecar `demo/palimpsest-demo.srt`. It was rendered with the `open-video-demo` toolkit from `~/open-video-demo` using the project `videos/palimpsest-demo`; its `script/story.json` is the shot list below. The original script (kept for the founder's own recording option) follows.

Length target: 100 s (within the event's conservative unpublished limit of 60–120 s). Human voice throughout, no AI voiceover, no sped-up footage, real Onyx deployment only.

Setup before recording (all live, nothing staged):
- Browser logged out; open https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
- Terminal with `PALIMPSEREST_REGISTRY=gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`, key `palimpsest` in gnokey, `.env` loaded.
- Child already deployed at `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/onyxfork` (do not re-run during recording).

| Time | Narration (read aloud) | Shot — exact URL / state |
|---|---|---|
| 0–10 s | "Palimpsest: fork a live Gno realm in one command — the original author stays credited, and gets paid." | Browser at catalog `https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`, scrolled to top, work № 1 visible. |
| 10–30 s | "Gno puts full readable source on chain. Nothing records that a new realm came from an old one. So we made the fork a first-class on-chain act." | Open the registry's Source tab: `…/palimpsest/v1:$source`; hold 3 s; switch back to the work plate `…/palimpsest/v1:w/1` showing maker, fee, lineage SVG. |
| 30–55 s | "One command reads the parent's source from chain, hashes it, deploys a copy under my namespace, and registers the lineage with the exact fee. Watch the real transactions." | Terminal: replay from `docs/onyx-demo.md` — show `1/3 fetched 2 source files`, `2/3 deploying …/onyxfork` (tx `CRnXc86t…R0=`), `3/3 registering fork with exact fee 1000 ugnot`. Do NOT re-run live. |
| 55–75 s | "The fee moved on-chain: a thousand ugnot from the builder, through the realm, to the author — in the same transaction. The registry kept nothing." | Browser: fork receipt `…/palimpsest/v1:f/1` with attribution badge; then GnoScan tx `https://gnoscan.io/transactions/details?txhash=3eVAkykeCj9FfdEuGpspr2Yoe02R%2BSTXC7Ht29lBc8Q%3D` showing `FeeForwarded` and `ForkRegistered` events. |
| 75–95 s | "And anyone can check it without trusting our page. The verifier re-fetches both sources from public RPC, recomputes the canonical hash, and reads the events." | Terminal: `python3 scripts/verify.py --child gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/onyxfork --registry gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1` — all PASS, exit 0. |
| 95–100 s | "Timeless code, now with a paper trail. Try `palifork fork`." | Return to catalog page; hold 5 s on identity line. |

Total read-aloud: ~110 words at ~65 wpm ≈ 100 s. If over, cut the Source-tab paragraph first.

## Shot checklist
- [ ] Every URL above opens logged out.
- [ ] Terminal transcript matches `docs/onyx-demo.md` hashes exactly.
- [ ] No wallet popup appears (do not call gnokey during recording).
- [ ] Voice is human; no music bed that obscures narration.
- [ ] Export ≥720p; caption the two tx hashes in the terminal shot if text is small.
