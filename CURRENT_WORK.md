# CURRENT_WORK — SailingGo

## Active candidate

[Issue #60](https://github.com/richard-mauri/pittsburg-saildata/issues/60), [draft PR #61](https://github.com/richard-mauri/pittsburg-saildata/pull/61), branch `fix/issue-60`, base main `4cbcb4f20ee79da396fceb90446cf453dc5cc6a9` (1.20.1/v452). Owner reported the feed correction works; screenshot showed v453, not verified v454. Owner NEXT extends the same PR to shared clustering for Saildrone, ALERTCalifornia and Marine Places and consolidates units and the clustering checkbox into Settings. Candidate 1.20.1/v458 (v456 cluster clipping correction and v457 individual Saildrone popup theme feedback); expected MINOR at FINISH due to additive Settings/shared clustering.

PMEL science catalog discovery uses /pmel/erddap for catalog, schema and observations; 72-hour inclusive cutoff, four workers, deduplication, partial results, protected route and 15-minute cache unchanged. December 2 catalog yielded five recent unique vehicles. Prior v454 PR CI passed; not evidence for the current candidate.

Settings retains explicit Save/Discard and the legacy `alertcalifornia_mode` key; default clustered, all disables grouping globally. Shared grouping is separate per overlay; enabled marine categories can cluster together. Cluster member inspection retains original details. The v456 map-anchored popup clipped the long marina list and used default Leaflet styling; replace it with a shared native dialog outside the map, themed through shared CSS, with fixed heading/Close and viewport-bounded scrolling members. Build details on selection and reset scroll on each open. Individual Saildrone and Marine Places anchored popups now use shared scoped theme CSS for wrapper, tip, text, links and close; Saildrone metadata uses shared theme tokens in both inspection paths. Camera and unrelated marker popups unchanged. Viewport/count logic uses underlying observations; no provider refetch for grouping, no new dependencies or schema. Browser changes and tests in the report template, account client and regression scripts. Fixed the pre-existing settingsFromPage URL registry shadowing that prevented first-use settings initialization without a saved snapshot; regression covers new personal and Guest records. README, ARCHITECTURE, DEVELOPMENT and checkpoint updated; AGENTS reviewed unchanged. No preview-specific configuration, launcher, authentication, persistence, data or operational changes.

## Verification and next action

Review exact-head CI on PR #61; do not treat pending checks or prior success as a pass. Owner Mac divergence unknown. After passing checks, guarded checkout/build using DEVELOPMENT.md, then separate owner-authorized launch and Safari acceptance of both report modes, Settings and all three layers. No merge/restart without respective approval.

Separate open work: #32 street tile seams, #56 Safari sign-in, #59 POI coverage. Preserve PR #58 canonical POI rules, regional data and public-read boundaries; #54 closed.
