# Independent validation kit (needs a human)

Goal: replace the first-party demo with an **independent author paid by an independent forker**. Do not use a second team-controlled wallet and do not fund their wallets from the build key; that would be fake validation.

## What to ask (Discord `#gnome-tavern-hackathon`, X, or DMs)

> I'm building Palimpsest — fork a live Gno realm in one command, with the original author credited and paid. I have it working on Onyx, but my demo author and forker are the same key, which proves the mechanism but not the social proof. If you have a realm deployed on Onyx, would you register it as a remixable work, set a small fee (e.g. 1000 ugnot), and let someone else fork it? You keep your key and your faucet grant; I only need the public addresses. I'll write up exactly what happened, including that we don't know each other.

## Exact flow for the recruited author

1. They create/use their own `gnokey` key and get their own faucet grant: `https://faucet-agent.onyx.testnets.gno.land/fund`.
2. They give us only their public `g1…` address and the path of a realm they actually deployed.
3. Their address namespace must own the work path: `gno.land/r/<their-address>/…`.
4. Run `palifork register-work --parent <their-realm-path> --title '<title>'` with their key, then `palifork set-terms --parent <their-realm-path> --fee 1000`.
5. The forker (different key, own faucet grant) runs `palifork fork --parent <their-realm-path> --as gno.land/r/<forker-address>/<name>`. The child must be in their namespace; package name must be a Go identifier.

## What to record honestly
- Both public addresses, both work/receipt URLs, both tx hashes.
- Whether they were recruited from the community and whether they have any relationship to the builder.
- State plainly if a participant withdrew or could not complete it.

## Acceptance criteria
- `FeeForwarded` event shows `to = author-address` and amount = work fee.
- Bank events show forker → realm → author, with different addresses at the ends.
- `python3 scripts/verify.py --child <child> --registry <registry>` prints all-PASS from public RPC.
- The deployed child contains `attribution.gno` importing `p/lineage/v1`.

If recruitment fails, keep the current first-party proof and say so; do not fabricate a second identity.
