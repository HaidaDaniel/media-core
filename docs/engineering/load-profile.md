# Load profile

Planning assumptions, not measurements: one owner, up to 10,000 works, 30,000 editions, 100,000 titles and about 1 million accumulated history/import rows over years. Daily use is tens of writes and hundreds of reads; occasional import up to 1,000 events per CLI batch, HTTP/MCP batches constrained by 1 MiB and at most 100 events. No scraping workload.

HTTP may remain resident alongside one Hermes process and occasional CLI commands. Start with one SQLite connection per process, WAL and short writes; bounded queries and cursor pages of 30/max 100. History and activity use edition/time indexes. Initial normalized substring search can scan title rows; instrument before adding FTS. Never sum publication-line counts or cross-edition progress.

Targets to measure later on a documented representative NAS: ordinary reads/search p95 under 300 ms on a warm 10k-work fixture; local mutations p95 under 500 ms outside contention; bounded busy wait 5 seconds. Resident RSS goal under 100 MiB before large imports is provisional. CLI/HTTP-disabled modes consume no resident resources; active serve/MCP do. No fabricated performance results or benchmark requirement for documentation.

Backup time/disk growth depend on DB size; require free space for snapshot + archive + restore rollback copy. Import validates a bounded envelope and commits per event; exports stream ordered rows. Concurrency tests verify no partial observations and deterministic dedupe, not production throughput claims. Larger workloads trigger measurement and a separate decision, not an automatic move to Redis/PostgreSQL.

## Large book on loopback, 2026-12-30 (0171)

Run `pnpm --dir web exec playwright test e2e/readerLoad.spec.ts --workers=1`.
A packaged SPA and Go 1.27.5 server received 3,000 local text files and
mixed Russian, Japanese and emoji paragraphs. Headless Chromium 159.0.8154.6
emulated a 390×844 touch viewport. The first successful focused run measured
20 alternating keyboard transitions between chapters 1 and 2 in each group.
This is a warm software baseline on the same host. Receiver timing starts
at Playwright interception and ends before forwarding the parsed response.
It includes loopback fetch, parsing and any artificial delay. It excludes
DOM paint, session and position requests. Use nearest rank 19 of 20 for p95.

| Added response delay | Chapter calls | JSON bytes | Largest reply | p95 |
| --- | ---: | ---: | ---: | ---: |
| 0 ms | 20 | 472610 | 46110 | 21 ms |
| 80 ms | 20 | 472610 | 46110 | 106 ms |

Interrupting page two of the contents left chapter 51 unavailable. The
visible Retry button fetched 50 entries in 960 bytes with no chapter body,
keeping chapter 1 open. Each keyboard turn then loaded one chapter plus
at most 50 entries. A new isolated login at 1080×800 revoked the first
session. A later write from that stale reader failed and left the stored
anchor unchanged. After a process restart and a new login, at 175% text size
the saved Unicode offset 1422 of paragraph index 80 was at y=65.78 CSS px.
The exact timings vary with host load. This baseline cannot establish
latency or throughput for physical devices or NAS storage.
