package release

import (
	"slices"
	"time"

	version "github.com/hashicorp/go-version"
)

func tagNameToVersion(tagName string) string {
	// if a tagName starts with `v`, remove it.
	if tagName[0] == 'v' {
		return tagName[1:]
	}

	return tagName
}

func reverseStringSlice(s []string) []string {
	r := []string{}
	// apparently inefficient but simple way
	for i := len(s) - 1; i >= 0; i-- {
		r = append(r, s[i])
	}
	return r
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// candidate is a release which is a candidate for the result of List.
type candidate struct {
	// raw is a raw version string as returned by the data source.
	// We need to keep it because a parsed version is normalized
	// (e.g. 1.2 => 1.2.0) and cannot be used for querying the data source.
	raw string

	// v is a parsed version.
	v *version.Version

	// releasedAt is the timestamp when the version was released.
	// It is nil if the data source does not provide it in the list response.
	releasedAt *time.Time
}

// toCandidates converts []ReleaseInfo to []candidate.
// Ignore if parse error.
func toCandidates(infos []ReleaseInfo) []candidate {
	candidates := []candidate{}
	for _, info := range infos {
		v, err := version.NewVersion(info.Version)
		if err != nil {
			continue
		}
		candidates = append(candidates, candidate{raw: info.Version, v: v, releasedAt: info.ReleasedAt})
	}
	return candidates
}

// fromCandidates converts []candidate to []string.
// Note that the result is not a raw version string but a normalized one.
func fromCandidates(candidates []candidate) []string {
	versionsRaw := make([]string, len(candidates))
	for i, c := range candidates {
		versionsRaw[i] = c.v.String()
	}
	return versionsRaw
}

// sortCandidates sorts a list of candidates in semver order.
func sortCandidates(candidates []candidate) []candidate {
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		return a.v.Compare(b.v)
	})
	return candidates
}

// excludePreReleases excludes pre-releases such as alpha, beta, rc.
func excludePreReleases(candidates []candidate) []candidate {
	// exclude pre-release
	filtered := []candidate{}
	for _, c := range candidates {
		if len(c.v.Prerelease()) == 0 {
			filtered = append(filtered, c)
		}
	}

	return filtered
}
