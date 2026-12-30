package release

import (
	"testing"
	"time"
)

func TestParseMinReleaseAge(t *testing.T) {
	cases := []struct {
		s    string
		want time.Duration
		ok   bool
	}{
		{s: "", want: 0, ok: true},
		{s: "7d", want: 168 * time.Hour, ok: true},
		{s: "1d", want: 24 * time.Hour, ok: true},
		{s: "0d", want: 0, ok: true},
		{s: "36500d", want: 36500 * 24 * time.Hour, ok: true},
		{s: "72h", want: 72 * time.Hour, ok: true},
		{s: "30m", want: 30 * time.Minute, ok: true},
		{s: "1h30m", want: 90 * time.Minute, ok: true},
		{s: "0", want: 0, ok: true},
		{s: "d", ok: false},
		{s: "7dd", ok: false},
		{s: "-7d", ok: false},
		{s: "-24h", ok: false},
		{s: "abc", ok: false},
		{s: "7", ok: false},
		{s: "1.5d", ok: false},
		{s: "7 d", ok: false},
		{s: "1d12h", ok: false},
		{s: "106752d", ok: false},
		{s: "99999999999999999999d", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.s, func(t *testing.T) {
			got, err := ParseMinReleaseAge(tc.s)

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
