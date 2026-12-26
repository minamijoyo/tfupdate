package tfregistry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestListProviderVersionsV2(t *testing.T) {
	publishedAt := []time.Time{
		time.Date(2022, 3, 16, 15, 33, 8, 0, time.UTC),
		time.Date(2026, 9, 10, 15, 58, 55, 0, time.UTC),
	}
	cases := []struct {
		desc         string
		req          *ListProviderVersionsV2Request
		ok           bool
		code         int
		res          string
		want         *ListProviderVersionsV2Response
		notSupported bool
	}{
		{
			desc: "simple",
			req: &ListProviderVersionsV2Request{
				Namespace: "hashicorp",
				Type:      "null",
			},
			ok:   true,
			code: 200,
			res: `{
  "data": {
    "type": "providers",
    "id": "391",
    "attributes": {"name": "null", "namespace": "hashicorp"},
    "relationships": {"provider-versions": {"data": [{"type": "provider-versions", "id": "21525"}, {"type": "provider-versions", "id": "108650"}]}},
    "links": {"self": "/v2/providers/391"}
  },
  "included": [
    {"type": "provider-versions", "id": "21525", "attributes": {"description": "terraform-provider-null", "downloads": 196888455, "published-at": "2022-03-16T15:33:08Z", "tag": "v3.1.1", "version": "3.1.1"}, "links": {"self": "/v2/provider-versions/21525"}},
    {"type": "categories", "id": "5", "attributes": {"name": "Utility"}},
    {"type": "provider-versions", "id": "108650", "attributes": {"description": "terraform-provider-null", "downloads": 297421685, "published-at": "2026-09-10T15:58:55Z", "tag": "v3.3.2", "version": "3.3.2"}, "links": {"self": "/v2/provider-versions/108650"}}
  ]
}`,
			want: &ListProviderVersionsV2Response{
				Versions: []ProviderVersionV2{
					{Version: "3.1.1", PublishedAt: &publishedAt[0]},
					{Version: "3.3.2", PublishedAt: &publishedAt[1]},
				},
			},
		},
		{
			desc: "missing published-at",
			req: &ListProviderVersionsV2Request{
				Namespace: "hashicorp",
				Type:      "null",
			},
			ok:   true,
			code: 200,
			res:  `{"included": [{"type": "provider-versions", "attributes": {"version": "3.1.1"}}, {"type": "provider-versions", "attributes": {"version": "3.3.2", "published-at": null}}]}`,
			want: &ListProviderVersionsV2Response{
				Versions: []ProviderVersionV2{
					{Version: "3.1.1", PublishedAt: nil},
					{Version: "3.3.2", PublishedAt: nil},
				},
			},
		},
		{
			desc: "no included",
			req: &ListProviderVersionsV2Request{
				Namespace: "hashicorp",
				Type:      "null",
			},
			ok:   true,
			code: 200,
			res:  `{"data": {"type": "providers", "id": "391"}}`,
			want: &ListProviderVersionsV2Response{
				Versions: []ProviderVersionV2{},
			},
		},
		{
			desc: "not found",
			req: &ListProviderVersionsV2Request{
				Namespace: "hoge",
				Type:      "piyo",
			},
			ok:           false,
			code:         404,
			res:          `{"errors":["Not Found"]}`,
			want:         nil,
			notSupported: true,
		},
		{
			desc: "internal server error",
			req: &ListProviderVersionsV2Request{
				Namespace: "hoge",
				Type:      "piyo",
			},
			ok:   false,
			code: 500,
			res:  `{"errors":["Internal Server Error"]}`,
			want: nil,
		},
		{
			desc: "invalid response",
			req: &ListProviderVersionsV2Request{
				Namespace: "hoge",
				Type:      "piyo",
			},
			ok:   false,
			code: 200,
			res:  `<html></html>`,
			want: nil,
		},
		{
			desc: "invalid request (Namespace)",
			req: &ListProviderVersionsV2Request{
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
			req: &ListProviderVersionsV2Request{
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
			subPath := fmt.Sprintf("%s%s/%s", providerV2Service, tc.req.Namespace, tc.req.Type)
			gotQuery := ""
			mux.HandleFunc(subPath, func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.RawQuery
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.res)
			})

			got, err := client.ListProviderVersionsV2(context.Background(), tc.req)

			if tc.ok && err != nil {
				t.Fatalf("failed to call ListProviderVersionsV2: err = %s, req = %#v", err, tc.req)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expected to fail, but success: req = %#v, got = %#v", tc.req, got)
			}

			if errors.Is(err, ErrV2NotSupported) != tc.notSupported {
				t.Errorf("errors.Is(err, ErrV2NotSupported) = %t, but want = %t, err = %v", !tc.notSupported, tc.notSupported, err)
			}

			if tc.code != 0 && gotQuery != "include=provider-versions" {
				t.Errorf("got query = %q, but want = %q", gotQuery, "include=provider-versions")
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got=%#v, but want=%#v", got, tc.want)
			}
		})
	}
}
