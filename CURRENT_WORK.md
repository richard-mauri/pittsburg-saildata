# CURRENT_WORK — SailingGo

## Source baseline prepared for integration

Owner authorized FINISH of [PR #61](https://github.com/richard-mauri/pittsburg-saildata/pull/61) / [Issue #60](https://github.com/richard-mauri/pittsburg-saildata/issues/60), branch `fix/issue-60`, integration parent `4cbcb4f20ee79da396fceb90446cf453dc5cc6a9` (1.20.1/v452). Intended integrated version **1.21.0/v459** (MINOR, backward-compatible shared marker display feature and Saildrone feed correction). Current merged Homepage policy 1.6.0. Actual merge, closure and final exact-head CI evidence belong in PR #61; this source checkpoint does not assert integration or deployment before observed.

The protected Saildrone feed discovers the NOAA PMEL science catalog and uses /pmel/erddap for metadata and observations; 72-hour inclusive observation cutoff, four workers, per-vehicle deduplication, partial successes, distinct catalog-error/empty status and 15-minute cache. The owner reported the corrected branch works; December 2 discovery yielded five recent vehicles. Settings consolidates existing wind/distance selectors and default-on shared clustering. Separate Saildrone, camera and Marine Places groups; enabled marine categories may share clusters. The legacy `alertcalifornia_mode` values and explicit Save/Discard remain compatible. First-use preference initialization fixed. Saildrone and Marine Places use a themed scrollable cluster dialog outside the map and shared scoped individual-popup CSS; existing camera region/summary retained. Preserve underlying observation counts, category selection, no regrouping fetch, and the existing auth/storage boundaries. Do not revert to clipped map-anchored cluster lists or white default individual popups.

## Verification and owner operations

Prior exact-head [Go CI 46949288657](https://github.com/richard-mauri/pittsburg-saildata/actions/runs/46949288657) passed on development head `9d6e43984de6f70ed67da0a36150915d54a60391` (v458). FINISH is explicit owner promotion authorization after iterative Safari feedback; a separate report of final v458 visual checks is not available. Final-head CI must pass before integration, with evidence recorded in PR #61. No preview-specific runtime configuration, provider origin changes beyond the approved PMEL science path, new dependencies, authentication/schema changes, launcher changes or data operations. README and DEVELOPMENT already describe current behavior and acceptance; AGENTS remains current, ARCHITECTURE version and this checkpoint reconciled.

Owner checkout `~/projects/sailing-go`: after verified integration, guard clean tree and local unpushed work, fetch, checkout main, fast-forward, confirm ancestry before deleting the integrated development branch. Build/test once with `./devbuild.sh` if preparing the merged binary; verify `./sailing-go -version` (1.21.0/v459). Preserve any local unmerged work and prior binary for rollback. Separate launch/restart approval required; verify normal production and Safari behavior per DEVELOPMENT.md. Actual local state, live build, and full final Safari acceptance are not independently observed. No release/tag or operational changes authorized.

## Outstanding independent work

#32 street tile seams, #56 Safari sign-in, #59 POI coverage. Preserve integrated PR #58 canonical POI rules, regional data and public-read boundaries. #54 closed.
