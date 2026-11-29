# POI read-only generation reader and attribution gate

The native Go disk-backed index is the implemented terrestrial reader. Preserve the existing statewide generation; no additional acquisition or rebuild in integration. No new module dependency. internal/poigrid opens schema 1 / ca-terrestrial-v1 generation in place, verifies bounded manifest/source identities, exact bytes/hashes on opened regular files, every sorted index entry and exact seven-field waypoint (UTF-16 and exact JSON keys including duplicates), contiguous payload offsets and unique IDs; reconciles every provenance row in payload offset order, status note, confidence threshold and license membership totals. Source dataset/license counts aggregate per waypoint, no raw names in report. Unknown/missing license fails. This is integrity and provenance consistency, not proof of source truth, signatures, publisher checksums, complete geographic coverage or validated datum transformation. Hierarchy not retained in provenance v1, cannot re-evaluate full category mapping from this sidecar. Files must remain immutable while open; hashes checked at open, not every query. No hot reload. Missing/corrupt generation disables POI only.

Search validates finite ordered coordinates, spans <=0.5 degrees and area <=0.125 sq deg, 1–4 unique supported categories, explicit limit 1–500. Four nonqueued admissions, 1 s context deadline, closed reader rejects searches, cancellation checked during iteration; file reads not independently interruptible. Bounded max-heap keeps lowest stable IDs by byte order, no full match list retained. Exact inclusive coordinate/category filter, deterministic ID ordering supersedes pilot cell order, same whole-record prefix under both row and encoded JSON array cap. Array <=496 KiB (16 KiB reserved for future HTTP envelope; entire HTTP response still must be checked <=512 KiB). Smaller caller byte budget allowed for testing. ScanForVerification diagnostic only. The reader is independent of the HTTP rate limiter and CORS; see POI_API.md.

The completed hardened-reader diagnostic used `go run ./cmd/poimanager verify` on the existing immutable generation; `/usr/bin/time -l` is optional for a future separately scoped measurement. 17 representative bounded queries including dense SF/LA, Delta, rural Sierra, Tahoe border, San Diego, sparse/outside and small byte budget; exact indexed vs scan full payload parity and byte accounting, 4 concurrent workers repeat all 17 queries, same results and truncation. Warm local file reads only; no true cold-cache, HTTP latency, or runtime RSS claim. Go heap/sys snapshots after open/GC not peak RSS; /usr/bin/time includes go run effects. Report aggregate only. CI synthetic corruption, exact JSON fields, ID order, admission/cancellation/close, byte/row cap, concurrent parity and race test. Previous 32-query benchmark remains historical, workload changed.

## Attribution gate
See [POI_DATA_NOTICES.md](POI_DATA_NOTICES.md) and accompanying licenses. The source metadata license membership is checked against allowlist, but source-dataset mappings must be reviewed against actual new aggregate inventory before publication. Public API documentation must include full license/NOTICE texts, modification notice and source attribution; no assumption the records are exempt computational results. Source obligations and publication approval are documented separately in POI_DATA_NOTICES.md; the marine layer is a separate validated data source served through the common API.


## Owner hardened reader acceptance — 2026-11-27

Owner supplied aggregate verify JSON for existing schema 1 generation; same manifest, source/index/payload/provenance hashes and counts as successful build in POI_STATEWIDE_BUILD.md. 199475 indexed and 199475 provenance rows reconciled, 3660 cells, exact license totals. No actual outer time -l RSS report in this upload; Go heap allocation 762952 bytes after initialization/GC, Go Sys 62937368 bytes, not RSS or peak memory. No source transfer, data change or runtime launch.

| Benchmark | Result |
|---|---:|
| Sequential queries, indexed vs scan full-payload parity | 17, pass |
| Concurrent queries, 4 workers | 68, pass |
| Sequential queries truncated | 6 |
| Indexed batch ms | 144.859709 |
| Scan batch ms | 1012.302833 |
| Indexed p95 ms | 68.674875 |
| Concurrent wall ms | 302.921042 |
| Concurrent p95 ms | 124.213792 |
| Returned JSON array bytes across sequential set | 1103136 |

Single-worker p95 meets provisional 100ms warm target; four-worker p95 exceeds it by 24.2ms, below 1s deadline. No cold-cache or HTTP tests; no proof of <=64 MiB incremental service RSS. Prior 32-query/cell-order 1.999667ms p95 is a different workload/order and is not a directly comparable regression baseline. Native grid selected; subsequent base HTTP measurements are in POI_API.md. No need to rebuild or redownload.

The reader is now integrated in the provider with the reviewed generation pin, separate optional websites and marine layer, exact routes, bounded HTTP responses and common CORS/cache rules. Current API contract and prior HTTP acceptance measurements: [POI_API.md](POI_API.md). Source review: [POI_DATA_NOTICES.md](POI_DATA_NOTICES.md). Live status/bbox and preview marina browsing observed; further device and resource acceptance remain separate.
