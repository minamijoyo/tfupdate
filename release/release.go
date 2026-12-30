package release

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// ReleaseInfo holds a version string and its release timestamp.
type ReleaseInfo struct { // nolint revive exported
	// Version is a raw version string as returned by the data source.
	// For tag-based sources, a `v` prefix is already stripped.
	Version string

	// ReleasedAt is the timestamp when the version was released.
	// It is nil if the data source does not provide it in the list response.
	ReleasedAt *time.Time
}

// Release is an interface which provides version information of a module or provider.
type Release interface {
	// ListReleases returns an unsorted list of all releases, including pre-releases.
	ListReleases(ctx context.Context) ([]ReleaseInfo, error)
}

// ReleaseDateResolver is an optional interface for a Release implementation
// which cannot always return release dates in ListReleases and needs an
// additional request to resolve them.
type ReleaseDateResolver interface { // nolint revive exported
	// ResolveReleaseDate returns the release date of a given version.
	// The version must be a raw version string returned by ListReleases.
	// It returns (nil, nil) if the date is unknown for this version.
	// The caller then treats the version as not yet eligible.
	ResolveReleaseDate(ctx context.Context, version string) (*time.Time, error)
}

// Latest returns the latest release.
// Note that GetLatestRelease API in GitHub and GitLab returns the most recent
// release, which doesn't mean the latest stable release. I'm not sure if it also
// affects Terraform Registry but I think we should use the same strategy for
// consistency. So we sort versions in semver order and find the latest non
// pre-release.
// If minReleaseAge is greater than 0, releases released within the duration
// before now are ignored. See also List.
func Latest(ctx context.Context, r Release, minReleaseAge time.Duration, now time.Time) (string, error) {
	versions, err := List(ctx, r, 1, false, minReleaseAge, now)
	if err != nil {
		return "", err
	}

	if len(versions) == 0 {
		if minReleaseAge > 0 {
			return "", fmt.Errorf("no releases found (minimum release age: %s)", minReleaseAge)
		}
		return "", errors.New("no releases found")
	}

	return versions[0], nil
}

// List returns a list of releases in semver order.
// If preRelease is set to false, the result doesn't contain pre-releases.
// If minReleaseAge is greater than 0, the result doesn't contain releases
// released within the duration before now. A release whose release date is
// unknown is also excluded in this case, because we cannot confirm that it is
// old enough.
func List(ctx context.Context, r Release, maxLength int, preRelease bool, minReleaseAge time.Duration, now time.Time) ([]string, error) {
	res, err := r.ListReleases(ctx)
	if err != nil {
		return nil, err
	}

	rels := sortCandidates(toCandidates(res))

	if !preRelease {
		rels = excludePreReleases(rels)
	}

	if minReleaseAge > 0 {
		rels, err = excludeNewReleases(ctx, r, rels, maxLength, now.Add(-minReleaseAge))
		if err != nil {
			return nil, err
		}
	}

	releases := fromCandidates(rels)
	start := len(releases) - minInt(maxLength, len(releases))
	return releases[start:], nil
}

// excludeNewReleases excludes releases released after a given cutoff time.
// A release whose release date is unknown is also excluded.
// The candidates must be sorted in ascending order and the result keeps the
// order. To avoid resolving release dates unnecessarily, it checks from the
// newest version and stops as soon as maxLength releases have been found, so
// the result contains at most maxLength releases.
// Note that we cannot assume that release dates are in the same order as
// versions (e.g. a patch release for an old minor version), so we check each
// candidate individually.
func excludeNewReleases(ctx context.Context, r Release, candidates []candidate, maxLength int, cutoff time.Time) ([]candidate, error) {
	resolver, _ := r.(ReleaseDateResolver)

	filtered := []candidate{}
	for i := len(candidates) - 1; i >= 0 && len(filtered) < maxLength; i-- {
		c := candidates[i]

		releasedAt := c.releasedAt
		if releasedAt == nil && resolver != nil {
			var err error
			releasedAt, err = resolver.ResolveReleaseDate(ctx, c.raw)
			if err != nil {
				return nil, err
			}
		}

		if releasedAt == nil || releasedAt.After(cutoff) {
			continue
		}

		filtered = append(filtered, c)
	}

	// restore the ascending order.
	slices.Reverse(filtered)
	return filtered, nil
}
