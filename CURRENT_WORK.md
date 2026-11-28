# CURRENT_WORK — SailingGo

## Intended source baseline

Owner FINISH authorized [Issue #51](https://github.com/richard-mauri/pittsburg-saildata/issues/51) / [PR #52](https://github.com/richard-mauri/pittsburg-saildata/pull/52), branch feature/issue-51-california-poi, base main 75d6f170f835a76d38217f0c89bcdb0a6f2b6735. MINOR 1.17.0 → 1.18.0 (additive POI API), source build v444. Production previously owner-confirmed v1.17.0/v443; no new production version observed. Pre-FINISH head 6e29c158dd63c53955f17cc770198390f82a2db7 passed PR CI 46093818996 and push CI 46093813170. Current merged Homepage policy v1.3.0 governs. Exact final-head CI, merge and cleanup evidence belongs in PR #52. This source candidate is not an installation or launch.

## Implemented contracts

Opt-in read-only statewide California terrestrial POI API: exact status/categories/bbox/attribution routes with narrow public auth exemption and origin checks; default unavailable unless explicitly configured reviewed generation. 199475 accepted Overture 2026-11-18.0 records in seven terrestrial categories, bounded 4-category/200-result/512 KiB response, 0.5-degree dimensions and 0.125-degree-square area, grid index, stable IDs, source attribution, rate and concurrency bounds. Native waypoint seven-field contract unchanged. See docs/POI_API.md, docs/POI_READER.md, docs/POI_STATEWIDE_BUILD.md and POI_DATA_NOTICES.md. No automatic refresh or public marine activation.

Owner generated private/poi-california-2026-11-18.0/generation and verified all 199475 IDs. Optional websites-v1.json produced from exact pinned sources: 157075 valid URLs, 42400 missing/invalid, 17299060 bytes, SHA-256 7ba2c379c876d51bc702e4865e041e0ace0b4a149103f38da69b6e52f71f4206. Explicit reviewed SAILING_POI_WEBSITES_SHA256 enables index; no external link requests, dataset unchanged. Websites optional in response envelope; no native schema change.

Regional marine preview uses existing asset 14, digest 830225558ed19e950e58d577db6fad41a46521c2f3023ee98b4d1c6c31f26fc3, 465 scoped records (234 marina, 151 ramp, 80 marine fuel, zero pumpout), 408 DBW/56 OSM/1 override. Explicit local-only path, exact loopback bind/Host/peer/no Origin, random per-run capability and no-store, no public marine distribution. Combined local preview 199940 records. GPS Map PR #63 uses the isolated harness; owner observed mixed native markers and website inspection. Preserve source asset and original generation.

Existing street tile API and authenticated weather, preferences, navigation, NOAA cache and tunnel unchanged. Public street tile proxy: exact numeric XYZ z0–19, validated 256px PNG <=1 MiB, allowlisted OSM HTTPS, no credentials/redirects, memory LRU 512/32 MiB, 8 upstream slots, 8/s burst 16, 32 waiters, bounded deadlines. See ARCHITECTURE.md and DEVELOPMENT.md.

## Acceptance and outstanding work

Owner actual base-generation loopback passed: 8 sequential p95 78.163 ms, 32 concurrent p95 157.654 ms versus provisional 100 ms target; incremental RSS snapshot 49072 KiB (~47.92 MiB), below provisional 64 MiB snapshot target; parity, auth denial, CORS, bounds, conditional and attribution passed, 16/16 accepted/limited burst. Combined website/marine peak RSS, true cold cache and latency unmeasured. Do not claim target met. Owner repeated FINISH after discussion of deferrals; no new benchmark or authenticated Safari regression observed. Production POI activation, CORS and full HTTPS/iPhone acceptance are separate operational steps. Preview iOS online fetch cannot reach local provider; not established as an iOS defect. Owner preview street tiles showed 429; investigate normal interactive headers separately, no live bursts.

Pumpout and statewide marine coverage deferred; public DBW redistribution rights unresolved. Existing OSM PBF may support approved offline audit; no new acquisition or public marine data transfer. Maintain full attribution/rights review before public activation.

## Operating constraints

Owner Mac ~/projects/sailing-go; preserve working tree, credentials, private counters, preferences, private generation, caches, tunnel and binaries. Operational NOAA cache cache/nautical_tiles: SCAMIN-disabled v3, 12499 PNGs, 75173427 bytes; no old-cache rollback; horizontal land-color boundary unresolved, z12 limited, soundings z13–15 accepted. No production install, restart, configuration, publication, tags or release under FINISH alone. Before integration merge confirm no unintended deployment; GPS Map gh-pages publication has been observed and requires separate authorization. Owner normal ./devbuild.sh once and separate module checks where applicable; do not run sailgo.sh without explicit approval. PR #52 is the authoritative exact-head evidence; paired GPS Map PR #63 remains separate.

FINISH version assertions synchronized in activity_test.go after initial release metadata CI detected the fixed semantic/build version expectations; all other activity contract assertions retained. Final exact-head CI in PR #52.
