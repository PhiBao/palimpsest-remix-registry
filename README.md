<img src="assets/logo.png" alt="Palimpsest layered-page logo" width="72">

# Palimpsest

**Fork a live Gno realm in one command — the original author stays credited, and gets paid.**

- **Live app:** https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1
- **Demo video:** [watch the 85-second demo](demo/palimpsest-demo.mp4) (subtitles: `demo/palimpsest-demo.srt`; script and shot list in `docs/video-main.md`)
- **Try it in 60 seconds:**
  1. Open the [catalog](https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1) and read a work plate.
  2. Run `PALIMPSEREST_REGISTRY=gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1 palifork doctor` then `palifork fork --dry-run --parent <work-path> --as <your-path>`.
  3. Run `python3 scripts/verify.py --child gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineagefork --registry gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1` and see the hash, the imported lineage module and the fee recomputed from public RPC.
- **Proof:** [work plate](https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:w/1) · [fork receipt](https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:f/1) · [cross-address receipt](https://onyx.testnets.gno.land/r/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/palimpsest/v1:f/3) · [fee + registration tx](https://gnoscan.io/transactions/details?txhash=3eVAkykeCj9FfdEuGpspr2Yoe02R%2BSTXC7Ht29lBc8Q%3D) · [importable package](https://onyx.testnets.gno.land/p/g1gmh3z93ctrrvvmx5p33y6laaqd0fk9mz5ypyt8/lineage/v1) · [full proof log](docs/onyx-demo.md)

---

## Product

Gno.land publishes every realm as human-readable on-chain source ("timeless code") under a license that requires Strong Attribution. But nothing records that a new realm descended from an existing one, and nothing routes value to the original author. Builders copy-paste from gnoweb's Source tab; authors get no credit and no share.

Palimpsest makes the fork a first-class on-chain act. An author registers a deployed realm, sets an optional fork fee, and a builder runs one command that fetches the parent's on-chain source, deploys it under their own namespace with an `ATTRIBUTION.md`, and registers the parent → child lineage and the fee in a realm. The fee is forwarded to the author in the same transaction; the registry keeps nothing.

- **Who it is for:** a Gno builder starting from a working deployed realm, and the author whose code gets reused.
- **Value appears** the moment a fork is registered: the author's address is visibly attached to the derivative, and any fee is paid on-chain.
- **Key insight:** because Gno stores full readable source on chain, a fork can be a composable, attributable software supply chain — not a copy-paste with no paper trail. This is not possible on bytecode chains.
- **Why now:** ~69 new realms landed in this hackathon; Gno.land's own contribution page asks for tooling and infrastructure and warns that many entries are AI-generated. Palimpsest is a deterministic, testable mechanism with a real proof — not a claim.

## User experience

1. Browse the catalog as an accession register in gnoweb — no frontend to install.
2. Open a work plate: museum-label data (maker, medium, block, source, manifest), exhibition history, and an on-chain SVG lineage tree.
3. `palifork fork --parent <deployed-path> --as <your-path>`: fetch, hash, scaffold, deploy, register, pay.
4. Open the fork receipt: parent, hash, fee, attribution badge, and the exact verifier command.
5. Anyone runs `scripts/verify.py` and gets PASS/FAIL lines from public RPC only.

Activation = the first registered fork. Retention: authors check new forks on their work plate, and downstream projects import `p/lineage/v1` for validation/badges. Sharing: badge SVGs embedded in READMEs and gnoweb pages carry the attribution.

## Innovation

What becomes possible: **forking a live smart contract with a permanent, independently checkable paper trail and automatic author payment**, in one command. It is not "AI": the proof is deterministic recomputation of a canonical source hash from RPC. It is not a thin wrapper: there is an on-chain registry realm, an importable pure package, a CLI that signs via the user's `gnokey`, and a standalone verifier that shares no code with them.

## Hackathon relevance

- **Track:** Default Track (the event has only one track — no partner prizes exist; DoraHacks is the host, not a sponsor).
- **Judging criteria:** technical quality — 2 on-chain programs, adversarial tests, events, independent verifier; user appeal — a self-rendering gnoweb UI with real content; creativity — source-derived lineage and royalties, absent from the field; docs/demo — this README and a scripted real-deployment video.
- **Platform integration map:** realm → `realm/palimpsest.gno`; importable package → `package/lineage.gno`; gnoweb `Render` → `renderCatalog/renderWork/renderFork` in the same file; events → `chain.Emit` in `RegisterWork/SetTerms/RegisterFork`; RPC `vm/qfile`, `vm/qeval`, `vm/qrender`, `block_results` → `cli/rpc.go` and `scripts/verify.py`; Onyx deployment → `scripts/deploy.sh`, `docs/onyx.md`.

## Provenance

Built during the hackathon: the realm, package, CLI, verifier, tests, diagrams, design review and all docs. Reused: the Gno toolchain (`gno`, `gnokey`, `gnodev`), stdlib Go/Python, and Gno's `p/nt/testutils`, `p/nt/urequire` (test dependencies) and `chain/banker`. No starter project was copied. Planning artifacts live in `~/common/discovery/gnome-tavern/` (idea/research/spec only; no pre-event code). AI tools were used for research, planning and code generation; every spec/steering file is in that discovery folder, and no AI-generated voiceover or video was produced.

## Architecture

Frontend = gnoweb rendering of the registry realm; CLI = local Go binary; chain = realm + pure package on Onyx; verifier = standalone Python. **No backend, no hosted service, no database, no secrets on a server.** See [`../common/discovery/gnome-tavern/build/ARCHITECTURE.md`](../common/discovery/gnome-tavern/build/ARCHITECTURE.md) for the full decision record.

Data flow: author `RegisterWork` → optional `SetTerms`; builder `palifork fork` → `vm/qfile` source listing → per-file fetch → canonical hash → local scaffold → `addpkg` → `RegisterFork(parent, child, hash)` with exact attached fee → realm forwards 100% to author via `banker`. Reads are JSON strings for the CLI; UI is Markdown + data-URI SVG.

Three diagrams answer real questions ([source HTML](diagrams/)):

![Architecture](docs/review/diagram-architecture.png)

![Fork flow](docs/review/diagram-fork-flow.png)

![Fee transaction flow](docs/review/diagram-fee-flow.png)

## Running

```sh
# Prerequisites: gno/gnokey >= v1.8.0, Go >= 1.23, Python >= 3.10
export PATH="$HOME/.gno/bin:$HOME/local/go/bin:$PATH"
cp .env.example .env                 # fill in key name and registry path; never commit .env
cd realm && gno fmt . && gno lint . && gno test .
cd ../package && gno fmt . && gno lint . && gno test .
cd ../cli && gofmt -w *.go && go vet ./... && go test ./... && go build -o palifork .
cd .. && python3 scripts/verify.py --child <child> --registry <registry>
sh scripts/deploy.sh --dry-run        # shows the two addpkg commands
```

Local `gno test` of the realm needs the package resolvable in the module cache. With a `gnodev` node loading both modules, run `gno mod download -remote-overrides 'gno.land=http://127.0.0.1:26657'` from `realm/` first. Node/toolchain versions are recorded in `docs/toolchain.md`.

## Demo

Live: the catalog URL above. Flow: open work plate → run `palifork fork` (or replay the recorded transcript in `docs/onyx-demo.md`) → open fork receipt → run `verify.py`. Judge should try `verify.py` first: it proves the claim without trusting our UI.

## Verification

| Claim | Status | Artifact |
|---|---|---|
| Realm + package deployed and working | **Real, live** | deploy txs in `docs/onyx.md`; gnoweb HTTP 200 |
| Fork of a deployed realm | **Real, live** | child realm + `ForkRegistered` event |
| Child imports `p/lineage/v1` | **Real, live** | `attribution.gno` in `…/lineagefork`, verified by both verifiers |
| Cross-address fee payment (different author and forker keys) | **Real, live — builder-run test** | `docs/cross-address.md`, tx `ZuPJqO68…es=` |
| Independent author/forker from the community | **Not done — needs-me** | disclosed in `docs/cross-address.md`; two builder-created keys are not independent usage |
| Author paid on fork | **Real, live (testnet ugnot)** | bank transfers + `FeeForwarded` event, tx in `docs/onyx-demo.md` |
| Lineage/hash verifiable independently | **Real** | `scripts/verify.py` all-PASS from public RPC |
| Similarity of sources | **Computed off-chain** | verifier re-fetches both sources and applies the package rename |
| Video | **Script only** | founder records; no generated video/voiceover |
| No mocked functionality | — | there are no fixtures in the core flow; all tests use `gnodev`, all demos use Onyx |

## Security and reliability

Secrets stay in the user's `gnokey` keybase; the CLI reads the passphrase from stdin into process memory and never logs/stores it. Caller identity comes from `cur` + `IsCurrent()`; payments require `IsUserCall()` and an exact amount, so overpayment aborts instead of locking funds. Named namespaces cannot be registered (ownership is unverifiable). No exported pointer to internal state; no stored `realm` values; no `unsafe.PreviousRealm`. Full checklist in `docs/attacks.md`. Failure states and recovery commands in `docs/failure-states.md`.

## Limitations and roadmap

- Lineage is self-attested on chain; a realm cannot fetch another package's source. The verifier closes this off-chain. It is not a plagiarism detector.
- Only address-namespaced realms can be registered as works; named namespaces need an external allowlist.
- Storage uses plain maps, documented up to ~500 records; migrate to `avl.Tree` for larger scale.
- Fees are testnet ugnot with no monetary value; the mechanism is the proof, not an economy.
- Onyx may reset (event disclosure); runbook in `docs/onyx.md`.
- Roadmap: named namespaces, avl migration, mainnet deployment, downstream imports of `p/lineage/v1`, retention metrics.
