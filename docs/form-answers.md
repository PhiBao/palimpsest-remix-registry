# DoraHacks form answers (paste-ready)

These fields come from the live form screenshot and the event page. Wallet address is from `docs/prize-wallet.md`.

## Build name
Palimpsest

## Brief description of this Build
Fork a live Gno realm in one command. The original author stays credited and gets paid.

## Upload Logo
`assets/logo.png` (512 x 512 PNG)

## Tags
Developer Tools, Infrastructure, Open Source, dApps. Choose the closest available options; if only a few are allowed, pick Developer Tools and Infrastructure.

## Website / project link
https://github.com/PhiBao/palimpsest-remix-registry

## Gno.land testnet deployment link (gnoweb URL of your realm or app)
https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1

## Realm or package path
`gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`

An importable package is also deployed at `gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1`. If the form allows only one path, use the realm path above.

## Is this a new project, or one started before Gnome Tavern?
New project. It started during Gnome Tavern on 23 November 2026. Every line of code, every test, the diagrams, the documentation and the demo video were made during the program. No prior project, design, or asset was reused.

## Gno.land wallet address for prize payout
`g1aynjm6r89tq9lrec0gzp7wnqsf5nm42wv9sjsu`

## Demo video
`demo/palimpsest-demo.mp4` (85 s, 1080p, human narration, subtitles)

## Description (Markdown)

```markdown
## The problem

Gno.land publishes every contract as readable source. When a builder copies a deployed realm, the chain keeps no record of where the copy came from. The original author gets no credit and no share.

## How it works

`palifork fork --parent <realm-path> --as <your-path>` reads the parent's source from the chain, hashes it, deploys a copy under your own address namespace, and registers parent, child, source hash and fee in one Gno realm. The exact attached fee is forwarded to the author in the same transaction. The registry keeps nothing.

## What you can do

- Browse a live catalog of remixable works, rendered by the realm itself in gnoweb. No frontend to install.
- Open a work plate to see the maker, fork fee, exhibition history and an on-chain lineage tree.
- Fork a deployed realm in one command and get a public receipt with author attribution and a badge that imports `p/lineage/v1`.
- Check any fork with `scripts/verify.py`. It re-fetches both source bundles from public RPC, recomputes the canonical hash, and reads the fee event. It shares no code with the product.

## Tech stack

Gno realms and pure packages, gnoweb rendering, gnokey signing, a Go CLI, a Python verifier and the Onyx testnet. There is no backend, no hosted service and no server-side secret.

## Hackathon requirements

- Live Onyx deployment: https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
- Public repo with commit history and README: https://github.com/PhiBao/palimpsest-remix-registry
- Real Gno component: a deployed realm plus an importable pure package
- Demo video: 85 seconds, 1080p, real live pages and real transactions
- Proof: a real fork with 1500 ugnot forwarded between two different addresses, tx `ZuPJqO68W5yoD3iC7KeOqfBjlst1katLog7fDF7ONes=`
```
