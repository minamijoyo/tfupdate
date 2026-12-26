package release

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

// mockRelease is a mock Release implementation.
type mockRelease struct {
	versions []string
	// releasedAt is a map of versions to release dates.
	// The release date of a version not in the map is unknown.
	releasedAt map[string]time.Time
	err        error
}

var _ Release = (*mockRelease)(nil)

func (r *mockRelease) ListReleases(ctx context.Context) ([]ReleaseInfo, error) { // nolint revive unused-parameter
	if r.err != nil {
		return nil, r.err
	}

	infos := newMockReleaseInfos(r.versions)
	for i, info := range infos {
		if releasedAt, ok := r.releasedAt[info.Version]; ok {
			infos[i].ReleasedAt = &releasedAt
		}
	}
	return infos, nil
}

// newMockReleaseInfos returns a list of ReleaseInfo without release dates.
func newMockReleaseInfos(versions []string) []ReleaseInfo {
	infos := []ReleaseInfo{}
	for _, v := range versions {
		infos = append(infos, ReleaseInfo{Version: v})
	}
	return infos
}

// mockReleaseWithResolver is a mock Release implementation which also
// implements ReleaseDateResolver.
type mockReleaseWithResolver struct {
	mockRelease
	// resolved is a map of versions to release dates returned by the resolver.
	// The release date of a version not in the map is unknown.
	resolved map[string]time.Time
	// resolveErr is an error returned by the resolver.
	resolveErr error
	// calls is a list of versions passed to the resolver.
	calls []string
}

var _ Release = (*mockReleaseWithResolver)(nil)
var _ ReleaseDateResolver = (*mockReleaseWithResolver)(nil)

func (r *mockReleaseWithResolver) ResolveReleaseDate(ctx context.Context, version string) (*time.Time, error) { // nolint revive unused-parameter
	r.calls = append(r.calls, version)
	if r.resolveErr != nil {
		return nil, r.resolveErr
	}

	releasedAt, ok := r.resolved[version]
	if !ok {
		return nil, nil
	}
	return &releasedAt, nil
}

func TestLatest(t *testing.T) {
	cases := []struct {
		desc string
		r    Release
		want string
		ok   bool
	}{
		{
			desc: "sort",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1"},
				err:      nil,
			},
			want: "0.3.0",
			ok:   true,
		},
		{
			desc: "pre-release",
			r: &mockRelease{
				versions: []string{"0.1.0", "0.2.0", "0.1.1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-alpha1", "0.3.0-rc"},
				err:      nil,
			},
			want: "0.2.0",
			ok:   true,
		},
		{
			desc: "no release",
			r: &mockRelease{
				versions: []string{},
				err:      nil,
			},
			want: "",
			ok:   false,
		},
		{
			desc: "api error",
			r: &mockRelease{
				versions: nil,
				err:      errors.New("mocked error"),
			},
			want: "",
			ok:   false,
		},
		{
			desc: "parse error",
			r: &mockRelease{
				versions: []string{"foo", "0.3.0", "0.2.0", "0.1.0", "0.1.1"},
				err:      nil,
			},
			want: "0.3.0",
			ok:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := Latest(context.Background(), tc.r, 0, time.Now())

			if tc.ok && err != nil {
				t.Fatalf("unexpected err: %#v", err)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expects to return an error, but no error. got = %#v", got)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}
		})
	}
}

func TestList(t *testing.T) {
	cases := []struct {
		desc       string
		r          Release
		maxLength  int
		preRelease bool
		want       []string
		ok         bool
	}{
		{
			desc: "sort",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1"},
				err:      nil,
			},
			maxLength:  5,
			preRelease: true,
			want:       []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0"},
			ok:         true,
		},
		{
			desc: "maxLength",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1"},
				err:      nil,
			},
			maxLength:  3,
			preRelease: true,
			want:       []string{"0.1.1", "0.2.0", "0.3.0"},
			ok:         true,
		},
		{
			desc: "include pre-release",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-alpha1", "0.3.0-rc"},
				err:      nil,
			},
			maxLength:  3,
			preRelease: true,
			want:       []string{"0.3.0-beta2", "0.3.0-rc", "0.3.0"},
			ok:         true,
		},
		{
			desc: "exclude pre-release",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1", "0.3.0-beta1", "0.3.0-beta2", "0.3.0-alpha1", "0.3.0-rc"},
				err:      nil,
			},
			maxLength:  3,
			preRelease: false,
			want:       []string{"0.1.1", "0.2.0", "0.3.0"},
			ok:         true,
		},
		{
			desc: "empty",
			r: &mockRelease{
				versions: []string{},
				err:      nil,
			},
			maxLength:  3,
			preRelease: true,
			want:       []string{},
			ok:         true,
		},
		{
			desc: "api error",
			r: &mockRelease{
				versions: nil,
				err:      errors.New("mocked error"),
			},
			maxLength:  3,
			preRelease: true,
			want:       nil,
			ok:         false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := List(context.Background(), tc.r, tc.maxLength, tc.preRelease, 0, time.Now())

			if tc.ok && err != nil {
				t.Fatalf("unexpected err: %#v", err)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expects to return an error, but no error. got = %#v", got)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}
		})
	}
}

func TestLatestWithMinReleaseAge(t *testing.T) {
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	cases := []struct {
		desc          string
		r             Release
		minReleaseAge time.Duration
		want          string
		ok            bool
		wantErr       string
	}{
		{
			desc: "latest is too new",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0"},
				releasedAt: map[string]time.Time{
					"0.1.0": now.Add(-30 * day),
					"0.2.0": now.Add(-10 * day),
					"0.3.0": now.Add(-3 * day),
				},
			},
			minReleaseAge: 7 * day,
			want:          "0.2.0",
			ok:            true,
		},
		{
			desc: "latest is old enough",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0"},
				releasedAt: map[string]time.Time{
					"0.1.0": now.Add(-30 * day),
					"0.2.0": now.Add(-10 * day),
					"0.3.0": now.Add(-8 * day),
				},
			},
			minReleaseAge: 7 * day,
			want:          "0.3.0",
			ok:            true,
		},
		{
			desc: "pre-release is ignored even if it is old enough",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.3.0-rc1", "0.2.0"},
				releasedAt: map[string]time.Time{
					"0.2.0":     now.Add(-30 * day),
					"0.3.0-rc1": now.Add(-10 * day),
					"0.3.0":     now.Add(-3 * day),
				},
			},
			minReleaseAge: 7 * day,
			want:          "0.2.0",
			ok:            true,
		},
		{
			desc: "all releases are too new",
			r: &mockRelease{
				versions: []string{"0.2.0", "0.1.0"},
				releasedAt: map[string]time.Time{
					"0.1.0": now.Add(-2 * day),
					"0.2.0": now.Add(-1 * day),
				},
			},
			minReleaseAge: 7 * day,
			want:          "",
			ok:            false,
			wantErr:       "no releases found (minimum release age: 168h0m0s)",
		},
		{
			desc: "no release",
			r: &mockRelease{
				versions: []string{},
			},
			minReleaseAge: 7 * day,
			want:          "",
			ok:            false,
			wantErr:       "no releases found (minimum release age: 168h0m0s)",
		},
		{
			desc: "api error",
			r: &mockRelease{
				err: errors.New("mocked error"),
			},
			minReleaseAge: 7 * day,
			want:          "",
			ok:            false,
			wantErr:       "mocked error",
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := Latest(context.Background(), tc.r, tc.minReleaseAge, now)

			if tc.ok && err != nil {
				t.Fatalf("unexpected err: %#v", err)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expects to return an error, but no error. got = %#v", got)
			}

			if !tc.ok && err.Error() != tc.wantErr {
				t.Errorf("got err = %q, but want = %q", err.Error(), tc.wantErr)
			}

			if got != tc.want {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}
		})
	}
}

func TestLatestNoReleasesErrorWithoutMinReleaseAge(t *testing.T) {
	r := &mockRelease{versions: []string{}}
	_, err := Latest(context.Background(), r, 0, time.Now())
	if err == nil {
		t.Fatal("expects to return an error, but no error")
	}

	want := "no releases found"
	if err.Error() != want {
		t.Errorf("got err = %q, but want = %q", err.Error(), want)
	}
}

func TestListWithMinReleaseAge(t *testing.T) {
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	versions := []string{"0.3.0", "0.2.0", "0.1.0", "0.1.1", "0.3.0-rc1"}
	releasedAt := map[string]time.Time{
		"0.1.0":     now.Add(-40 * day),
		"0.1.1":     now.Add(-30 * day),
		"0.2.0":     now.Add(-20 * day),
		"0.3.0-rc1": now.Add(-10 * day),
		"0.3.0":     now.Add(-3 * day),
	}
	cases := []struct {
		desc          string
		r             Release
		maxLength     int
		preRelease    bool
		minReleaseAge time.Duration
		want          []string
		ok            bool
	}{
		{
			desc:          "disabled",
			r:             &mockRelease{versions: versions, releasedAt: releasedAt},
			maxLength:     5,
			preRelease:    true,
			minReleaseAge: 0,
			want:          []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0-rc1", "0.3.0"},
			ok:            true,
		},
		{
			desc:          "disabled with unknown release dates",
			r:             &mockRelease{versions: versions},
			maxLength:     5,
			preRelease:    true,
			minReleaseAge: 0,
			want:          []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0-rc1", "0.3.0"},
			ok:            true,
		},
		{
			desc:          "exclude new releases",
			r:             &mockRelease{versions: versions, releasedAt: releasedAt},
			maxLength:     5,
			preRelease:    true,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.0", "0.1.1", "0.2.0", "0.3.0-rc1"},
			ok:            true,
		},
		{
			desc:          "exclude new releases and pre-releases",
			r:             &mockRelease{versions: versions, releasedAt: releasedAt},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.0", "0.1.1", "0.2.0"},
			ok:            true,
		},
		{
			desc:          "maxLength is applied after excluding new releases",
			r:             &mockRelease{versions: versions, releasedAt: releasedAt},
			maxLength:     2,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.1", "0.2.0"},
			ok:            true,
		},
		{
			desc:          "maxLength is zero",
			r:             &mockRelease{versions: versions, releasedAt: releasedAt},
			maxLength:     0,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{},
			ok:            true,
		},
		{
			desc: "released exactly at the cutoff time is eligible",
			r: &mockRelease{
				versions: []string{"0.2.0", "0.1.0"},
				releasedAt: map[string]time.Time{
					"0.1.0": now.Add(-7 * day),
					"0.2.0": now.Add(-7*day + time.Nanosecond),
				},
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.0"},
			ok:            true,
		},
		{
			desc: "unknown release dates are excluded",
			r: &mockRelease{
				versions: []string{"0.3.0", "0.2.0", "0.1.0"},
				releasedAt: map[string]time.Time{
					"0.1.0": now.Add(-30 * day),
					"0.3.0": now.Add(-10 * day),
				},
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.0", "0.3.0"},
			ok:            true,
		},
		{
			desc: "release dates are not in the same order as versions",
			r: &mockRelease{
				versions: []string{"2.0.0", "1.5.7", "1.5.6"},
				releasedAt: map[string]time.Time{
					"1.5.6": now.Add(-30 * day),
					"1.5.7": now.Add(-1 * day),
					"2.0.0": now.Add(-10 * day),
				},
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"1.5.6", "2.0.0"},
			ok:            true,
		},
		{
			desc: "all releases are too new",
			r: &mockRelease{
				versions: []string{"0.2.0", "0.1.0"},
				releasedAt: map[string]time.Time{
					"0.1.0": now.Add(-2 * day),
					"0.2.0": now.Add(-1 * day),
				},
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{},
			ok:            true,
		},
		{
			desc: "normalized version",
			r: &mockRelease{
				versions: []string{"1.2", "1.3"},
				releasedAt: map[string]time.Time{
					"1.2": now.Add(-10 * day),
					"1.3": now.Add(-1 * day),
				},
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"1.2.0"},
			ok:            true,
		},
		{
			desc: "api error",
			r: &mockRelease{
				err: errors.New("mocked error"),
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          nil,
			ok:            false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := List(context.Background(), tc.r, tc.maxLength, tc.preRelease, tc.minReleaseAge, now)

			if tc.ok && err != nil {
				t.Fatalf("unexpected err: %#v", err)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expects to return an error, but no error. got = %#v", got)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}
		})
	}
}

func TestListWithReleaseDateResolver(t *testing.T) {
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	versions := []string{"0.4.0", "0.3.0", "0.2.0", "0.1.0", "0.4.0-rc1"}
	resolved := map[string]time.Time{
		"0.1.0":     now.Add(-40 * day),
		"0.2.0":     now.Add(-20 * day),
		"0.3.0":     now.Add(-10 * day),
		"0.4.0-rc1": now.Add(-5 * day),
		"0.4.0":     now.Add(-3 * day),
	}
	cases := []struct {
		desc          string
		r             *mockReleaseWithResolver
		maxLength     int
		preRelease    bool
		minReleaseAge time.Duration
		want          []string
		wantCalls     []string
		ok            bool
	}{
		{
			desc: "resolver is never called if disabled",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{versions: versions},
				resolved:    resolved,
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 0,
			want:          []string{"0.1.0", "0.2.0", "0.3.0", "0.4.0"},
			wantCalls:     nil,
			ok:            true,
		},
		{
			desc: "resolver is called from the newest until maxLength releases are found",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{versions: versions},
				resolved:    resolved,
			},
			maxLength:     1,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.3.0"},
			wantCalls:     []string{"0.4.0", "0.3.0"},
			ok:            true,
		},
		{
			desc: "resolver is not called for excluded pre-releases",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{versions: versions},
				resolved:    resolved,
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.0", "0.2.0", "0.3.0"},
			wantCalls:     []string{"0.4.0", "0.3.0", "0.2.0", "0.1.0"},
			ok:            true,
		},
		{
			desc: "resolver is not called if the release date is known",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{
					versions: versions,
					releasedAt: map[string]time.Time{
						"0.4.0": now.Add(-3 * day),
						"0.3.0": now.Add(-10 * day),
					},
				},
				resolved: resolved,
			},
			maxLength:     2,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.2.0", "0.3.0"},
			wantCalls:     []string{"0.2.0"},
			ok:            true,
		},
		{
			desc: "unresolved release dates are excluded",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{versions: versions},
				resolved: map[string]time.Time{
					"0.1.0": now.Add(-40 * day),
					"0.3.0": now.Add(-10 * day),
				},
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"0.1.0", "0.3.0"},
			wantCalls:     []string{"0.4.0", "0.3.0", "0.2.0", "0.1.0"},
			ok:            true,
		},
		{
			desc: "resolver is called with a raw version",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{versions: []string{"1.2", "1.3"}},
				resolved: map[string]time.Time{
					"1.2": now.Add(-10 * day),
					"1.3": now.Add(-1 * day),
				},
			},
			maxLength:     1,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          []string{"1.2.0"},
			wantCalls:     []string{"1.3", "1.2"},
			ok:            true,
		},
		{
			desc: "resolver error",
			r: &mockReleaseWithResolver{
				mockRelease: mockRelease{versions: versions},
				resolveErr:  errors.New("mocked error"),
			},
			maxLength:     5,
			preRelease:    false,
			minReleaseAge: 7 * day,
			want:          nil,
			wantCalls:     []string{"0.4.0"},
			ok:            false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := List(context.Background(), tc.r, tc.maxLength, tc.preRelease, tc.minReleaseAge, now)

			if tc.ok && err != nil {
				t.Fatalf("unexpected err: %#v", err)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expects to return an error, but no error. got = %#v", got)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got = %#v, but want = %#v", got, tc.want)
			}

			if !reflect.DeepEqual(tc.r.calls, tc.wantCalls) {
				t.Errorf("got calls = %#v, but want = %#v", tc.r.calls, tc.wantCalls)
			}
		})
	}
}
