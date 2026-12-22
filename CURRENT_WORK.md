# CURRENT_WORK — SailingGo

## [Issue #62](https://github.com/richard-mauri/pittsburg-saildata/issues/62) · GPS Map point conditions

NEXT authorized under Homepage policy 2.0.0. Branch [feature/issue-62](https://github.com/richard-mauri/pittsburg-saildata/tree/feature/issue-62) from main `8743d1e650c7fbdc027af59c1de3bde09462354c` (merged PR #61, 1.21.0/v459). [Draft PR #63](https://github.com/richard-mauri/pittsburg-saildata/pull/63) targets main. See PR for exact head and checks. No semantic increment until FINISH. Expected MINOR.

One public, read-only GET for an explicitly selected point. Share the POI access policy. Resolve observed wind and predicted tidal current independently. The protected compact report can stop on wind failure and reports a future event speed. Use station routines and time-specific NOAA predictions instead. No GPS Map implementation, overlays, changes to protected reports, launcher, datasets or live operations.

## Progress and verification

Development build 1.21.0/v460 implements the endpoint, independent station lookups, shared public policy, bounded caches and fixture tests. README, architecture, development checks and [API contract](docs/CONDITIONS_API.md) updated. The first runtime CI run failed because activity_test.go pinned the previous build. The assertion now expects v460 and still checks semantic 1.21.0. Check the PR for current CI and review status. Next verify the owner checkout and candidate behavior before FINISH. GitHub is authoritative here. The scratch environment cannot inspect the owner Mac checkout or run the Go toolchain. Check local status, untracked files and unpushed work before switching. Mac build and live acceptance remain open. No direct launch or restart authorized. FINISH required for promotion.

## Preserved work

Keep the shared marker clustering and Saildrone coverage changes from PR #61, canonical POI production and preview behavior, regional data, and account boundaries. Previous final Safari acceptance and installed version unverified. Independent issues #32 street seams, #56 Safari sign-in and #59 POI coverage remain open. Historical closed #51 branch has no unique commits. Leave it untouched.
