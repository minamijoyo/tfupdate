# Implementation Plan: min-release-age

This document is a self-contained implementation plan. The implementer is NOT
expected to have access to the planning conversation. All background,
investigation results, and design decisions are recorded here.

Follow the repository rules in CLAUDE.md: all code, comments, tests, and docs
in English; TDD (write tests first); table-driven tests; run `make check`
(lint + test) before finishing.

## 1. Background and Goal

Add a feature equivalent to npm/pnpm's `minimumReleaseAge` to tfupdate. By
enforcing a waiting period after a version is released before it becomes
eligible as the "latest" version, we mitigate supply chain attacks where
malware is injected into a new release of a dependency (the ecosystem usually
detects and yanks such releases within days).

Reference: OpenTofu is considering the same feature. The OpenTofu Registry
added a `discovered` timestamp field to its API for this purpose
(https://github.com/opentofu/registry/pull/4113). Upstream status as of
2026-12-25:

- Modules: https://github.com/opentofu/opentofu/issues/3990 is open
  (accepted, needs-rfc). A module RFC PR (opentofu/opentofu#4444) was closed
  without being merged.
- Providers: https://github.com/opentofu/opentofu/issues/4950 was opened
  after the HashiCorp CI incident (HCSEC-2026-64, December 2026). The
  maintainers' draft idea is a `cooldown_period = "7d"` setting based on the
  registry `discovered` timestamp.

Nothing is released in OpenTofu yet. Our `7d` format and the use of
`discovered` are consistent with that direction.

### User-visible behavior

```
# Do not treat versions released within the last 7 days as the latest:
tfupdate release latest --source-type=github hashicorp/terraform-provider-aws --min-release-age=7d

# Also on release list (for debugging):
tfupdate release list --source-type=tfregistryProvider hashicorp/aws --min-release-age=7d

# Also on updater commands, applied only when the version is omitted (latest):
tfupdate terraform --min-release-age=7d ./
tfupdate opentofu --min-release-age=7d ./
tfupdate provider aws --min-release-age=7d ./

# Environment variable (flag takes precedence):
export TFUPDATE_MIN_RELEASE_AGE=7d
```

## 2. Agreed Specification

These decisions were made with the repository owner. Do not re-litigate them.

1. Add a `--min-release-age` flag to these 5 commands:
   `release latest`, `release list`, `terraform`, `opentofu`, `provider`.
   - Do NOT add it to `module` (the module command does not support latest
     resolution today; it requires an explicit version, see
     `command/module.go`). Do NOT add it to `lock` (it only updates hashes
     for versions already selected in configurations).
2. The value can also be set via the environment variable
   `TFUPDATE_MIN_RELEASE_AGE`. Precedence: command line flag > env var.
3. Value format: days like `7d` (integer + `d` suffix), plus any Go
   `time.ParseDuration` string (`72h`, `30m`, `1h30m`, ...). Empty means
   disabled (0). Negative values are an error.
4. Filtering semantics: a version is excluded from latest/list candidates
   when `now - releasedAt < minReleaseAge`.
5. Fail-safe policy: if the release date of a particular version cannot be
   determined (e.g. GitHub draft release, registry data gap), EXCLUDE that
   version from candidates and continue. Do not fail the whole command for a
   per-version data gap. However, if a whole data source fundamentally cannot
   provide dates (see 4.3), return a clear error instead of silently
   returning nothing.
6. When an explicit version is given to terraform/opentofu/provider commands,
   the waiting period is ignored. This falls out naturally because latest
   resolution is skipped (the `v == "latest"` branch), but it must be
   documented in help text and README (rationale: users must be able to apply
   security patches immediately by pinning a version).
7. When `--min-release-age` is not set (and env var is empty), behavior must
   be 100% identical to today, including the number of HTTP requests
   (no extra API calls).

## 3. Investigation Results: Release Date Availability per Source

All findings below were first verified against the live APIs on 2026-07-06
and re-verified on 2026-12-25 (GitHub, both registries). The codebase was also
re-checked on 2026-12-25: nothing relevant to this plan changed since July.

### 3.1 github

`GET /repos/{owner}/{repo}/releases` (already used via
`go-github` `Repositories.ListReleases`) returns `published_at` per release.
The `github.RepositoryRelease` struct already has
`PublishedAt *Timestamp` and `CreatedAt *Timestamp` fields (go-github v28).

- Use `published_at`. It is set server-side when the release is published and
  CANNOT be backdated by an attacker (re-publishing a draft only moves it
  forward). Do NOT use `created_at`: for GitHub releases it reflects the
  commit date, which is attacker-controlled (git commit dates are arbitrary).
- Draft releases have `published_at == nil` -> map to unknown date (excluded
  when filtering is active).
- No extra API call needed.

### 3.2 gitlab

`GET /projects/{id}/releases` (already used via `xanzy/go-gitlab`
`Releases.ListReleases`) returns `created_at` per release.

- Use `created_at`. It is set server-side. Do NOT use `released_at`: the
  GitLab API allows the publisher to set `released_at` to an arbitrary past
  date ("historical releases"), which would let an attacker bypass the
  waiting period entirely.
- Re-verified live on 2026-12-25 (gitlab-org/gitlab-runner and a private
  test project): `created_at` is present on every release, and it equals
  `released_at` (within a few milliseconds) for ordinary releases.
- Known limitation (accepted): "upcoming" releases (`released_at` in the
  future, `upcoming_release: true`) are not distinguished, because the
  pinned client has no such fields. They are treated like any other release
  based on `created_at`.
- Note: the pinned dependency `xanzy/go-gitlab v0.20.1` has only
  `CreatedAt *time.Time` in its `Release` struct (no `ReleasedAt` field), so
  `created_at` is also the only option implementation-wise. Do not upgrade
  the dependency for this feature.
- No extra API call needed.

### 3.3 tfregistryProvider

Behavior differs between the two public registries (both accessed through the
same client, `tfregistry` package; the base URL is switched via
`TFREGISTRY_BASE_URL`).

**OpenTofu Registry (registry.opentofu.org)**: the v1 response now includes a
`discovered` field per version (added by opentofu/registry PR #4113).
Verified live:

```
GET https://registry.opentofu.org/v1/providers/hashicorp/null/versions
{"versions": [{"version": "3.3.0", "discovered": "2026-05-13T09:26:44.792889269Z",
  "protocols": [...], "platforms": [...]}, ...]}
```

- `discovered` = when the registry first indexed the version. Server-side,
  not spoofable by the publisher. Semantically exactly what we want.
- Caveat: versions that existed before the field was deployed (~2026-04-21)
  are backfilled with `2026-04-21T00:00:00Z`. This errs on the safe side
  (they look newer than they are) and only affects old versions.
- No extra API call needed (dates come with the existing v1 call).

**Terraform Registry (registry.terraform.io)**: the v1 versions response has
NO timestamps. However, the v2 API provides `published-at` for all versions
in a single request. Verified live:

```
GET https://registry.terraform.io/v2/providers/{namespace}/{type}?include=provider-versions
```

Response is JSON:API format:

```json
{
  "data": { "type": "providers", "id": "391", "attributes": {...},
            "relationships": {"provider-versions": {"data": [...]}} },
  "included": [
    { "type": "provider-versions", "id": "2534",
      "attributes": { "version": "3.2.3", "published-at": "2024-09-11T14:05:56Z", ... } },
    ...
  ]
}
```

- Parse only the `included` array: entries with `"type": "provider-versions"`,
  reading `attributes.version` and `attributes["published-at"]`.
- This v2 API is NOT part of the documented provider registry protocol; it is
  a HashiCorp-registry-specific API used by the registry web UI. It is stable
  in practice. The OpenTofu registry returns 404 for it (that is fine; the
  OpenTofu path uses `discovered` and never needs v2).
- Verified that `included` contains ALL versions in one response with no
  pagination links (18/18 for hashicorp/null as of 2026-12-25; hashicorp/aws
  lists 518 versions). Confirm the large case again in the smoke tests (8).
- Only 1 extra API call, and only when min-release-age is active and dates
  were not already available from v1.

### 3.4 tfregistryModule

**OpenTofu Registry**: the v1 versions response includes `discovered` per
version, same as providers. Verified live:

```
GET https://registry.opentofu.org/v1/modules/terraform-aws-modules/vpc/aws/versions
{"modules": [{"versions": [{"version": "6.6.1", "discovered": "2026-04-21T00:00:00Z"}, ...]}]}
```

Same backfill caveat as 3.3. No extra API call needed.

**Terraform Registry**: the v1 versions list has NO timestamps. However, the
v2 API provides `published-at` for all versions in a single request, in the
same way as providers. Verified live on 2026-12-25:

```
GET https://registry.terraform.io/v2/modules/{namespace}/{name}/{provider}?include=module-versions
```

Response is JSON:API format:

```json
{
  "data": { "type": "modules", "id": "23", "attributes": {...},
            "relationships": {"module-versions": {"data": [...]}} },
  "included": [
    { "type": "module-versions", "id": "308680",
      "attributes": { "version": "5.8.1",
                      "created-at": "2024-04-26T15:21:06Z",
                      "published-at": "2025-06-19T11:07:38Z",
                      "updated-at": "2025-06-19T11:07:38Z", ... } },
    ...
  ]
}
```

- Parse only the `included` array: entries with `"type": "module-versions"`,
  reading `attributes.version` and `attributes["published-at"]`.
- `included` contains all versions in one response with no pagination links
  (about 247 for terraform-aws-modules/vpc/aws). Only 1 extra API call.
- Use `published-at`, NOT `created-at`. It is not confirmed that `created-at`
  is set server-side, and `published-at` is never earlier than `created-at`,
  so it is the conservative choice.
- Caveat (document it, do not "fix" it): `published-at` appears to be the
  registry (re-)ingestion time, which can be much later than the actual
  release (observed: vpc 5.8.1, released 2024-04, `published-at`
  2025-06-19). The error direction is "looks newer than reality", which is
  conservative/safe for a waiting period.
- Like the provider v2 API, this is an undocumented HashiCorp-registry-specific
  API. The OpenTofu registry does not implement the v2 API (404), but the
  OpenTofu path never needs it (dates come from `discovered`).
- Rejected alternative: the documented per-version detail endpoint
  `GET /v1/modules/{namespace}/{name}/{provider}/{version}` also has
  `published_at` (same value), but it needs one request per version and each
  response is very large (about 528KB for vpc 5.8.1).

### 3.5 Summary table

| source-type | Registry | Date source | Extra requests when filtering |
|---|---|---|---|
| github | - | `published_at` from existing list call | 0 |
| gitlab | - | `created_at` from existing list call | 0 |
| tfregistryProvider | OpenTofu | `discovered` from existing v1 call | 0 |
| tfregistryProvider | Terraform | v2 API `published-at` | 1 |
| tfregistryModule | OpenTofu | `discovered` from existing v1 call | 0 |
| tfregistryModule | Terraform | v2 API `published-at` | 1 |

## 4. Design

### 4.1 release package: interface change

Current interface (release/release.go):

```go
type Release interface {
    ListReleases(ctx context.Context) ([]string, error)
}
```

Change it to return version+date pairs. All implementations are inside this
repository, so a breaking change is acceptable:

```go
// ReleaseInfo holds a version string and its release timestamp.
type ReleaseInfo struct {
    // Version is a raw version string as returned by the data source
    // (v prefix already stripped for tag-based sources).
    Version string

    // ReleasedAt is the timestamp when the version was released.
    // It is nil if the data source does not provide it in the list response.
    ReleasedAt *time.Time
}

// Release is an interface which provides version information of a module or provider.
type Release interface {
    // ListReleases returns a list of unsorted all releases including pre-release.
    ListReleases(ctx context.Context) ([]ReleaseInfo, error)
}
```

Add an optional capability interface for sources that cannot always return
dates in the list response and need an extra request to resolve them (only
`TFRegistryModuleRelease` and `TFRegistryProviderRelease` implement it; both
fetch the v2 API once on the first call and answer from a cache afterwards):

```go
// ReleaseDateResolver is an optional interface for a Release implementation
// which cannot return release dates in ListReleases and needs to resolve
// them on demand.
type ReleaseDateResolver interface {
    // ResolveReleaseDate returns the release date of a given version.
    // It returns (nil, nil) if the date is unknown for this version
    // (a data gap); the caller then treats the version as not yet eligible.
    ResolveReleaseDate(ctx context.Context, version string) (*time.Time, error)
}
```

Error semantics for the resolver:
- Network/HTTP-level failures: return an error (propagated, command fails).
- Per-version data gap (e.g. the version is missing from the v2 response, or
  its `published-at` is missing): return (nil, nil) -> the version is
  excluded by the fail-safe policy.
- Whole-source unsupported (e.g. v2 API 404 on an unknown registry): return
  a descriptive error such as:
  `the registry does not provide release dates, so --min-release-age is not supported for this registry`.

### 4.2 release package: List/Latest signatures and filtering

Update the exported functions (all callers are in `command/`):

```go
func Latest(ctx context.Context, r Release, minReleaseAge time.Duration, now time.Time) (string, error)

func List(ctx context.Context, r Release, maxLength int, preRelease bool, minReleaseAge time.Duration, now time.Time) ([]string, error)
```

- `now` is injected by the caller (`time.Now()` in commands) for testability.
- `Latest` keeps delegating to `List` with maxLength=1, preRelease=false.
- `minReleaseAge == 0` disables filtering entirely (identical behavior and
  request count to today).

Add a duration parser in the release package:

```go
// ParseMinReleaseAge parses a minimum release age string.
// It accepts a day format like "7d" in addition to the Go duration
// format like "72h" or "30m". An empty string is parsed as 0.
func ParseMinReleaseAge(s string) (time.Duration, error)
```

Rules: `"" -> 0`; `^([0-9]+)d$` -> N * 24h; otherwise `time.ParseDuration`;
negative results or other parse failures -> error.

### 4.3 Filtering algorithm in List()

The existing pipeline is: parse to `go-version` -> sort ascending -> drop
pre-releases (unless preRelease) -> return the last maxLength entries as
normalized strings (`v.String()`).

New pipeline (keep output format identical):

1. `infos := r.ListReleases(ctx)`.
2. Build candidates: parse each `ReleaseInfo.Version` with
   `version.NewVersion`; skip unparsable ones (same as today). Keep a struct
   per candidate: `{raw string, v *version.Version, releasedAt *time.Time}`.
   The RAW string must be preserved because `ResolveReleaseDate` must be
   called with the exact version string of the data source, not the
   normalized `v.String()` (e.g. "1.2" normalizes to "1.2.0" and would break
   registry URL paths).
3. Sort ascending by `v`, keeping the paired data together. The existing
   `sort.Sort(version.Collection(...))` works only on bare versions, so use
   `slices.SortStableFunc` on the candidate structs with `v.Compare`
   (go.mod is on Go 1.25, so `slices` and the built-in `min` are available).
4. Drop pre-releases unless `preRelease` (existing logic).
5. If `minReleaseAge > 0`, compute `cutoff := now.Add(-minReleaseAge)` and
   walk candidates from NEWEST to OLDEST, collecting versions that pass,
   stopping once `maxLength` have been collected:
   - date := candidate.releasedAt
   - if date == nil and r implements ReleaseDateResolver:
     date, err = resolver.ResolveReleaseDate(ctx, raw); propagate err.
   - if date == nil -> exclude (fail-safe).
   - if date.After(cutoff) -> exclude (too new).
   - else -> collect.
   Then reverse the collected list back to ascending order and return
   normalized strings (`v.String()`), preserving today's output convention
   (ascending, newest last; `Latest` picks the single element).
   Note: do NOT assume dates are monotonic with semver order (backport
   releases exist, e.g. 1.5.7 published after 2.0.0), which is why every
   candidate in the walk is checked individually.
6. If `minReleaseAge == 0`, keep the existing "last maxLength" slicing
   untouched.

The resolver is called only when filtering is active and a date is missing
from the list response, so the extra v2 request never happens for sources
that already return dates (GitHub, GitLab, OpenTofu Registry).

Also update `Latest`'s "no releases found" error path: it now also triggers
when all versions were filtered out by age. Improve the message when
filtering is active, e.g. `no releases found (minimum release age: 168h0m0s)`,
so users understand why nothing matched.

### 4.4 Source implementations

**release/github.go** (`GitHubRelease.ListReleases`):
map each `*github.RepositoryRelease` to
`ReleaseInfo{Version: tagNameToVersion(*r.TagName), ReleasedAt: <r.PublishedAt.Time or nil>}`.
`PublishedAt` is a `*github.Timestamp`; convert with `&r.PublishedAt.Time`
guarded by nil check. Draft releases (nil PublishedAt) yield nil.

**release/gitlab.go** (`GitLabRelease.ListReleases`):
map `CreatedAt *time.Time` directly to `ReleasedAt`.

**release/tfregistry.go** (`TFRegistryProviderRelease`):
- `ListReleases`: map `ProviderVersion.Discovered` (new field, see 4.5) to
  `ReleasedAt` (nil when absent -> Terraform Registry).
- Implement `ReleaseDateResolver`:
  - On first call, fetch the v2 API once via the new
    `ListProviderVersionsV2` client method (see 4.5), build a
    `map[string]time.Time` keyed by the raw version string, and cache it on
    the struct. Subsequent calls answer from the cache.
  - If the v2 request returns 404, return the "not supported for this
    registry" error described in 4.1 (this only happens on registries that
    have neither `discovered` nor the v2 API).
  - Versions missing from the map -> (nil, nil).

**release/tfregistry.go** (`TFRegistryModuleRelease`):
- `ListReleases`: map `ModuleVersion.Discovered` (new field) to `ReleasedAt`.
- Implement `ReleaseDateResolver` in the same way as the provider:
  - On first call, fetch the v2 API once via the new `ListModuleVersionsV2`
    client method (see 4.5), build a `map[string]time.Time` keyed by the raw
    version string, and cache it on the struct.
  - v2 request returns 404 -> the "not supported for this registry" error.
  - Versions missing from the map -> (nil, nil).

The two resolvers are nearly identical; share a small helper for the
fetch-once cache if it reads naturally, but do not over-abstract.

Implementation note: if at least one version in the v1 list response has
`discovered`, a version without it is treated as a per-version data gap
((nil, nil), no v2 request), instead of failing with the "not supported"
error from a v2 404. This follows the fail-safe policy in 2.5.

Feature detection instead of base-URL sniffing: whether `discovered` is
present in the v1 response decides the path automatically. Never compare
`BaseURL` against hard-coded hostnames.

### 4.5 tfregistry package: API additions

**Add `Discovered` fields** (both registries share response types; Terraform
Registry simply omits the field and JSON decoding leaves it nil):

```go
// in provider_versions.go
type ProviderVersion struct {
    Version   string             `json:"version"`
    Protocols []string           `json:"protocols,omitempty"`
    Platforms []ProviderPlatform `json:"platforms,omitempty"`
    // Discovered is the timestamp when the registry first indexed this
    // version. This field is returned only by the OpenTofu Registry.
    Discovered *time.Time `json:"discovered,omitempty"`
}

// in module_versions.go
type ModuleVersion struct {
    Version string `json:"version"`
    // Discovered is the timestamp when the registry first indexed this
    // version. This field is returned only by the OpenTofu Registry.
    Discovered *time.Time `json:"discovered,omitempty"`
}
```

Timestamps like `2026-05-13T09:26:44.792889269Z` parse with the default
`time.Time` JSON unmarshaling (RFC3339Nano); no custom unmarshaler needed.

**New client method: ListProviderVersionsV2** (new file
`tfregistry/provider_versions_v2.go`, plus a new `ProviderV2API` interface
added to the `API` interface in client.go):

```go
const providerV2Service = "/v2/providers/"

// ListProviderVersionsV2Request: Namespace, Type (both required).
// GET /v2/providers/{namespace}/{type}?include=provider-versions

// Response types (JSON:API). Only what we need:
type listProviderVersionsV2RawResponse struct {
    Included []providerVersionsV2Included `json:"included"`
}
type providerVersionsV2Included struct {
    Type       string                       `json:"type"`
    Attributes providerVersionsV2Attributes `json:"attributes"`
}
type providerVersionsV2Attributes struct {
    Version     string     `json:"version"`
    PublishedAt *time.Time `json:"published-at"`
}
```

Expose a clean response type (e.g.
`ListProviderVersionsV2Response{Versions []ProviderVersionV2}` with
`ProviderVersionV2{Version string; PublishedAt *time.Time}`), filtering
`included` entries to `Type == "provider-versions"`. Follow the request
building / status check / decode pattern of the existing methods. Note the
query string: `newRequest` currently only joins paths; set
`req.URL.RawQuery = "include=provider-versions"` after building, or extend
the helper. Return a sentinel error the caller can distinguish when
StatusCode == 404: a single `ErrV2NotSupported` shared with
`ListModuleVersionsV2` below.

Document in comments that this is an undocumented HashiCorp registry API not
part of the provider registry protocol, and that OpenTofu Registry does not
implement it.

**New client method: ListModuleVersionsV2** (new file
`tfregistry/module_versions_v2.go`, plus a new `ModuleV2API` interface added
to the `API` interface in client.go). Mirror `ListProviderVersionsV2`:

```go
const moduleV2Service = "/v2/modules/"

// ListModuleVersionsV2Request: Namespace, Name, Provider (all required).
// GET /v2/modules/{namespace}/{name}/{provider}?include=module-versions
```

Filter `included` entries to `Type == "module-versions"` and expose
`ListModuleVersionsV2Response{Versions []ModuleVersionV2}` with
`ModuleVersionV2{Version string; PublishedAt *time.Time}`. Use the same 404
handling as the provider method (a dedicated sentinel error, e.g. a shared
`ErrV2NotSupported`), and the same comment about the API being undocumented.
The raw JSON:API response types and the decoding of `included` can be shared
between the two methods.

**Interface bookkeeping**: adding methods to the `tfregistry.API` interface
(via `ProviderV2API` and `ModuleV2API`) breaks every mock that
asserts `var _ tfregistry.API = (*mock)(nil)`. Update ALL of them:
- `release/tfregistry_test.go` (`mockTFRegistryClient`)
- `lock/mock.go` (`mockTFRegistryClient`)

### 4.6 command package

**env.go**: add

```go
// MinReleaseAge is a minimum release age for latest version resolution.
// Versions released within this duration are not treated as the latest.
// Examples: 7d, 24h
MinReleaseAge string `envconfig:"TFUPDATE_MIN_RELEASE_AGE"`
```

**meta.go**: add a helper used by all 5 commands:

```go
// resolveMinReleaseAge determines the minimum release age from the command
// line flag and the environment variable. The flag takes precedence.
func resolveMinReleaseAge(flagValue string) (time.Duration, error) {
    v := flagValue
    if v == "" {
        var env Env
        if err := envconfig.Process("", &env); err != nil { ... }
        v = env.MinReleaseAge
    }
    return release.ParseMinReleaseAge(v)
}
```

**release_latest.go / release_list.go**: add
`cmdFlags.StringVar(&c.minReleaseAge, "min-release-age", "", "...")`,
resolve it, and pass `minReleaseAge, time.Now()` to
`release.Latest` / `release.List`. Update the Help() text (see 6).

**terraform.go / opentofu.go / provider.go**: add the same flag; resolve and
use it ONLY inside the `if v == "latest"` branch. Explicit `--version`
bypasses it by construction. Update Help() text.

**module.go / lock.go**: no changes.

## 5. Test Plan (TDD: write these first)

Follow existing table-driven patterns in each package.

### release package

- `ParseMinReleaseAge` (new test file or in version_test.go):
  `"" -> 0`, `"7d" -> 168h`, `"1d" -> 24h`, `"72h"`, `"30m"`, `"1h30m"`,
  errors: `"d"`, `"7dd"`, `"-7d"`, `"-24h"`, `"abc"`, `"7"` (no unit),
  `"1.5d"`.
- `List`/`Latest` filtering (release_test.go): use an in-test fake Release
  (and a variant also implementing ReleaseDateResolver, counting calls) with
  a fixed `now`. Cases:
  - minReleaseAge=0: identical to current behavior; resolver NEVER called.
  - Versions newer than cutoff excluded; boundary case (releasedAt exactly at
    cutoff is ELIGIBLE: `!date.After(cutoff)`).
  - nil dates excluded when filtering, included when not filtering.
  - Lazy resolution: resolver called only for versions inspected
    (newest-first walk stops at maxLength).
  - Resolver returning (nil, nil) -> excluded; returning error -> propagated.
  - Non-monotonic dates (a semver-older version newer than cutoff) handled
    per-version.
  - All filtered out -> `List` returns empty, `Latest` returns the improved
    "no releases found" error.
  - Interaction with preRelease flag and maxLength.
- github_test.go: mock returns releases with PublishedAt set / nil (draft);
  assert ReleaseInfo mapping.
- gitlab_test.go: same for CreatedAt.
- tfregistry_test.go: provider list mapping from Discovered; provider
  resolver via mocked v2 (populate map; 404 -> "not supported" error);
  module list mapping; module resolver via mocked v2 (populate map; 404 ->
  "not supported" error). For both resolvers, assert that v2 is fetched only
  once across multiple calls (call count) and that a version missing from the
  response yields (nil, nil).

### tfregistry package

Use the existing `newMockServer`/`newTestClient` httptest helpers:
- `ListProviderVersions` / `ListModuleVersions`: extend existing tests with
  `discovered` in the JSON fixtures; assert parsed `*time.Time`.
- `ListProviderVersionsV2`: happy path with a realistic JSON:API body
  (entries with type `provider-versions` and one with a different type to be
  ignored), missing published-at -> nil, 404 -> sentinel error, validation
  errors for empty Namespace/Type. Assert the request path and the
  `include=provider-versions` query.
- `ListModuleVersionsV2`: same cases as `ListProviderVersionsV2` (type
  `module-versions`, the `include=module-versions` query, validation errors
  for empty Namespace/Name/Provider).

### command package

The command package has no test files today. Create `command/meta_test.go`
and test `resolveMinReleaseAge`: precedence (flag over env; use `t.Setenv`),
both empty -> 0, and invalid values -> error.

## 6. Documentation

- Help() text of the 5 commands: add
  `--min-release-age  Minimum release age. Versions released within this duration are not selected as the latest (e.g. 7d, 24h). Can also be set via TFUPDATE_MIN_RELEASE_AGE. Ignored when an explicit version is specified.`
  (adjust wording per command).
- README.md:
  - Update the pasted `--help` outputs of the 5 affected commands so that
    they match the new Help() text. (The pasted `release list` help is
    already missing the `--pre-release` line; fix it at the same time.)
  - README has no dedicated environment variables section; environment
    variables are described in prose inside each command section. Describe
    `TFUPDATE_MIN_RELEASE_AGE` in the new section below.
  - Add a short "Minimum release age" section explaining: purpose (supply
    chain attack mitigation), which timestamp is used per source
    (GitHub `published_at`, GitLab `created_at`, OpenTofu Registry
    `discovered`, Terraform Registry v2 API `published-at`),
    and the caveats: registry timestamps reflect indexing time and can be
    later than the actual release (safe direction); OpenTofu `discovered` is
    backfilled to 2026-04-21 for older versions; explicit version pinning
    bypasses the waiting period intentionally.

## 7. Out of Scope

- Latest resolution for the `module` command (it requires an explicit
  version today; adding registry-based latest resolution is a separate
  feature).
- The `lock` command.
- GitLab dependency upgrade (xanzy/go-gitlab is archived upstream; unrelated).
- Private registries / registry authentication.
- Using api.opentofu.org (not needed; `discovered` covers OpenTofu).

## 8. Acceptance Criteria

1. `make check` passes (golangci-lint + `go test ./...`).
2. `go build` succeeds; `gofmt` clean; `go vet` clean.
3. With the flag unset, HTTP request counts and outputs are unchanged for all
   commands (verify by reading the code paths; unit tests assert the resolver
   is not called).
4. Manual smoke tests (network required):

```
bin/tfupdate release latest --source-type=github hashicorp/terraform-provider-aws --min-release-age=7d
bin/tfupdate release list -n 5 --source-type=tfregistryProvider hashicorp/aws --min-release-age=7d
TFREGISTRY_BASE_URL=https://registry.opentofu.org/ bin/tfupdate release list -n 5 --source-type=tfregistryProvider hashicorp/aws --min-release-age=7d
bin/tfupdate release list -n 5 --source-type=tfregistryModule terraform-aws-modules/vpc/aws --min-release-age=7d
TFREGISTRY_BASE_URL=https://registry.opentofu.org/ bin/tfupdate release list -n 5 --source-type=tfregistryModule terraform-aws-modules/vpc/aws --min-release-age=30d
TFUPDATE_MIN_RELEASE_AGE=7d bin/tfupdate release latest --source-type=github hashicorp/terraform
```

   Cross-check: versions released within the window (see the repository's
   GitHub releases page) must be skipped, and the newest version older than
   the window must be selected. With a very large value (e.g. `36500d`),
   expect the "no releases found" error mentioning the minimum release age.
   Also confirm that the Terraform Registry v2 responses are complete for
   large cases: `release list -n 1000 --pre-release` with a small
   `--min-release-age` (e.g. `1m`) must return the same number of versions as
   without the flag, for both `hashicorp/aws` (tfregistryProvider) and
   `terraform-aws-modules/vpc/aws` (tfregistryModule).
5. New code has thorough unit test coverage (aim >85% per CLAUDE.md).

## 9. Suggested Commit Order (TDD)

1. release: add ParseMinReleaseAge with tests.
2. tfregistry: add Discovered fields with tests (fixtures gain `discovered`).
3. tfregistry: add ListProviderVersionsV2 with tests.
4. tfregistry: add ListModuleVersionsV2 with tests; update mocks in lock/ and
   release/ test files.
5. release: change Release interface to []ReleaseInfo; update all four
   implementations and their tests (dates mapped, no filtering yet).
6. release: add ReleaseDateResolver implementations for the two tfregistry
   sources with tests.
7. release: add filtering to List/Latest (new signatures) with tests; update
   command/ callers mechanically (passing 0, time.Now()).
8. command: add env var, flag, resolveMinReleaseAge helper, help texts.
9. README updates.
10. Final `make check` + manual smoke tests.
