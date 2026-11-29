# California POI provider — implemented design (Issue #51)

The provider design is implemented: PR #52 merged SailingGo 1.18.0/v444, and PR #53 supplies the unified regional marine follow-up (development v445). The current API contract and configuration are in [POI_API.md](POI_API.md); the active checkpoint is [CURRENT_WORK.md](../CURRENT_WORK.md). Source integration is not proof of deployment.

## Source and index decisions

Overture Places release 2026-11-18.0, two dated California-overlapping Parquet objects, and 2026 Census TIGER/Line state boundary were selected for terrestrial data. The verified immutable generation contains 199475 records across seven categories; source/license inventory and full notices are in [POI_DATA_NOTICES.md](POI_DATA_NOTICES.md). The native Go disk-backed grid was selected after measured full-payload parity. The staged manager and reader are documented in [POI_STATEWIDE_BUILD.md](POI_STATEWIDE_BUILD.md) and [POI_READER.md](POI_READER.md). Preserve the existing data; no rebuild/acquisition in the integration phase. Optional reviewed website index is separate.

Reuse the existing SailingGo curated marine asset 14 (774 total, 465 scoped regional records: 234 marinas, 151 ramps, 80 fuel docks; no pumpouts), validated by the existing digest, with stable IDs, coordinates, source provenance and optional websites. No statewide marine coverage claim or additional source acquisition. See [POI_SOURCE_SPLIT.md](POI_SOURCE_SPLIT.md). The same configured provider behavior applies to production and preview; specific source obligations remain separately documented and actual activation requires owner approval.

## HTTP and consumer contract

Exact GET/OPTIONS paths /api/poi/status, /api/poi/categories, /api/poi/bbox and /api/poi/attribution, version 1, 15 native GPS Map categories (11 provider keys including unavailable pumpout), strict seven-field native waypoint objects, category and optional website outside the waypoint. GPS Map owns static category graphics. Four selected categories, 200 default/500 maximum records, ordered bounded viewport, 512 KiB encoded response, deterministic truncation, bounded admission/rate/query time, ETag, source-aware version. Approved exact production and stable Cloudflare branch preview origins; no credentials, no wildcard CORS, no new exemptions for protected routes. No write API or personal storage mutation. Anonymous reads are intentionally public, not restricted by CORS.

GPS Map PR #63 provides transient read-only browsing, shared visibility, website links, native inspection and actual source attribution, with no new storage/Worker schema. Optional local harness is a test utility using the ordinary provider, not an alternative runtime mode. Device/HTTPS and combined resource acceptance remain outstanding; see both CURRENT_WORK documents. Earlier sample designs and proposed alternatives are superseded; measured evidence is retained in the linked technical reports and Git history.
