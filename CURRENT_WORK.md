# CURRENT_WORK — SailingGo

## Point conditions · 1.22.0/v461

Owner authorized FINISH under Homepage policy 2.0.0 for [Issue #62](https://github.com/richard-mauri/pittsburg-saildata/issues/62) and [PR #63](https://github.com/richard-mauri/pittsburg-saildata/pull/63). Integration branch `main`, parent `8743d1e650c7fbdc027af59c1de3bde09462354c` (1.21.0/v459), source `feature/issue-62`. The new read-only API is a backward-compatible MINOR increment. See PR #63 for the exact final head, CI, integration and cleanup evidence.

[GET /api/conditions](docs/CONDITIONS_API.md) returns observed wind and predicted tidal current for one selected point. Independent selection preserves partial results. The protected compact report can skip currents on wind failure and report a future maximum, so the handler instead uses station observations and time-specific NOAA samples. It reuses the public POI access policy with independent limits and bounded caches. No change to the protected report, GPS Map UI, launcher, datasets or tunnel.

## Verification and handoff

The initial runtime CI exposed an outdated build assertion. The assertion now matches 1.22.0/v461. [Development CI](https://github.com/richard-mauri/pittsburg-saildata/actions/runs/51073750526) passed at `64ae2339a9fa4e85d9612c7f72c56810d313280b`. Final version changes require their own CI before merge.

On December 22 the owner reported PSBC1 wind and SFB1327 current. Public HTTPS checks returned both stations for the Antioch point. Production and canonical preview Origin headers received GET 200 and OPTIONS 204. Untrusted Origin returned 403, anonymous JSON report 401, POI status 200 and available. These checks did not establish the installed build or Safari behavior.

After integration, check the Mac checkout for divergence, preserve untracked work including any local startOpenCode.sh, fast-forward main and use ./devbuild.sh once per [DEVELOPMENT](DEVELOPMENT.md). Confirm 1.22.0/v461 with ./sailing-go -version. Mac status and installed revision remain unverified. Launch or restart requires separate authorization. The GPS Map consumer and browser acceptance are separate work.

## Independent work

Preserve shared marker clustering, Saildrone coverage, canonical POI origins and account boundaries. #32 street seams, #56 Safari sign-in and #59 POI coverage remain independent. Leave the historical #51 branch untouched.
