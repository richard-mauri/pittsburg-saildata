# CURRENT_WORK — SailingGo

## Saildrone observations

[Issue #60](https://github.com/richard-mauri/pittsburg-saildata/issues/60), [draft PR #61](https://github.com/richard-mauri/pittsburg-saildata/pull/61), branch `fix/issue-60`, base `main` at `4cbcb4f20ee79da396fceb90446cf453dc5cc6a9` (1.20.1/v452). NEXT authorizes implementation, draft PR and CI. Production returned 11 unknown dataset IDs out of 14. Replace the fixed list with public PMEL catalog discovery, select the latest recent observation per vehicle, preserve partial successes and distinguish source failure from a successful empty result. Individual markers and selection behavior are outside the fix.

December 2 catalog check found four titled Saildrone table datasets across 38 catalog rows. All three TPOS entries had null maxTime. The fourth, sd1092_coco2_2026, was absent from the old list. Determine eligibility from measured observation time. Preserve the protected route, units, popups, saved preferences, four concurrent upstream reads and 15-minute cache. Avoid inferring operational fleet counts from published data.

## Integration and other work

PR #58 merged at the base above. Preserve its canonical POI preview-origin rules, regional data and fixed public-read boundaries. Issue #54 is closed. Open separate work includes #32 (street tile seams), #56 (Safari sign-in) and #59 (POI source coverage). Operational constraints and previously verified datasets belong in ARCHITECTURE.md and DEVELOPMENT.md. The owner's local worktree, deployed build and new live Safari acceptance are unverified.

## Candidate and verification

Candidate 1.20.1/v453. The Go feed discovers table datasets and returns the latest observation per vehicle within 72 hours. The status distinguishes catalog failure, successful empty coverage and per-dataset errors. The catalog and individual latest-position queries on December 2 identified SD1033, SD1080 and SD1090 within the window. SD1092 last reported November 24. The current expected count is three. Fixtures cover discovery, duplicates, the cutoff, partial failure and empty/error catalogs. README, ARCHITECTURE and DEVELOPMENT describe behavior, data contract and acceptance. AGENTS reviewed and current.

Exact-head CI status is recorded on draft PR #61. Owner to check local divergence, run the documented development build and verify Safari against current upstream data after separately authorized launch. Merge and restart require their respective owner approvals.
