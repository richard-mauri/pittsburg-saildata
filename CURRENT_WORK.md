# CURRENT_WORK — SailingGo

## Saildrone observations

[Issue #60](https://github.com/richard-mauri/pittsburg-saildata/issues/60), [draft PR #61](https://github.com/richard-mauri/pittsburg-saildata/pull/61), branch `fix/issue-60`, base `main` at `4cbcb4f20ee79da396fceb90446cf453dc5cc6a9` (1.20.1/v452). NEXT authorizes implementation, draft PR and CI. Production returned 11 unknown dataset IDs out of 14. Replace the fixed list with public PMEL catalog discovery, select the latest recent observation per vehicle, preserve partial successes and distinguish source failure from a successful empty result. Individual markers and selection behavior are outside the fix.

All three requests (catalog, schema and observations) must use /pmel/erddap. The generic service missed Gulf and Pacific deployments despite zero errors in the owner’s three-vehicle feed. Preserve the protected route, units, individual markers, four concurrent dataset reads and 15-minute cache.

## Integration and other work

PR #58 merged at the base above. Preserve its canonical POI preview-origin rules, regional data and fixed public-read boundaries. Issue #54 is closed. Open separate work includes #32 (street tile seams), #56 (Safari sign-in) and #59 (POI source coverage). Operational constraints and previously verified datasets belong in ARCHITECTURE.md and DEVELOPMENT.md. The owner's local worktree, deployed build and new live Safari acceptance are unverified.

## Candidate and verification

Candidate 1.20.1/v454. On December 2 the science catalog contained 557 datasets, including 139 matching tables. 134 had an end time older than 72 hours. The five remaining tables had null end times. All five returned recent observations: SD1057 in the Gulf of Mexico and SD1033, SD1077, SD1080 and SD1090 in the Pacific. An absent or unreadable end time always triggers observation lookup. Fixtures verify the service path on all requests, archive pruning, the inclusive cutoff, duplicate deployments, partial failure and successful empty coverage. README, ARCHITECTURE, DEVELOPMENT and this checkpoint reflect the corrected source. AGENTS remains current.

Exact-head CI status is recorded on draft PR #61. Owner to check local divergence, run the documented development build and verify Safari against current upstream data after separately authorized launch. Merge and restart require their respective owner approvals.
