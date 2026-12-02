# CURRENT_WORK — SailingGo

## Saildrone observations

[Issue #60](https://github.com/richard-mauri/pittsburg-saildata/issues/60), branch `fix/issue-60`, base `main` at `4cbcb4f20ee79da396fceb90446cf453dc5cc6a9` (1.20.1/v452). NEXT authorizes implementation, draft PR and CI. Production returned 11 unknown dataset IDs out of 14. Replace the fixed list with public PMEL catalog discovery, select the latest recent observation per vehicle, preserve partial successes and distinguish source failure from a successful empty result. Individual markers and selection behavior are outside the fix.

December 2 catalog check found four titled Saildrone table datasets across 38 catalog rows. All three TPOS entries had null maxTime. The fourth, sd1092_coco2_2026, was absent from the old list. Determine eligibility from measured observation time. Preserve the protected route, units, popups, saved preferences, four concurrent upstream reads and 15-minute cache. Avoid inferring operational fleet counts from published data.

## Integration and other work

PR #58 merged at the base above. Preserve its canonical POI preview-origin rules, regional data and fixed public-read boundaries. Issue #54 is closed. Open separate work includes #32 (street tile seams), #56 (Safari sign-in) and #59 (POI source coverage). Operational constraints and previously verified datasets belong in ARCHITECTURE.md and DEVELOPMENT.md. The owner's local worktree, deployed build and new live Safari acceptance are unverified.

## Next action

Implement and test discovery, reconcile the five documents and record exact-head verification in the draft PR. Owner acceptance follows green CI. Keep the normal launcher, tunnel, private data and build counters untouched. Merge and restart require their respective owner approvals.
