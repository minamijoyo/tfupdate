package release

import (
	"reflect"
	"testing"
)

func TestSortVersions(t *testing.T) {
	cases := []struct {
		desc        string
		versionsRaw []string
		want        []string
	}{
		{
			desc:        "simple",
			versionsRaw: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1"},
			want:        []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0"},
		},
		{
			desc:        "empty",
			versionsRaw: []string{},
			want:        []string{},
		},
		{
			desc:        "pre-release",
			versionsRaw: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-alpha1", "0.3.0-rc"},
			want:        []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0-alpha1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-rc", "0.3.0"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got := fromCandidates(sortCandidates(toCandidates(newMockReleaseInfos(tc.versionsRaw))))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}
		})
	}
}

func TestExcludePreReleases(t *testing.T) {
	cases := []struct {
		desc        string
		versionsRaw []string
		want        []string
	}{
		{
			desc:        "simple",
			versionsRaw: []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0-alpha1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-rc", "0.3.0"},
			want:        []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0"},
		},
		{
			desc:        "no pre-releases",
			versionsRaw: []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0"},
			want:        []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0"},
		},
		{
			desc:        "no stable releases",
			versionsRaw: []string{"0.3.0-alpha1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-rc"},
			want:        []string{},
		},
		{
			desc:        "empty",
			versionsRaw: []string{},
			want:        []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got := fromCandidates(excludePreReleases(toCandidates(newMockReleaseInfos(tc.versionsRaw))))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}
		})
	}
}
