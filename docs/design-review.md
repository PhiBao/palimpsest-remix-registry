# T17 — Anti-slop design review (real browser, 2026-11-29)

Checked `docs/review/{catalog,w-1,f-1}-{1440x900,390x844}.png` in Chromium against `DESIGN.md` §5 and AGENTS.md §4/§7.

First pass FAIL: the catalog's 5-column table broke on mobile ("For ks", "Fe e") and the work/receipt two-column label tables wrapped labels ("Mak er", "Med ium"). This was a hierarchy/composition problem, not something to decorate away.

Changes made:
- Catalog is now an accession register of entries: bold `№ n — title` line, then maker · forks · fee on one wrapping line.
- Work plate and fork receipt use bold-label lines instead of 2-column tables.
- Exhibition history is a bulleted list, not a table.
- Kept the on-chain SVG lineage tree and attribution badge; oxblood/gold tokens unchanged.

Second pass: mobile and desktop are legible at 390 px and 1440 px; hierarchy reads as museum label / git receipt; no emoji, generic cards, gradients, or invented content. Remaining gnoweb chrome (header, contents sidebar, footer) is platform-owned and cannot be restyled. PASS.

No favicon is settable on gnoweb realm pages; identity is carried by the mark in the SVG badge and by the CLI/README (see DECISIONS.md D17).
