# DoraHacks submission draft (paste-ready; NOT submitted)

Event: Gnome Tavern Hackathon | Gno.land — https://dorahacks.io/hackathon/gnome-tavern/detail
Source of fields: the public submission-requirements text on the event page (the actual form is behind login; founder must confirm exact field labels at submission time — **needs-me**).

| Field | Answer |
|---|---|
| Build name | Palimpsest |
| Track | Default Track (only track) |
| Short description | Fork a live Gno realm in one command — the original author stays credited, and gets paid. |
| Category / tags | Crypto / Web3 · Developer tooling · Gno.land · On-chain provenance · Open-source infrastructure |
| GitHub link | https://github.com/PhiBao/palimpsest-remix-registry |
| Live deployment link | https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1 |
| Deployed contract / package | `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1` and importable `gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1` |
| Demo video | Script in `docs/video-main.md` — **needs-me: founder records and uploads**; paste URL here |
| Team | Single builder (pseudonymous handle PhiBao on GitHub); KYC only if selected |
| Partner prizes | None exist for this event — no field to fill; DoraHacks is host only |
| Anything else | README is at the repo root; proof log `docs/onyx-demo.md`; verifier `scripts/verify.py` |

## Long description (paste if the form asks)
Gno.land publishes every realm as readable on-chain source under a Strong Attribution license, but nothing records that a new realm descended from an older one, and nothing pays the original author. Palimpsest turns the fork into a first-class on-chain act. One CLI command reads a deployed realm's source with `vm/qfile`, computes a canonical hash, deploys a renamed copy under the builder's own address namespace with an `ATTRIBUTION.md`, and registers parent → child lineage in a Gno realm while forwarding the exact attached fee to the author. The whole UI is the realm's own `Render()` in gnoweb — no hosted frontend, no backend, no secrets. An importable `p/lineage/v1` package supplies validation and attribution badges, and a standalone Python verifier re-derives the hash and reads the fee events from public RPC. Proven live on Onyx: a real fork with 1000 ugnot forwarded in the same transaction (`FeeForwarded` + `ForkRegistered` events).

## Partner write-ups
Not applicable — no sponsor/partner prizes in this event. The platform primitives used are documented in the README's "Platform integration map".
