# Reading on a second device

## Decision

Keep scrolling as the default. Choose **Страницы** inside the reader for optional CSS columns and **Прокрутка** to switch back. Only the preference lives in browser storage. Both layouts use the same verified chapter and code-point anchor. If the module cannot load, the text stays readable with a visible warning and working chapter links. The Foliate trial remains isolated under ADR-0039. Revisit a default change only after testing real devices, exported books in a standalone reader and the production storage path.

## Method

Run `pnpm --dir web exec playwright test e2e/readerModes.spec.ts --workers=1`. The packaged web app and server use a temporary database and a synthetic inbox. The fixture contains 3,000 chapters, Russian, Japanese, emoji, two long paragraphs, a 12,600-code-point line with no spaces, two published translations and one draft. Tests use Chromium 159.0.8154.6 in headless mode. Viewport emulation and a fixed response delay cannot predict actual mobile or NAS performance.

The navigation sample uses the [0171 timing boundary](load-profile.md) on a 390×844 touch viewport. Each row takes 20 alternating keyboard transitions between chapters 1 and 2. Receiver time spans interception, loopback, parsing and artificial delay. Navigation time spans Enter through the target heading and renderer checks, including test driver overhead. Each p95 is the nineteenth sorted observation. Memory samples use the CDP heap after forced collection before, halfway through and after each series. They measure JavaScript only.

## Measured run with the rotation correction

| Mode | Delay (ms) | Receiver p95 (ms) | Navigation p95 (ms) | JS heap (KiB) |
| --- | ---: | ---: | ---: | --- |
| Scroll | 0 | 23 | 104 | 3512 → 4518 → 4566 |
| Scroll | 80 | 100 | 203 | 4566 → 4675 → 4713 |
| Pages | 0 | 22 | 120 | 4773 → 4852 → 4876 |
| Pages | 80 | 100 | 204 | 4876 → 4939 → 4962 |

One request per chapter, at most 50 contents entries per reply, zero progress writes and zero off-origin requests in these 80 transitions. Each group transferred 527,330 bytes with a maximum of 51,582 per reply, below the 128 KiB fixture bound. The second long paragraph at the end of chapter 2 accounts for the increase from the earlier fixture of 472,610 bytes. The 0171 receiver reference was 21 ms warm and 106 ms delayed.

The first switch to pages took 76 ms. In this sample pages added 16 ms to warm navigation p95 and 1 ms with the delay. The receiver p95 stayed within 2 ms of the warm reference and dropped 6 ms in the delayed group. The JavaScript heap grew by 189 KiB over the 40 paged transitions, with most growth in the first half of each group. This short, ordered sample cannot rule out slow leaks or isolate compilation costs.

## Regressions and coverage

- The original held-save case at `2fd831a` retained offset 358 but displayed it at y=513.5 on a 360 px screen. The unchanged case passed after `e370f3f` at y=99.5. A 360×740 phone rotated to 740×360 with the write pending. After a single save the session closed. An independent 1080×800 login resumed the same position, switched layouts and followed a bookmark from another chapter without a second save.
- On a 390×844 viewport, paragraph 80 and its offset survived switching, landscape rotation, resizing to 360×740 and reload. The final paragraph stayed visible through four rapid changes. Selection and the page boundary did not move progress. Import failure and late failure left the selected chapter readable.
- The test switches published versions and compares them at 1280×780. It exports the earlier version after explicit rights and omission confirmation. The EPUB spine and table of contents agree on chapters 1 and 4. Chromium renders both extracted XHTML files with scripting and networking off. The alternate translation and draft are absent. No standalone EPUB reader was installed, so application-specific import, typography and pagination remain unverified.
