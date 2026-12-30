# Reader engine qualification, task 0234

## Decision on 2026-12-30

**No-go for rollout.** Keep the existing plain renderer. The paginated
and scrolled trials both reached the pinned paginator. Chromium denied
its inline shadow stylesheet on all 12 attempts across two runs. A passing
test here proves that a refusal leaves readable text. It cannot qualify
paging, vertical page layout, gesture navigation within the engine or
logical position restoration in a successfully rendered Foliate page.
Revisit the engine choice before 0235 and the release checks in 0241.
Do not enable it based on the completion status of this experiment.

## Inputs and boundary

[ADR-0031](../decisions.md#adr-0031--isolated-foliatejs-paginator-qualification)
pins the [upstream source](https://github.com/johnfactotum/foliate-js/blob/78914aef4466eb960965702401634c2cb348e9b1/paginator.js).
The archive contains the reader, format modules, vendor code, styles,
tests and demo. The only selected runtime module is the 44,222-byte
paginator. Its SHA-256 is
`51cec81572d5d182e231fe68ce9c3b5489a0976b36172060516336ba893565ea`.
It has no module imports. The package lock pins the archive with SHA-512.
Install with `pnpm --dir web install --frozen-lockfile --ignore-scripts`.
With the cache populated, an independent `--offline` installation reused
94 packages with zero downloads and produced the same paginator digest.
The normal offline Vite build contained no paginator registration or trial
renderer. The adapter is accessible only from a separate Playwright entry.

The initial isolated policy probe rejected a blob frame and an inline
style. The adapter requests no neighbors, uses the exact supplied section
and exposes a single loadable local blank frame. It creates text nodes,
including empty paragraphs, on load. No book HTML is parsed and no object
URLs are allocated. Unload releases the section. The adapter subscribes
with an abort signal, cancels pending startup and lets the pinned engine
finish its scheduled background read before disposing after a refusal.
The upstream module still inserts a style in a closed shadow root. The
production header remains `default-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'`.
No third-party requests, book fetches or progress writes were observed.

## Evidence and reproduction

Run the two commands below from the repository root with cached dependencies,
the locally installed Go toolchain and Playwright Chromium available.

```sh
pnpm --dir web exec vitest run src/reader/foliateAdapter.test.ts
pnpm --dir web exec playwright test e2e/readerFoliate.spec.ts --workers=1 --repeat-each=2
```

The test uses a temporary Vite entry overlaid into a Go binary. A disposable
loopback process supplies production headers. The fixture uses a synthetic
section with inert HTML-looking strings, Cyrillic, Japanese, emoji and an
empty paragraph. It exercises dark mode, Enter and touch selection, PageDown,
360×740 and 900×520 layouts. The scrolled trial requests vertical-rl.
The fallback preserved all 143 paragraphs after resize and the DOM range
conversion returned paragraph 0, code-point offset 2 after a surrogate pair.
Unit tests cover blank lines, unload and late callbacks. A separate browser
case cancels the local module load and verifies zero stale mounts or reports.

| Measure | Observed in two offline runs |
| --- | --- |
| Browser | Chromium 159.0.8154.6, Playwright 1.65.1 |
| Plain fixture and trial assets, uncompressed | 248,447 and 274,320 bytes |
| Initial requests and extra requests for six attempts | 3 local assets and 1 lazy local module |
| Plain readiness from navigation, including checks | 95 and 102 ms |
| Mode selection through visible fallback, including input | 74–177 and 68–215 ms |
| JS heap after forced GC, KiB, plain then after each two attempts | 2194 → 3507 → 3676 → 3772 and 2190 → 3499 → 3686 → 3776 |
| Page errors after disposal fix | 0 |

The small increase after loading the module is a short-run measurement.
It does not establish long-session memory stability. The timings measure
two different operations and cannot rank successful reading engines.
The test intentionally reports only counters and timings.
