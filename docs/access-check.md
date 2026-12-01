# T26 — Logged-out access check (2026-11-29)

All requests issued with plain `curl -L`, no cookies, no auth headers, no GitHub token. Results:

| Link | Status |
|---|---|
| Public repo https://github.com/PhiBao/palimpsest-remix-registry | 200 |
| Raw README (post-push) https://raw.githubusercontent.com/PhiBao/palimpsest-remix-registry/main/README.md | 200 |
| Raw proof log https://raw.githubusercontent.com/PhiBao/palimpsest-remix-registry/main/docs/onyx-demo.md | 200 |
| Live app / catalog | 200 |
| Registry source tab `:$source` | 200 |
| Work plate `w/1` | 200 |
| Fork receipt `f/1` | 200 |
| Forked child realm | 200 |
| Importable package | 200 |
| 5 GnoScan transaction pages (package deploy, registry deploy, child deploy, fee+registration, funding) | 200 each |
| Onyx RPC `/status` | 200 |

Need-me:
- Demo video: `demo/palimpsest-demo.mp4` and `demo/palimpsest-demo.srt`, present in the repo; script material removed. Upload the MP4 to the form before submitting.
- Submission form field labels behind DoraHacks login: founder confirms exact labels at submission time (draft in `docs/submission-draft.md`).

Nothing in AGENTS.md §23 is left implicit: live deployment ✓, public repo with commit history + README + `.env.example` ✓, demo video script ✓ (recording needs-me), technical walkthrough not requested by this event (proof is the README + verifier) ✓, proof links ✓, sponsor write-ups n/a (no sponsors) ✓, fallback recording script ✓, Q&A ✓, access check ✓.
