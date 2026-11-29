# CURRENT_WORK — SailingGo

## Unified POI follow-up — Issue #51

Owner NEXT authorizes one POI implementation across environments under Homepage policy v1.4.0. Branch feature/issue-51-unified-poi from main 03066d5e052ce44c5d84c75d4cf08fc714c5b40c (merged PR #52, 1.18.0/v444); development v445, semantic 1.18.0 unchanged. Draft [PR #53](https://github.com/richard-mauri/pittsburg-saildata/pull/53); exact-head CI and reconciliation evidence in PR metadata. GPS Map PR #63 stays the 2.3.0 candidate. Production version and activation not verified.

## Implemented contracts

Opt-in read-only statewide California terrestrial POI API: exact status/categories/bbox/attribution routes with narrow public auth exemption and origin checks; default unavailable unless explicitly configured reviewed generation. 199475 accepted Overture 2026-11-18.0 records in seven terrestrial categories, bounded 4-category/200-result/512 KiB response, 0.5-degree dimensions and 0.125-degree-square area, grid index, stable IDs, source attribution, rate and concurrency bounds. Native waypoint seven-field contract unchanged. See docs/POI_API.md, docs/POI_READER.md, docs/POI_STATEWIDE_BUILD.md and POI_DATA_NOTICES.md. No automatic refresh or public marine activation.

Owner generated private/poi-california-2026-11-18.0/generation and verified all 199475 IDs. Optional websites-v1.json produced from exact pinned sources: 157075 valid URLs, 42400 missing/invalid, 17299060 bytes, SHA-256 7ba2c379c876d51bc702e4865e041e0ace0b4a149103f38da69b6e52f71f4206. Explicit reviewed SAILING_POI_WEBSITES_SHA256 enables index; no external link requests, dataset unchanged. Websites optional in response envelope; no native schema change.

The common optional SAILING_POI_MARINE_ASSET uses existing asset 14 and exact digest 830225558ed19e950e58d577db6fad41a46521c2f3023ee98b4d1c6c31f26fc3, 465 scoped records (234 marina, 151 ramp, 80 marine fuel, zero pumpout), 408 DBW/56 OSM/1 override. Combined 199940. No special marine token, header, bind or cache behavior. Same CORS rules include the exact stable Cloudflare branch preview origin and GPS Map production. Existing asset/generation unchanged.

Existing street tile API and authenticated weather, preferences, navigation, NOAA cache and tunnel unchanged. Public street tile proxy: exact numeric XYZ z0–19, validated 256px PNG <=1 MiB, allowlisted OSM HTTPS, no credentials/redirects, memory LRU 512/32 MiB, 8 upstream slots, 8/s burst 16, 32 waiters, bounded deadlines. See ARCHITECTURE.md and DEVELOPMENT.md.

## Acceptance and outstanding work

Owner actual base-generation loopback passed: 8 sequential p95 78.163 ms, 32 concurrent p95 157.654 ms versus provisional 100 ms target; incremental RSS snapshot 49072 KiB (~47.92 MiB), below provisional 64 MiB snapshot target; parity, auth denial, CORS, bounds, conditional and attribution passed, 16/16 accepted/limited burst. Combined website/marine peak RSS, true cold cache and latency unmeasured. Do not claim target met. Owner repeated FINISH after discussion of deferrals; no new benchmark or authenticated Safari regression observed. Production POI activation, CORS and full HTTPS/iPhone acceptance are separate operational steps. Previous preview iOS fetch could not reach the unactivated provider; stable Cloudflare branch preview now allowed in source; provider reachability/activation still needed. Owner preview street tiles showed 429; investigate normal interactive headers separately, no live bursts.

Pumpout and statewide marine coverage deferred. Source-specific DBW terms and ODbL obligations recorded in docs/POI_DATA_NOTICES.md; no clearance claimed or publication authorized.

## Operating constraints

Owner Mac ~/projects/sailing-go; preserve working tree, credentials, private counters, preferences, private generation, caches, tunnel and binaries. Operational NOAA cache cache/nautical_tiles: SCAMIN-disabled v3, 12499 PNGs, 75173427 bytes; no old-cache rollback; horizontal land-color boundary unresolved, z12 limited, soundings z13–15 accepted. No production install, restart, configuration, publication, tags or release under FINISH alone. Before integration merge confirm no unintended deployment; GPS Map gh-pages publication has been observed and requires separate authorization. Owner normal ./devbuild.sh once and separate module checks where applicable; do not run sailgo.sh without explicit approval. PR #53 is the authoritative current exact-head evidence; paired GPS Map PR #63 remains separate.

NEXT implementation committed: normal marine loader, common CORS/cache/attribution, tests and build v445. Paired GPS Map harness and origin-independent credits implemented. Original implementation head a3ca8bd78a9590881276587bb1437fa7936e8470 passed PR/push CI; documentation follow-up requires its own exact-head CI. Cloudflare bot confirmed stable branch preview for consumer implementation head ebc42de6. Next owner action after current CI: guarded checkout/build and separately authorized provider configuration/launch before HTTPS acceptance. Mac local state inaccessible. No production merge, launch or publication authorized.
