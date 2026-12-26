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

func TestListModuleVersionsV2(t *testing.T) {
	publishedAt := []time.Time{
		time.Date(2025, 6, 19, 11, 7, 38, 0, time.UTC),
		time.Date(2026, 11, 25, 14, 53, 24, 0, time.UTC),
	}
	cases := []struct {
		desc         string
		req          *ListModuleVersionsV2Request
		ok           bool
		code         int
		res          string
		want         *ListModuleVersionsV2Response
		notSupported bool
	}{
		{
			desc: "simple",
			req: &ListModuleVersionsV2Request{
				Namespace: "terraform-aws-modules",
				Name:      "vpc",
				Provider:  "aws",
			},
			ok:   true,
			code: 200,
			res: `{
  "data": {
    "type": "modules",
    "id": "23",
    "attributes": {"name": "vpc", "namespace": "terraform-aws-modules", "provider-name": "aws"},
    "relationships": {"module-versions": {"data": [{"type": "module-versions", "id": "308680"}, {"type": "module-versions", "id": "502816"}]}},
    "links": {"self": "/v2/modules/23"}
  },
  "included": [
    {"type": "module-versions", "id": "308680", "attributes": {"created-at": "2024-04-26T15:21:06Z", "description": "", "downloads": 1, "published-at": "2025-06-19T11:07:38Z", "source": "", "tag": "v5.8.1", "updated-at": "2025-06-19T11:07:38Z", "version": "5.8.1"}},
    {"type": "providers", "id": "323", "attributes": {"name": "aws"}},
    {"type": "module-versions", "id": "502816", "attributes": {"created-at": "2026-11-25T14:53:24Z", "description": "", "downloads": 1, "published-at": "2026-11-25T14:53:24Z", "source": "", "tag": "v6.9.0", "updated-at": "2026-11-25T14:53:24Z", "version": "6.9.0"}}
  ],
  "links": {"self": "/v2/modules/23"}
}`,
			want: &ListModuleVersionsV2Response{
				Versions: []ModuleVersionV2{
					{Version: "5.8.1", PublishedAt: &publishedAt[0]},
					{Version: "6.9.0", PublishedAt: &publishedAt[1]},
				},
			},
		},
		{
			desc: "missing published-at",
			req: &ListModuleVersionsV2Request{
				Namespace: "terraform-aws-modules",
				Name:      "vpc",
				Provider:  "aws",
			},
			ok:   true,
			code: 200,
			res:  `{"included": [{"type": "module-versions", "attributes": {"version": "5.8.1", "created-at": "2024-04-26T15:21:06Z"}}]}`,
			want: &ListModuleVersionsV2Response{
				Versions: []ModuleVersionV2{
					{Version: "5.8.1", PublishedAt: nil},
				},
			},
		},
		{
			desc: "not found",
			req: &ListModuleVersionsV2Request{
				Namespace: "hoge",
				Name:      "fuga",
				Provider:  "piyo",
			},
			ok:           false,
			code:         404,
			res:          `{"errors":["Not Found"]}`,
			want:         nil,
			notSupported: true,
		},
		{
			desc: "internal server error",
			req: &ListModuleVersionsV2Request{
				Namespace: "hoge",
				Name:      "fuga",
				Provider:  "piyo",
			},
			ok:   false,
			code: 500,
			res:  `{"errors":["Internal Server Error"]}`,
			want: nil,
		},
		{
			desc: "invalid request (Namespace)",
			req: &ListModuleVersionsV2Request{
				Namespace: "",
				Name:      "fuga",
				Provider:  "piyo",
			},
			ok:   false,
			code: 0,
			res:  "",
			want: nil,
		},
		{
			desc: "invalid request (Name)",
			req: &ListModuleVersionsV2Request{
				Namespace: "hoge",
				Name:      "",
				Provider:  "piyo",
			},
			ok:   false,
			code: 0,
			res:  "",
			want: nil,
		},
		{
			desc: "invalid request (Provider)",
			req: &ListModuleVersionsV2Request{
				Namespace: "hoge",
				Name:      "fuga",
				Provider:  "",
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
			subPath := fmt.Sprintf("%s%s/%s/%s", moduleV2Service, tc.req.Namespace, tc.req.Name, tc.req.Provider)
			gotQuery := ""
			mux.HandleFunc(subPath, func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.RawQuery
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.res)
			})

			got, err := client.ListModuleVersionsV2(context.Background(), tc.req)

			if tc.ok && err != nil {
				t.Fatalf("failed to call ListModuleVersionsV2: err = %s, req = %#v", err, tc.req)
			}

			if !tc.ok && err == nil {
				t.Fatalf("expected to fail, but success: req = %#v, got = %#v", tc.req, got)
			}

			if errors.Is(err, ErrV2NotSupported) != tc.notSupported {
				t.Errorf("errors.Is(err, ErrV2NotSupported) = %t, but want = %t, err = %v", !tc.notSupported, tc.notSupported, err)
			}

			if tc.code != 0 && gotQuery != "include=module-versions" {
				t.Errorf("got query = %q, but want = %q", gotQuery, "include=module-versions")
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got=%#v, but want=%#v", got, tc.want)
			}
		})
	}
}
