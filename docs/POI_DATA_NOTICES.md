# Data attribution — Overture Places 2026-11-18.0
Reviewed terrestrial dataset. Owner verified live combined POI status and bbox responses on 2026-11-28; full attribution text delivery not independently verified. Overture Maps Foundation, Places release 2026-11-18.0. Source attribution reviewed 2026-11-27: https://docs.overturemaps.org/attribution/ (Places section), https://docs.overturemaps.org/guides/places/ (November 2026).
Overture lists CDLA Permissive 2.0 for Meta, Microsoft, PinMeTo, Krick, RenderSEO, DAC, BrightQuery, Birdeye, Uberall and OpenTravel Alliance; Foursquare Apache 2.0; AllThePlaces CC0 1.0. Preserve full source license/notice texts. Aggregate actual dataset-license combinations from the reader must be reviewed; license membership counts overlap, and this is not legal clearance. Overture and Overture-signals source metadata may describe derived fields. Do not treat data as exempt results.
Foursquare copyright 2024 Foursquare Labs, Inc. All rights reserved (Overture attribution); Overture states transformed to Overture schema, changed 2026-03-18. Foursquare current NOTICE source https://opensource.foursquare.com/places-notice-txt/ (accessed 2026-11-27; current publisher notice copyright 2026). Preserve full publisher NOTICE in `poi-licenses/Foursquare-NOTICE.txt`. Apache copy accompanies it. Other copies in poi-licenses are SPDX license-list-data v3.27.0 text files, verified against published identifiers, source links below. No claim of Foursquare endorsement.
Modification notice: SailingGo's local generation filters to California using 2026 TIGER/Line state legal boundary, rejects unqualified/confidence <0.5/closed points, maps categories, retains source coordinates/identity, creates waypoint names/notes and builds an index. No verified access/hours or navigational suitability. Census boundary reference https://www.census.gov/geographies/mapping-files/time-series/geo/tiger-line-file.html. Boundary used for filtering, not redistributed as geometry.
Full texts: [CDLA Permissive 2.0](poi-licenses/CDLA-Permissive-2.0.txt) (https://cdla.dev/permissive-2-0/), [Apache 2.0](poi-licenses/Apache-2.0.txt) (https://www.apache.org/licenses/LICENSE-2.0), [CC0 1.0](poi-licenses/CC0-1.0.txt) (https://creativecommons.org/publicdomain/zero/1.0/legalcode), [Foursquare NOTICE](poi-licenses/Foursquare-NOTICE.txt). The API embeds full texts and notices; see below.


## Verified generation source-license inventory (owner report 2026-11-27)

| Source | License | Record memberships |
|---|---|---:|
| AllThePlaces | CC0-1.0 | 5341 |
| Birdeye | CDLA-Permissive-2.0 | 5 |
| BrightQuery | CDLA-Permissive-2.0 | 33256 |
| DAC | CDLA-Permissive-2.0 | 3489 |
| Foursquare | Apache-2.0 | 20789 |
| Microsoft | CDLA-Permissive-2.0 | 14308 |
| OpenTravel | CDLA-Permissive-2.0 | 91 |
| Overture | CDLA-Permissive-2.0 | 199475 |
| Overture-signals | CDLA-Permissive-2.0 | 168038 |
| PinMeTo | CDLA-Permissive-2.0 | 1 |
| RenderSEO | CDLA-Permissive-2.0 | 8 |
| Uberall | CDLA-Permissive-2.0 | 1303 |
| meta | CDLA-Permissive-2.0 | 121863 |

All 13 combinations reconciled to manifest totals (199475 CDLA, 20789 Apache, 5341 CC0; overlapping). The 11 named external sources agree with official November Places guide and attribution table reviewed 2026-11-27. Overture and Overture-signals have CDLA metadata in the actual dataset; the Places guide and https://docs.overturemaps.org/blog/2026/04/15/release-notes/ describe Overture's confidence-signal processing, but the latter label is not separately itemized in the attribution table. Preserve it as reported; no unsupported separate license assertion. No unknown license observed. This supports terrestrial attribution, not a legal opinion or publication approval. Overture release notes https://docs.overturemaps.org/blog/2025/09/24/release-notes/ explicitly require a change date for Foursquare data. SailingGo modification date: 2026-11-27 (local generation built on that date; source observation timestamp is 2026-11-18). Preserve this and both publisher/Overture copyright notices. The API exposes full texts and prominent modification notice; verify live delivery before public installation. Overture upstream has monthly releases and publicly hosted releases ordinarily retained for 60 days; future refresh design must account for changes/removals. Marine attribution is separate.

The merged terrestrial provider embeds the complete license/NOTICE texts and public modification attribution at exact GET `/api/poi/attribution`. Owner confirmed live status/bbox delivery; verify full attribution endpoint in normal operational checks. Reviewed generation hashes and source counts are pinned; refreshed data requires a new review.


## Regional marine layer (asset 14)

Existing regional factual waypoint adapter uses 408 DBW, 56 OSM and one owner override; no new retrieval. DBW Conditions of Use https://dbw.parks.ca.gov/ConditionsOfUse expressly restrict automated acquisition and copying/republishing site content outside fair use, including personal website use. Applicability to the already curated factual records is not established. Existing anonymous delivery is observed; dataset-specific confirmation from DBW remains the least disruptive way to resolve uncertainty. Do not infer permission from this observation. OSM https://www.openstreetmap.org/copyright requires credit and applicable ODbL derivative/share-alike obligations; the direct license https://opendatacommons.org/licenses/odbl/1-0/ is included in source metadata and attribution. Preserve separate provenance and existing asset; confirm any applicable derivative-data obligations. Noncommercial use and existing public GitHub tracking do not establish clearance. No preview-specific licensing architecture; source implementation and operational approval are distinct. Owner authorized GPS Map publication; this is not source-rights clearance.
