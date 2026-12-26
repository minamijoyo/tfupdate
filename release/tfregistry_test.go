package release

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/minamijoyo/tfupdate/tfregistry"
)

// mockTFRegistryClient is a mock implementation of tfregistry.API
type mockTFRegistryClient struct {
	moduleRes   *tfregistry.ListModuleVersionsResponse
	providerRes *tfregistry.ListProviderVersionsResponse
	err         error

	moduleV2Res   *tfregistry.ListModuleVersionsV2Response
	providerV2Res *tfregistry.ListProviderVersionsV2Response
	v2Err         error
	// v2Calls is the number of calls to the v2 API.
	v2Calls int
}

var _ tfregistry.API = (*mockTFRegistryClient)(nil)

func (c *mockTFRegistryClient) ListModuleVersions(_ context.Context, _ *tfregistry.ListModuleVersionsRequest) (*tfregistry.ListModuleVersionsResponse, error) {
	return c.moduleRes, c.err
}

func (c *mockTFRegistryClient) ListProviderVersions(_ context.Context, _ *tfregistry.ListProviderVersionsRequest) (*tfregistry.ListProviderVersionsResponse, error) {
	return c.providerRes, c.err
}

func (c *mockTFRegistryClient) ProviderPackageMetadata(_ context.Context, _ *tfregistry.ProviderPackageMetadataRequest) (*tfregistry.ProviderPackageMetadataResponse, error) {
	return nil, nil // dummy implementation as it's not used in tests
}

func (c *mockTFRegistryClient) ListModuleVersionsV2(_ context.Context, _ *tfregistry.ListModuleVersionsV2Request) (*tfregistry.ListModuleVersionsV2Response, error) {
	c.v2Calls++
	return c.moduleV2Res, c.v2Err
}

func (c *mockTFRegistryClient) ListProviderVersionsV2(_ context.Context, _ *tfregistry.ListProviderVersionsV2Request) (*tfregistry.ListProviderVersionsV2Response, error) {
	c.v2Calls++
	return c.providerV2Res, c.v2Err
}

func TestNewTFRegistryModuleRelease(t *testing.T) {
	cases := []struct {
		source    string
		namespace string
		name      string
		provider  string
		baseURL   string
		ok        bool
	}{
		{
			source:    "hoge/fuga/piyo",
			namespace: "hoge",
			name:      "fuga",
			provider:  "piyo",
			baseURL:   "https://registry.terraform.io/",
			ok:        true,
		},
		{
			source:    "registry.opentofu.org/hoge/fuga/piyo",
			namespace: "hoge",
			name:      "fuga",
			provider:  "piyo",
			baseURL:   "https://registry.opentofu.org/",
			ok:        true,
		},
		{
			source:    "hoge",
			namespace: "",
			name:      "",
			provider:  "",
			ok:        false,
		},
		{
			source:    "hoge/fuga/piyo/hogera/hogehoge",
			namespace: "",
			name:      "",
			provider:  "",
			ok:        false,
		},
	}

	for _, tc := range cases {
		config := tfregistry.Config{}
		got, err := NewTFRegistryModuleRelease(tc.source, config)

		if tc.ok && err != nil {
			t.Errorf("NewTFRegistryModuleRelease() with source = %s returns unexpected err: %s", tc.source, err)
		}

		if !tc.ok && err == nil {
			t.Errorf("NewTFRegistryModuleRelease() with source = %s expects to return an error, but no error", tc.source)
		}

		if tc.ok {
			r := got.(*TFRegistryModuleRelease)

			if r.namespace != tc.namespace || r.name != tc.name || r.provider != tc.provider {
				t.Errorf("NewTFRegistryModuleRelease() with source = %s returns (%s, %s, %s), but want (%s, %s, %s)", tc.source, r.namespace, r.name, r.provider, tc.namespace, tc.name, tc.provider)
			}

			if baseURL := r.api.(*tfregistry.Client).BaseURL.String(); baseURL != tc.baseURL {
				t.Errorf("NewTFRegistryModuleRelease() with source = %s returns BaseURL = %s, but want = %s", tc.source, baseURL, tc.baseURL)
			}
		}
	}
}

func TestNewTFRegistryProviderRelease(t *testing.T) {
	cases := []struct {
		source       string
		namespace    string
		providerType string
		baseURL      string
		ok           bool
	}{
		{
			source:       "hoge/piyo",
			namespace:    "hoge",
			providerType: "piyo",
			baseURL:      "https://registry.terraform.io/",
			ok:           true,
		},
		{
			source:       "registry.opentofu.org/fuga/piyo",
			namespace:    "fuga",
			providerType: "piyo",
			baseURL:      "https://registry.opentofu.org/",
			ok:           true,
		},
		{
			source:       "hoge",
			namespace:    "",
			providerType: "",
			ok:           false,
		},
		{
			source:       "hoge/fuga/piyo/hogera",
			namespace:    "",
			providerType: "",
			ok:           false,
		},
	}

	for _, tc := range cases {
		config := tfregistry.Config{}
		got, err := NewTFRegistryProviderRelease(tc.source, config)

		if tc.ok && err != nil {
			t.Errorf("NewTFRegistryProviderRelease() with source = %s returns unexpected err: %s", tc.source, err)
		}

		if !tc.ok && err == nil {
			t.Errorf("NewTFRegistryProviderRelease() with source = %s expects to return an error, but no error", tc.source)
		}

		if tc.ok {
			r := got.(*TFRegistryProviderRelease)

			if r.namespace != tc.namespace || r.providerType != tc.providerType {
				t.Errorf("NewTFRegistryProviderRelease() with source = %s returns (%s, %s), but want (%s, %s)", tc.source, r.namespace, r.providerType, tc.namespace, tc.providerType)
			}

			if baseURL := r.api.(*tfregistry.Client).BaseURL.String(); baseURL != tc.baseURL {
				t.Errorf("NewTFRegistryProviderRelease() with source = %s returns BaseURL = %s, but want = %s", tc.source, baseURL, tc.baseURL)
			}
		}
	}
}

func TestTFRegistryModuleReleaseListReleases(t *testing.T) {
	discovered := time.Date(2026, 11, 25, 14, 57, 26, 866042160, time.UTC)
	cases := []struct {
		client *mockTFRegistryClient
		want   []ReleaseInfo
		ok     bool
	}{
		{
			client: &mockTFRegistryClient{
				moduleRes: &tfregistry.ListModuleVersionsResponse{
					Modules: []tfregistry.ModuleVersions{
						{
							Versions: []tfregistry.ModuleVersion{
								{Version: "0.3.0", Discovered: &discovered},
								{Version: "0.2.0"},
							},
						},
					},
				},
				err: nil,
			},
			want: []ReleaseInfo{{Version: "0.3.0", ReleasedAt: &discovered}, {Version: "0.2.0"}},
			ok:   true,
		},
		{
			client: &mockTFRegistryClient{
				moduleRes: &tfregistry.ListModuleVersionsResponse{},
				err:       nil,
			},
			want: []ReleaseInfo{},
			ok:   true,
		},
		{
			client: &mockTFRegistryClient{
				moduleRes: &tfregistry.ListModuleVersionsResponse{
					Modules: []tfregistry.ModuleVersions{
						{
							Versions: []tfregistry.ModuleVersion{
								{Version: "0.3.0"},
								{Version: "0.2.0"},
								{Version: "0.1.0"},
							},
						},
					},
				},
				err: nil,
			},
			want: []ReleaseInfo{{Version: "0.3.0"}, {Version: "0.2.0"}, {Version: "0.1.0"}},
			ok:   true,
		},
		{
			client: &mockTFRegistryClient{
				moduleRes: nil,
				err:       errors.New(`unexpected HTTP Status Code: 404`),
			},
			want: nil,
			ok:   false,
		},
	}

	source := "hoge/fuga/piyo"
	for _, tc := range cases {
		config := tfregistry.Config{}
		r, err := NewTFRegistryModuleRelease(source, config)
		if err != nil {
			t.Fatalf("failed to NewTFRegistryModuleRelease(%s, %#v): %s", source, config, err)
		}
		r.(*TFRegistryModuleRelease).api = tc.client

		got, err := r.ListReleases(context.Background())

		if tc.ok && err != nil {
			t.Errorf("(*TFRegistryModuleRelease).ListReleases() with r = %s returns unexpected err: %+v", spew.Sdump(r), err)
		}

		if !tc.ok && err == nil {
			t.Errorf("(*TFRegistryModuleRelease).ListReleases() with r = %s expects to return an error, but no error", spew.Sdump(r))
		}

		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("(*TFRegistryModuleRelease).ListReleases() with r = %s returns %s, but want = %s", spew.Sdump(r), spew.Sdump(got), spew.Sdump(tc.want))
		}
	}
}

func TestTFRegistryProviderReleaseListReleases(t *testing.T) {
	discovered := time.Date(2026, 5, 13, 9, 26, 44, 792889269, time.UTC)
	cases := []struct {
		client *mockTFRegistryClient
		want   []ReleaseInfo
		ok     bool
	}{
		{
			client: &mockTFRegistryClient{
				providerRes: &tfregistry.ListProviderVersionsResponse{
					Versions: []tfregistry.ProviderVersion{
						{Version: "0.3.0", Discovered: &discovered},
						{Version: "0.2.0"},
					},
				},
				err: nil,
			},
			want: []ReleaseInfo{{Version: "0.3.0", ReleasedAt: &discovered}, {Version: "0.2.0"}},
			ok:   true,
		},
		{
			client: &mockTFRegistryClient{
				providerRes: &tfregistry.ListProviderVersionsResponse{
					Versions: []tfregistry.ProviderVersion{
						{Version: "0.3.0"},
						{Version: "0.2.0"},
						{Version: "0.1.0"},
					},
				},
				err: nil,
			},
			want: []ReleaseInfo{{Version: "0.3.0"}, {Version: "0.2.0"}, {Version: "0.1.0"}},
			ok:   true,
		},
		{
			client: &mockTFRegistryClient{
				providerRes: nil,
				err:         errors.New(`unexpected HTTP Status Code: 404`),
			},
			want: nil,
			ok:   false,
		},
	}

	source := "hoge/piyo"
	for _, tc := range cases {
		config := tfregistry.Config{}
		r, err := NewTFRegistryProviderRelease(source, config)
		if err != nil {
			t.Fatalf("failed to NewTFRegistryProviderRelease(%s, %#v): %s", source, config, err)
		}
		r.(*TFRegistryProviderRelease).api = tc.client

		got, err := r.ListReleases(context.Background())

		if tc.ok && err != nil {
			t.Errorf("(*NewTFRegistryProviderRelease).ListReleases() with r = %s returns unexpected err: %+v", spew.Sdump(r), err)
		}

		if !tc.ok && err == nil {
			t.Errorf("(*NewTFRegistryProviderRelease).ListReleases() with r = %s expects to return an error, but no error", spew.Sdump(r))
		}

		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("(*NewTFRegistryProviderRelease).ListReleases() with r = %s returns %s, but want = %s", spew.Sdump(r), spew.Sdump(got), spew.Sdump(tc.want))
		}
	}
}

func TestTFRegistryModuleReleaseResolveReleaseDate(t *testing.T) {
	testTFRegistryReleaseResolveReleaseDate(t, func(t *testing.T, client *mockTFRegistryClient) Release {
		source := "hoge/fuga/piyo"
		config := tfregistry.Config{}
		r, err := NewTFRegistryModuleRelease(source, config)
		if err != nil {
			t.Fatalf("failed to NewTFRegistryModuleRelease(%s, %#v): %s", source, config, err)
		}
		r.(*TFRegistryModuleRelease).api = client
		return r
	})
}

func TestTFRegistryProviderReleaseResolveReleaseDate(t *testing.T) {
	testTFRegistryReleaseResolveReleaseDate(t, func(t *testing.T, client *mockTFRegistryClient) Release {
		source := "hoge/piyo"
		config := tfregistry.Config{}
		r, err := NewTFRegistryProviderRelease(source, config)
		if err != nil {
			t.Fatalf("failed to NewTFRegistryProviderRelease(%s, %#v): %s", source, config, err)
		}
		r.(*TFRegistryProviderRelease).api = client
		return r
	})
}

// testTFRegistryReleaseResolveReleaseDate tests ResolveReleaseDate for both
// TFRegistryModuleRelease and TFRegistryProviderRelease, because they should
// behave in the same way.
func testTFRegistryReleaseResolveReleaseDate(t *testing.T, newRelease func(t *testing.T, client *mockTFRegistryClient) Release) {
	discovered := time.Date(2026, 4, 21, 0, 0, 0, 0, time.UTC)
	publishedAt := []time.Time{
		time.Date(2026, 9, 10, 15, 58, 55, 0, time.UTC),
		time.Date(2022, 3, 16, 15, 33, 8, 0, time.UTC),
	}
	// newClient returns a new mock client with given versions in the list response.
	newClient := func(versions map[string]*time.Time) *mockTFRegistryClient {
		moduleVersions := []tfregistry.ModuleVersion{}
		providerVersions := []tfregistry.ProviderVersion{}
		for v, d := range versions {
			moduleVersions = append(moduleVersions, tfregistry.ModuleVersion{Version: v, Discovered: d})
			providerVersions = append(providerVersions, tfregistry.ProviderVersion{Version: v, Discovered: d})
		}
		return &mockTFRegistryClient{
			moduleRes: &tfregistry.ListModuleVersionsResponse{
				Modules: []tfregistry.ModuleVersions{{Versions: moduleVersions}},
			},
			providerRes: &tfregistry.ListProviderVersionsResponse{Versions: providerVersions},
			moduleV2Res: &tfregistry.ListModuleVersionsV2Response{
				Versions: []tfregistry.ModuleVersionV2{
					{Version: "0.3.0", PublishedAt: &publishedAt[0]},
					{Version: "0.2.0", PublishedAt: &publishedAt[1]},
					{Version: "0.1.0", PublishedAt: nil},
				},
			},
			providerV2Res: &tfregistry.ListProviderVersionsV2Response{
				Versions: []tfregistry.ProviderVersionV2{
					{Version: "0.3.0", PublishedAt: &publishedAt[0]},
					{Version: "0.2.0", PublishedAt: &publishedAt[1]},
					{Version: "0.1.0", PublishedAt: nil},
				},
			},
		}
	}

	t.Run("resolve from v2 API only once", func(t *testing.T) {
		client := newClient(map[string]*time.Time{"0.3.0": nil, "0.2.0": nil, "0.1.0": nil, "0.0.1": nil})
		r := newRelease(t, client)
		if _, err := r.ListReleases(context.Background()); err != nil {
			t.Fatalf("failed to ListReleases: %s", err)
		}

		cases := []struct {
			version string
			want    *time.Time
		}{
			{version: "0.3.0", want: &publishedAt[0]},
			{version: "0.2.0", want: &publishedAt[1]},
			// published-at is missing in the v2 response.
			{version: "0.1.0", want: nil},
			// the version is missing in the v2 response.
			{version: "0.0.1", want: nil},
		}
		for _, tc := range cases {
			got, err := r.(ReleaseDateResolver).ResolveReleaseDate(context.Background(), tc.version)
			if err != nil {
				t.Fatalf("unexpected err for version = %s: %s", tc.version, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("version = %s, got = %v, but want = %v", tc.version, got, tc.want)
			}
		}

		if client.v2Calls != 1 {
			t.Errorf("got v2Calls = %d, but want = 1", client.v2Calls)
		}
	})

	t.Run("v2 API is not called if the list response has release dates", func(t *testing.T) {
		// 0.2.0 is a data gap in a registry which returns release dates.
		client := newClient(map[string]*time.Time{"0.3.0": &discovered, "0.2.0": nil})
		r := newRelease(t, client)
		if _, err := r.ListReleases(context.Background()); err != nil {
			t.Fatalf("failed to ListReleases: %s", err)
		}

		got, err := r.(ReleaseDateResolver).ResolveReleaseDate(context.Background(), "0.2.0")
		if err != nil {
			t.Fatalf("unexpected err: %s", err)
		}
		if got != nil {
			t.Errorf("got = %v, but want = nil", got)
		}
		if client.v2Calls != 0 {
			t.Errorf("got v2Calls = %d, but want = 0", client.v2Calls)
		}
	})

	t.Run("v2 API is not supported", func(t *testing.T) {
		client := newClient(map[string]*time.Time{"0.3.0": nil})
		client.v2Err = fmt.Errorf("%w: unexpected HTTP Status Code: 404", tfregistry.ErrV2NotSupported)
		r := newRelease(t, client)

		got, err := r.(ReleaseDateResolver).ResolveReleaseDate(context.Background(), "0.3.0")
		if err == nil {
			t.Fatalf("expects to return an error, but no error. got = %v", got)
		}
		if !errors.Is(err, tfregistry.ErrV2NotSupported) {
			t.Errorf("expects to wrap ErrV2NotSupported, but got = %s", err)
		}
		if !strings.Contains(err.Error(), "the minimum release age is not supported for this registry") {
			t.Errorf("unexpected error message: %s", err)
		}
	})

	t.Run("v2 API error", func(t *testing.T) {
		client := newClient(map[string]*time.Time{"0.3.0": nil})
		client.v2Err = errors.New("unexpected HTTP Status Code: 500")
		r := newRelease(t, client)

		got, err := r.(ReleaseDateResolver).ResolveReleaseDate(context.Background(), "0.3.0")
		if err == nil {
			t.Fatalf("expects to return an error, but no error. got = %v", got)
		}
		if strings.Contains(err.Error(), "not supported") {
			t.Errorf("unexpected error message: %s", err)
		}
	})

	t.Run("List with minimum release age", func(t *testing.T) {
		client := newClient(map[string]*time.Time{"0.3.0": nil, "0.2.0": nil, "0.1.0": nil})
		r := newRelease(t, client)
		now := publishedAt[0].Add(24 * time.Hour)

		got, err := List(context.Background(), r, 5, false, 7*24*time.Hour, now)
		if err != nil {
			t.Fatalf("unexpected err: %s", err)
		}
		want := []string{"0.2.0"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got = %#v, but want = %#v", got, want)
		}
		if client.v2Calls != 1 {
			t.Errorf("got v2Calls = %d, but want = 1", client.v2Calls)
		}

		// The v2 API is not called if the minimum release age is disabled.
		client.v2Calls = 0
		got, err = List(context.Background(), r, 5, false, 0, now)
		if err != nil {
			t.Fatalf("unexpected err: %s", err)
		}
		want = []string{"0.1.0", "0.2.0", "0.3.0"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got = %#v, but want = %#v", got, want)
		}
		if client.v2Calls != 0 {
			t.Errorf("got v2Calls = %d, but want = 0", client.v2Calls)
		}
	})
}
