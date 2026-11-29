# Marine export and Overture terrestrial source evidence (Issue #51)

Completed source evaluation: the existing curated marine asset and Overture terrestrial generation are the approved sources. Preserve both. The current unified provider contract is [POI_API.md](POI_API.md). This document retains aggregate diagnostics and catalog evidence, not a request to repeat acquisition.

## Local marine export

Read-only inspection of tracked assets/marine_places.json (asset 14, generator v32, updated 2026-09-25) shows 774 places in eight categories; 465 in initial provider scope (234 marinas, 151 launch ramps, 80 fuel docks). All 465 have coordinate provenance, 464 have upstream source IDs. The single missing ID is the explicit Antioch Marina Launch Ramp local override. The generator already applies DBW city/body-of-water discovery, OSM classification, source deduplication and manual overrides. Do not rerun it, modify its cache/asset, or expose protected endpoints. No pumpout records in this asset; region is northern/central coastal and Delta, not statewide.

cmd/poimarineexport reads bounded local asset, maps the three scoped categories, retains exact coordinates and source/coordinate provenance, uses source+category+source ID SHA256 namespaced IDs (explicit stable key for the one override), rejects unknown missing IDs, duplicates and invalid names/coordinates; timestamp is asset date at UTC midnight. Strict seven native waypoint fields; source metadata outside waypoint. No geocoding or inferred navigation access. Default emits aggregate report only; -export prints local diagnostic envelope, not a public dataset. Source-specific IDs may change if generator changes preferred source; durable cross-source ID continuity needs a future design. Other categories intentionally excluded, no new restaurant curation. No file writes by utility. Public redistribution not cleared: review ODbL derivative obligations, DBW factual data and applicable terms/permission, local overrides and collective vs derivative database licensing before publishing. Do not assume public availability grants redistribution rights.

## Overture catalog inventory (metadata only)

[November Places guide](https://docs.overturemaps.org/guides/places/) confirms point representations, taxonomy.primary/hierarchy/alternates and basic_category; old categories removed. [Licenses](https://docs.overturemaps.org/attribution/) include CDLA Permissive 2.0, Foursquare Apache-2.0 notice, AllThePlaces CC0; preserve source provenance and notices. Keep source layers logically separate; combined derivative may have additional obligations. The same Delta and SF boxes were compared with OSM; the subsequent statewide generation is documented in POI_STATEWIDE_BUILD.md.

[STAC catalog guide](https://docs.overturemaps.org/getting-data/cloud-sources/) and [STAC implementation](https://github.com/OvertureMaps/stac) describe per-file items with bbox and AWS/Azure assets, plus release item index. cmd/poiovertureinventory follows only pinned 2026-11-18.0 STAC JSON catalog within same host/release and places branch, 16 MiB response body budget, <=512 requests, 90-second deadline, no redirects/proxy or bulk data reads. Accepts known-length or streamed identity responses; cumulative consumed body bytes are capped even without Content-Length. Unknown-length response filling remaining budget is rejected conservatively. Transport framing/read-ahead are not measured. Compressed responses rejected; fails closed on unknown layout or missing asset size. Reports candidate Parquet paths and full object sizes intersecting either sample; candidate file extent is not feature coverage. Upstream STAC generator source confirms primary AWS HTTPS href, alternate S3 href and file:size; accept only the pinned AWS host/path (HTTPS or S3). Owner Mac HEAD on 2026-11-27 returned HTTP/2 200 application/json without Content-Length; original GET rejected at 0 bytes. Corrected reader accepts bounded unknown-length identity bodies, reports specific HTTP/encoding/size/read errors; regression tests include streamed exact/over-budget and truncated responses. Owner Mac GET inventory succeeded after the fix; see measured inventory below. Remote DNS previously failed. Synthetic metadata tests only. The completed inventory informed the approved whole-file acquisition and isolated offline DuckDB extraction. No new transfer is requested. If STAC inventory fails, return error, don't substitute an unbounded download.

Run individually from safe branch checkout:
```sh
go run ./cmd/poimarineexport
go run ./cmd/poiovertureinventory
```
Owner Mac marine aggregate passed 465/774, 408 DBW/56 OSM/1 override, SHA256 830225558ed19e950e58d577db6fad41a46521c2f3023ee98b4d1c6c31f26fc3, matching CI. No need to rerun marine report after HTTP-only fix. Return aggregate outputs only. Optional local-only marine export (stdout, no overwrite with shell noclobber):
```sh
(umask 077; set -C; go run ./cmd/poimarineexport -export > private/poi-marine-export-study.json)
```
Do not share the raw export or install it. Terrestrial counts and benchmark were subsequently completed; see POI_OVERTURE_PILOT.md and POI_MANAGER_PLAN.md. No changes to existing OSM pilot or production data.

## Owner Overture catalog inventory — 2026-11-27

Owner Mac corrected inventory completed successfully. Release 2026-11-18.0; 51,685 catalog body bytes, 19 requests, 16 Places items inspected, one candidate intersecting both pilot sample boxes. Item 00002 bbox [-179.81707763671875,34.78193664550781,-87.87828826904297,81.75200653076172]. AWS HTTPS object:
https://overturemaps-us-west-2.s3.us-west-2.amazonaws.com/release/2026-11-18.0/theme=places/type=place/part-00002-5783d80c-d44a-5845-9057-3a39013540b0-c000.zstd.parquet

Publisher STAC file:size 836166912 bytes (797.4 MiB); candidate extent is not actual facility coverage. The inventory was followed by the approved bounded whole-object acquisition and pilot described in POI_OVERTURE_PILOT.md. No repeat download.

The completed Overture samples (178 Delta, 4051 SF, both parity pass) informed the terrestrial selection; see [POI_OVERTURE_PILOT.md](POI_OVERTURE_PILOT.md). Statewide generation subsequently completed; see [POI_STATEWIDE_BUILD.md](POI_STATEWIDE_BUILD.md). The existing hash-pinned marine asset 14 supplies 465 regional records via the same configured read-only API, no preview-specific capability. DBW 408/OSM 56/override 1; source obligations and attribution in [POI_DATA_NOTICES.md](POI_DATA_NOTICES.md). Pumpout and further statewide marine acquisition deferred. No new source bytes or generator rerun in integration.
