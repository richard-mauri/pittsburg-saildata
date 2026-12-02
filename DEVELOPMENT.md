# SailingGo — app-specific development and validation

Read [AGENTS.md](AGENTS.md) and [Homepage's authoritative suite development policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md). Shared Issues, branch/PR rules, six-part handoff, FINISH and cleanup are exclusively Homepage policy. These sections retain SailingGo's unique CI, local divergence, build and Mac/Safari requirements.

## GitHub Actions and limitations

For suite UI changes, compare the four HTML pages at identical Safari widths with the shared Homepage banner and controls in companion apps. Verify matching responsive gutters, one local portrait and return link, verified identity without suffix, and separate preference status. Preserve NOAA, map and preferences behavior.

SailingGo has its own `.github/workflows/go-ci.yml`: non-blocking formatting report, root Go tests and a root build on PRs targeting `main`. Verify its actual outcome on the exact PR head. The root `go.mod` now declares Go 1.22 because Homepage's pinned shared UI module requires it; CI uses Go 1.23. The nested `ui/` module remains independent and requires separate testing when edited. The shared Homepage policy does not replace app-specific CI.

A CI pass covers only performed jobs; it cannot verify local server startup, Safari, NOAA's current responses or Cloudflare Tunnel. Documentation-only changes require Markdown/content/link/path review and applicable CI, **not** a Mac build/restart.

## Complete owner-side Mac verification for runtime PRs

After checking for uncommitted local changes, substitute the **actual PR branch name** in the following and provide a copy-and-pasteable block in every runtime handoff:

```sh
cd ~/projects/sailing-go
git status --short --branch
# Stop if uncommitted changes are shown.
git fetch origin
git checkout ACTUAL-PR-BRANCH
git pull --ff-only origin ACTUAL-PR-BRANCH
./devbuild.sh
./sailing-go -version
```

`./devbuild.sh` is the **single** owner build/test command: it tests the root application package and builds the root binary. Do not separately request `go test` or `go build` from the owner. Review changed Go files for formatting; the CI formatting report is informational. Run relevant checks from `ui/` if that module changed. Do not start a competing listener or alter the local Cloudflare launcher outside explicitly approved scope. The production launcher `./sailgo.sh` may be run **only with separate owner authorization**, since it restarts the app and tunnel.

## Safari and operational acceptance

After the owner intentionally installs/launches a candidate, verify Conditions Now and Planning and Details, History time windows including 1h and 24h, mph/knots switching, wind recency and station overrides, predicted-current semantics, map click versus pan/zoom, overlays, and text/JSON endpoints. The `/wind-readings?station=PSBC1&wind_hours=4&wind_unit=mph` response should maintain its documented schema when upstream NOAA data are available. Record pass/fail/not-performed for every claimed check. Browser and live-weather results are separate from Linux CI.

Follow the current Homepage policy's fresh-status/diff/staging audit before commits. For runtime source regenerations follow the documented buildVersion convention; semantic appVersion changes occur at authorized FINISH. Documentation-only work changes neither version nor build counter. Never include local binaries, credentials, private counters, archives or tunnel configuration in the PR.

## NOAA nautical chart manager — current operating procedure

The standalone `cmd/nauticaltilemanager` plans NOAA WMS layers 0–7 at native zooms 12–15. A dry run performs no network download or directory writes. The opt-in `-disable-scamin` requests `HonorScamin=1` and writes v3 provenance; v2/default datasets are incompatible. `-workers` defaults to 4 (range 1–8). Downloads validate PNGs, enforce tile/byte caps and atomic writes, and resume only against compatible marked roots. Never run acquisition directly into the operational `cache/nautical_tiles` or remove it incidentally. For any future acquisition, use a **new** Git-ignored directory, dry-run and inspect inventory first; production replacement needs separate owner authorization.

For reference, the completed regional acquisition used bounds `-west -122.70 -south 37.65 -east -121.45 -north 38.35 -min-zoom 12 -max-zoom 15`, `-source noaa -disable-scamin -workers 4`, `-max-tiles 13000 -max-bytes 1073741824 -timeout 45s -retries 2`. The owner's successful acquisition produced 12,499 PNGs (z12=176, z13=630, z14=2,378, z15=9,315), 75,173,427 PNG bytes, then the owner installed the verified dataset as `cache/nautical_tiles`. This is **completed history**, not a pending acquisition or swap instruction. The previous 99 MB rollback and all named chart experiment directories were permanently removed after owner acceptance. Final cache root: `cache/marineplaces`, `cache/nautical_tiles`. No `*.bak` files were found. **There is no retained old-cache rollback.**

Owner Safari acceptance established visible depth soundings at zooms 13–15. Zoom 12 remains installed but has limited practical usefulness. A geographically aligned horizontal land-color boundary remains unresolved; do not infer its cause from tile seams or browser cache alone. Two isolated `-seam-study` four-tile versus single-512 NOAA WMS comparisons showed near-identical rendering at the sampled locations, not a conclusive boundary diagnosis. These temporary outputs were deleted; repeat diagnostics only into a fresh isolated directory with explicit owner approval. CI does not validate live NOAA, Mac Safari or Cloudflare Tunnel behavior. Do not restart `sailgo.sh`, alter production cache, tag or release without separate approval; merge follows FINISH.

## Pre-merge documentation and verification

Review all five repository Markdown documents and the current merged Homepage policy. Keep README user-facing, ARCHITECTURE implementation-focused, DEVELOPMENT procedural and CURRENT_WORK a single factual handoff. Verify GitHub CI against the **latest** PR head after documentation edits. Before FINISH, check PR base/head/reviews, Issue status and outstanding owner-local divergence. For authentication changes verify signed-out data denial, verified personal and Guest handoff, expired/revoked credentials, 401 vs 503, same-origin cookie writes, and separate personal/Guest preference storage; never copy tokens into diagnostics. The `./devbuild.sh` workflow above is for runtime changes; documentation-only edits require content/link/path review and GitHub CI, not a service restart.

## Tile diagnostics acceptance (Issue #32)

As verified admin open Map Overlays → Tile Diagnostics; default off, enable/disable repeatedly, change labels, boundaries, source and optional status/geometry independently. Confirm standard/Guest users cannot see or activate it and server recheck denies their requests. At zooms 4–7 over the Pacific, compare identical viewport with diagnostics off/on, all overlays off then radar and temperature separately. Pan, zoom, resize and compare Safari/Chrome; record current zoom/DPR, screenshot, adjacent requested XYZ and geometry, and whether the seam coincides with tile edge. Toggle boundaries off to inspect the hairline. Compare already loaded adjacent PNG edge pixels using ordinary cache-respecting requests; do not infer cause from labels alone. Note IEM labels now display explicit UTC composite time; retained levels at the same frame may be normal during zoom transitions. Prior v425 257px overlap failed and was reverted v426. No speculative fix, no provider or cache changes. Check NOAA diagnostics where chart coverage exists; existing normal UI, Save/Discard and guest/personal isolation unchanged. Node tests exercise tile identities, independent source and label/boundary filters, activation, disable cleanup and denied role recheck; Go tests verify server role boundary and admin-only rendered script in both report modes. Browser appearance, actual PNG edges and source cause require owner acceptance. Cosmetic OSM seams remain open and deferred. Radar temporal consistency (#54) and permanent Tile Diagnostics were developed together in [PR #55](https://github.com/richard-mauri/pittsburg-saildata/pull/55); see the next section. Independent OSM seam diagnosis is deferred.

## Saildrone coverage acceptance

The root tests exercise catalog discovery and partial failures using HTTP fixtures. In signed-in Safari, enable Saildrone Observations and compare the protected feed with the [PMEL science catalog](https://data.pmel.noaa.gov/pmel/erddap/tabledap/allDatasets.html). Skip table datasets with a known end time older than 72 hours. Check the latest observation time on the same service for remaining matching tables, including entries with no catalog end time, and count unique vehicles within 72 hours. Check the displayed vehicle and failure counts. Counts vary with upstream publication.

## Radar frame acceptance (Issue #54)

After a guarded candidate build and separately authorized launch, enable Weather Radar as admin or ordinary/Guest user. Below-map status must identify the displayed composite and age. As admin turn on Tile Diagnostics IEM identifiers, outlines optionally off: all visible radar labels must agree on UTC composite time, including zoom 6/7 and neighboring levels, native zoom cap, pan and resize. Observe across an actual five-minute frame rollover: no partial second timestamp or flash to mixed imagery; failed replacement retains prior timestamp with warning, and stale data are explicitly delayed or removed. Check rapid overlay disable/re-enable, independent Street labels and cloud status. Network should show only explicit `ridge::USCOMP-N0Q-YYYYMMDDHHMI` PNG requests to the stable IEM /c/ endpoint, plus same-origin protected `/api/map/radar-frame` metadata. No mutable latest alias, per-tile cache-busting, bulk prefetch or opaque WMS fallback. Compare adjacent IEM z6 6/9/23–24 and z7 7/19/47–48 with a matching source mosaic in ordinary browsing; original screenshot timestamps and bytes were unavailable to the remote agent. Go fixtures exercise archive link validation, UTC midnight, coalescing and expiration; Node fixtures exercise candidate invisibility, atomic promotion, failure, movement, rollback, cancellation and stale handling, not Safari compositing or live provider availability. Retain legitimate radar coverage gaps; compare to official NWS radar. Issue #32 cosmetic seam correction remains deferred.

## Public street tile proxy validation

Mock HTTPS/HTTP tests cover public versus protected routing, invalid methods/coordinates, headers and credential non-forwarding, PNG and response bounds, conditional requests and cache policy, timeouts, status translation and rate/concurrency limits. No live OSM requests in tests. The independent `SAILING_STREET_TILE_UPSTREAM` operator configuration is unset by default or exactly `https://tile.openstreetmap.org`; anything else fails closed. No changes to launcher, tunnel, NOAA cache or UI. No CORS authorization required for ordinary Leaflet image tiles; if a consumer needs canvas or fetch, review narrowly in its own scope.

After an authorized deployment, inspect a single interactive tile via HTTPS (not a bulk test): `curl -sS -D - -o /tmp/sailing-street-tile.png -H 'Referer: https://weather.themauris.org/' https://weather.themauris.org/api/maps/street/3/2/4.png`; check image/png, cache/validator headers and actual PNG, then conditionally request using observed ETag. Verify invalid coordinates return 400 and protected JSON/nautical routes still return 401 without credentials. Confirm the running version before attributing live results to a deployment. Launch/restart requires separate authorization.


### Production and interactive tile verification

Use normal interactive browsing, with caching enabled and no synthetic live bursts. Inspect Safari Web Inspector → Network for fresh failed PNG requests and capture HTTP status, X-Sailing-Street-Source, X-Sailing-Street-Result, X-Sailing-Street-Admission-Ms, Retry-After and CF-Cache-Status. A missing diagnostic header may indicate an older running binary, an intermediary response or stripping; a cache HIT may retain earlier origin headers. Local queue-full/queue-timeout/rate-wait-timeout, duplicate-inflight and upstream-429 are distinct failure paths; see ARCHITECTURE.md. Mock tests exercise 24 distinct tiles beyond the initial token allowance, queue capacity and expiration, cancellation, cache recheck and unchanged upstream limits. Admission plus upstream context is 11 seconds, with up to 4 seconds shared admission and 10 seconds upstream client cap. These bounds are not measured performance optima.

After merging and separately authorized owner launch, verify the actual binary version, local/public health and a normal single tile GET, content and validators; invalid coordinates must return 400 and protected API routes 401 without credentials. An edge cache HIT does not establish that the new origin binary served a request. Use an ordinarily viewed uncached tile if fresh-origin evidence is needed, with normal caching and no query parameters or bypass headers. Recheck ordinary GPS Map panning and zooming and existing authenticated SailingGo functionality. No private tokens, logs or data in reports. Consumer promotion is separately authorized and follows verification of the deployed provider.

## POI API verification

See [POI API](docs/POI_API.md) for owner opt-in in-process real-generation HTTP diagnostic after the normal `./devbuild.sh`. This is not service installation or launch. The normal `sailgo.sh` now exports the reviewed generation path, website digest and tracked marine asset path. Direct server startup without configuration defaults unavailable. Separate owner approval for running the normal launcher and actual dataset activation. No automatic data refresh.

The separately owner-approved disposable Mac listener acceptance command is documented in [POI API](docs/POI_API.md#operator-configuration-and-verification). It uses the isolated test listener and never the production launcher or tunnel. No production burst tests.

Website enrichment is already generated and reviewed by digest; do not rerun the extractor. Root CI checks launcher syntax and all three reviewed exports without executing it. For future separately authorized launches, check the POI status count (199940 combined), source attribution, and stable Cloudflare preview using normal browser requests; if data are absent, inspect generic startup diagnostics rather than regenerating datasets. See [POI API](docs/POI_API.md) for normal generation, optional website digest and marine asset environment settings. Use the same provider behavior for Cloudflare preview and production. Production and canonical project preview aliases work without routine preview configuration. No per-branch CORS variable is read. A project-wide emergency disable is optional and only for incident response; ordinary launcher unchanged. See POI_API.md for the fixed matcher, trust/lifecycle review, rollback, independent production and bounded canonical/denied-origin GET/OPTIONS checks. No restart or export for each new preview. The isolated GPS Map test harness remains optional and uses ordinary HTTP without credentials. Owner live HTTPS status and bounded marina query passed on 2026-11-28; repeat normal production checks after any separately authorized restart. Combined latency/peak RSS remain unmeasured; no bulk live tests. No activation/restart or tunnel changes without separate approval.
