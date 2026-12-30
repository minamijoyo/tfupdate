package command

import (
	"testing"
	"time"
)

func TestResolveMinReleaseAge(t *testing.T) {
	cases := []struct {
		desc      string
		flagValue string
		envValue  string
		want      time.Duration
		ok        bool
	}{
		{
			desc:      "not set",
			flagValue: "",
			envValue:  "",
			want:      0,
			ok:        true,
		},
		{
			desc:      "flag",
			flagValue: "7d",
			envValue:  "",
			want:      7 * 24 * time.Hour,
			ok:        true,
		},
		{
			desc:      "env",
			flagValue: "",
			envValue:  "24h",
			want:      24 * time.Hour,
			ok:        true,
		},
		{
			desc:      "flag takes precedence over env",
			flagValue: "3d",
			envValue:  "7d",
			want:      3 * 24 * time.Hour,
			ok:        true,
		},
		{
			desc:      "flag can disable env with zero",
			flagValue: "0",
			envValue:  "7d",
			want:      0,
			ok:        true,
		},
		{
			desc:      "invalid flag",
			flagValue: "foo",
			envValue:  "",
			want:      0,
			ok:        false,
		},
		{
			desc:      "invalid env",
			flagValue: "",
			envValue:  "-7d",
			want:      0,
			ok:        false,
		},
		{
			desc:      "invalid env is ignored if flag is set",
			flagValue: "7d",
			envValue:  "foo",
			want:      7 * 24 * time.Hour,
			ok:        true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Setenv("TFUPDATE_MIN_RELEASE_AGE", tc.envValue)

			got, err := resolveMinReleaseAge(tc.flagValue)

			if tc.ok && err != nil {
				t.Fatalf("unexpected err: %s", err)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expects to return an error, but no error. got = %s", got)
			}

			if got != tc.want {
				t.Errorf("got = %s, but want = %s", got, tc.want)
			}
		})
	}
}
