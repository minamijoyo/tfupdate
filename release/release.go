package release

import (
	"context"
	"errors"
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
func Latest(ctx context.Context, r Release) (string, error) {
	versions, err := List(ctx, r, 1, false)
	if err != nil {
		return "", err
	}

	if len(versions) == 0 {
		return "", errors.New("no releases found")
	}

	return versions[0], nil
}

// List returns a list of releases in semver order.
// If preRelease is set to false, the result doesn't contain pre-releases.
func List(ctx context.Context, r Release, maxLength int, preRelease bool) ([]string, error) {
	res, err := r.ListReleases(ctx)
	if err != nil {
		return nil, err
	}

	rels := sortCandidates(toCandidates(res))

	if !preRelease {
		rels = excludePreReleases(rels)
	}

	releases := fromCandidates(rels)
	start := len(releases) - minInt(maxLength, len(releases))
	return releases[start:], nil
}
