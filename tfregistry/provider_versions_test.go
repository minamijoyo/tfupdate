package tfregistry

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestListProviderVersions(t *testing.T) {
	discovered := time.Date(2026, 5, 13, 9, 26, 44, 792889269, time.UTC)
	backfilled := time.Date(2026, 4, 21, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		desc string
		req  *ListProviderVersionsRequest
		ok   bool
		code int
		res  string
		want *ListProviderVersionsResponse
	}{
		{
			desc: "simple",
			req: &ListProviderVersionsRequest{
				Namespace: "hashicorp",
				Type:      "aws",
			},
			ok:   true,
			code: 200,
			res:  `{"versions": [{"version": "3.5.0"}, {"version": "3.6.0"}, {"version": "3.7.0"}]}`,
			want: &ListProviderVersionsResponse{
				Versions: []ProviderVersion{
					{Version: "3.5.0"},
					{Version: "3.6.0"},
					{Version: "3.7.0"},
				},
			},
		},
		{
			desc: "with protocols and platforms",
			req: &ListProviderVersionsRequest{
				Namespace: "hashicorp",
				Type:      "aws",
			},
			ok:   true,
			code: 200,
			res:  `{"versions": [{"version": "3.7.0", "protocols": ["4.0", "5.1"], "platforms": [{"os": "linux", "arch": "amd64"}, {"os": "darwin", "arch": "amd64"}]}]}`,
			want: &ListProviderVersionsResponse{
				Versions: []ProviderVersion{
					{
						Version:   "3.7.0",
						Protocols: []string{"4.0", "5.1"},
						Platforms: []ProviderPlatform{
							{OS: "linux", Arch: "amd64"},
							{OS: "darwin", Arch: "amd64"},
						},
					},
				},
			},
		},
		{
			desc: "with discovered (OpenTofu Registry)",
			req: &ListProviderVersionsRequest{
				Namespace: "hashicorp",
				Type:      "null",
			},
			ok:   true,
			code: 200,
			res:  `{"versions": [{"version": "3.3.0", "discovered": "2026-05-13T09:26:44.792889269Z"}, {"version": "3.2.4", "discovered": "2026-04-21T00:00:00Z"}]}`,
			want: &ListProviderVersionsResponse{
				Versions: []ProviderVersion{
					{Version: "3.3.0", Discovered: &discovered},
					{Version: "3.2.4", Discovered: &backfilled},
				},
			},
		},
		{
			desc: "not found",
			req: &ListProviderVersionsRequest{
				Namespace: "hoge",
				Type:      "piyo",
			},
			ok:   false,
			code: 404,
			res:  `{"errors":["Not Found"]}`,
			want: nil,
		},
		{
			desc: "invalid request (Namespace)",
			req: &ListProviderVersionsRequest{
				Namespace: "",
				Type:      "piyo",
			},
			ok:   false,
			code: 0,
			res:  "",
			want: nil,
		},
		{
			desc: "invalid request (Type)",
			req: &ListProviderVersionsRequest{
				Namespace: "hoge",
				Type:      "",
			},
			ok:   false,
			code: 0,
			res:  "",
			want: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			mux, mockServerURL := newMockServer()
			client := newTestClient(mockServerURL)
			subPath := fmt.Sprintf("%s%s/%s/versions", providerV1Service, tc.req.Namespace, tc.req.Type)
			mux.HandleFunc(subPath, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.res)
			})

			got, err := client.ListProviderVersions(context.Background(), tc.req)

			if tc.ok && err != nil {
				t.Fatalf("failed to call ListProviderVersions: err = %s, req = %#v", err, tc.req)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expected to fail, but success: req = %#v, got = %#v", tc.req, got)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got=%#v, but want=%#v", got, tc.want)
			}
		})
	}
}
