# T12 — local end-to-end fork transcript (gnodev, chain `dev`)

Command:
```
printf '<passphrase>\n' | /tmp/palifork fork \
  --parent gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1 \
  --as gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/forkcli9
```
Environment: `PALIMPSEREST_RPC=http://127.0.0.1:26657`, `PALIMPSEREST_CHAIN=dev`, `PALIMPSEREST_REGISTRY=gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1`, `PALIMPSEREST_KEY=palimpsest`.

Result:
1. Fetched 1 `.gno` source file from the parent via `vm/qfile`; canonical hash (after package rename) `12e1558e641e52b18a64383b0f1c2b50dd262ea76e2672510ef9075c9d19a407`.
2. Deployed `gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/forkcli9` from `forks/forkcli9`. Gas used 23,678,768; storage deposit 2,753,200 ugnot; tx `OL7JCQojFrLn/zoo3TMgjVykmEioGmxrfWM7++C0GBU=`.
3. Registered fork with exact fee 0. Return `(2 int64)`, `OK!`, tx `gMR6u9b63IjEmzTWWmwn/QaDY7a0RCqE=`, event `ForkRegistered` with id 2, parent, child, hash and fee 0.

Notes:
- A Gno package's `package` declaration must match the child path's last element. The fork renames it before hashing and deploying; `ATTRIBUTION.md` records the rename.
- The passphrase is read once by the CLI and passed to each `gnokey` subprocess; it is never written to disk or logged.
- Child names must be Go identifiers (letters/digits/underscore, no hyphens).
- The local node resets state on restart; `docs/render-*.txt` were captured from a seeded local node.
