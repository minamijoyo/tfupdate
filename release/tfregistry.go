package release

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/minamijoyo/tfupdate/tfregistry"
)

// TFRegistryModuleRelease is a release implementation which provides version information with TFRegistryModule Release.
type TFRegistryModuleRelease struct {
	// api is an instance of tfregistry.API interface.
	// It can be replaced for testing.
	api tfregistry.API

	// namespace is a user name which owns the module.
	namespace string

	// name is a name of the module.
	name string

	// provider is a name of the provider.
	provider string

	// dates resolves release dates which are not included in the list response.
	dates tfregistryReleaseDates
}

var _ Release = (*TFRegistryModuleRelease)(nil)
var _ ReleaseDateResolver = (*TFRegistryModuleRelease)(nil)

// NewTFRegistryModuleRelease is a factory method which returns a TFRegistryModuleRelease instance.
func NewTFRegistryModuleRelease(source string, config tfregistry.Config) (Release, error) {
	s := strings.Split(source, "/")

	switch len(s) {
	case 3:
		// NAMESPACE/NAME/PROVIDER
	case 4:
		// HOSTNAME/NAMESPACE/NAME/PROVIDER
		config.BaseURL = fmt.Sprintf("https://%s/", s[0])
		s = s[1:]
	default:
		return nil, fmt.Errorf("failed to parse source: %s", source)
	}

	client, err := tfregistry.NewClient(config)
	if err != nil {
		return nil, err
	}

	return &TFRegistryModuleRelease{
		api:       client,
		namespace: s[0],
		name:      s[1],
		provider:  s[2],
	}, nil
}

// ListReleases returns an unsorted list of all releases, including pre-releases.
// The release date is the time when the registry first indexed the version.
// It is returned only by the OpenTofu Registry. For other registries, the
// release date is not set here and can be resolved by ResolveReleaseDate.
func (r *TFRegistryModuleRelease) ListReleases(ctx context.Context) ([]ReleaseInfo, error) {
	req := &tfregistry.ListModuleVersionsRequest{
		Namespace: r.namespace,
		Name:      r.name,
		Provider:  r.provider,
	}

	response, err := r.api.ListModuleVersions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get a list of versions for %s/%s/%s: %s", r.namespace, r.name, r.provider, err)
	}

	// Extract versions from the response
	if len(response.Modules) == 0 {
		return []ReleaseInfo{}, nil
	}

	infos := []ReleaseInfo{}
	for _, version := range response.Modules[0].Versions {
		infos = append(infos, ReleaseInfo{Version: version.Version, ReleasedAt: version.Discovered})
		r.dates.observe(version.Discovered)
	}

	return infos, nil
}

// ResolveReleaseDate returns the release date of a given version.
// The release date is the time when the version was published to the registry.
// It is fetched from the v2 API of the public Terraform Registry on the first
// call. Note that it can be later than the actual release date, because the
// registry seems to update it when re-indexing the version.
func (r *TFRegistryModuleRelease) ResolveReleaseDate(ctx context.Context, version string) (*time.Time, error) {
	return r.dates.resolve(version, func() (map[string]time.Time, error) {
		req := &tfregistry.ListModuleVersionsV2Request{
			Namespace: r.namespace,
			Name:      r.name,
			Provider:  r.provider,
		}

		response, err := r.api.ListModuleVersionsV2(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to get release dates for %s/%s/%s: %w", r.namespace, r.name, r.provider, err)
		}

		dates := make(map[string]time.Time, len(response.Versions))
		for _, v := range response.Versions {
			if v.PublishedAt != nil {
				dates[v.Version] = *v.PublishedAt
			}
		}
		return dates, nil
	})
}

// TFRegistryProviderRelease is a release implementation which provides version information with TFRegistryProvider Release.
type TFRegistryProviderRelease struct {
	// api is an instance of tfregistry.API interface.
	// It can be replaced for testing.
	api tfregistry.API

	// The user or organization the provider is owned by.
	namespace string

	// The type name of the provider.
	providerType string

	// dates resolves release dates which are not included in the list response.
	dates tfregistryReleaseDates
}

var _ Release = (*TFRegistryProviderRelease)(nil)
var _ ReleaseDateResolver = (*TFRegistryProviderRelease)(nil)

// NewTFRegistryProviderRelease is a factory method which returns a TFRegistryProviderRelease instance.
func NewTFRegistryProviderRelease(source string, config tfregistry.Config) (Release, error) {
	s := strings.Split(source, "/")

	switch len(s) {
	case 2:
		// NAMESPACE/TYPE
	case 3:
		// HOSTNAME/NAMESPACE/TYPE
		config.BaseURL = fmt.Sprintf("https://%s/", s[0])
		s = s[1:]
	default:
		return nil, fmt.Errorf("failed to parse source: %s", source)
	}

	client, err := tfregistry.NewClient(config)
	if err != nil {
		return nil, err
	}

	return &TFRegistryProviderRelease{
		api:          client,
		namespace:    s[0],
		providerType: s[1],
	}, nil
}

// ListReleases returns an unsorted list of all releases, including pre-releases.
// The release date is the time when the registry first indexed the version.
// It is returned only by the OpenTofu Registry. For other registries, the
// release date is not set here and can be resolved by ResolveReleaseDate.
func (r *TFRegistryProviderRelease) ListReleases(ctx context.Context) ([]ReleaseInfo, error) {
	req := &tfregistry.ListProviderVersionsRequest{
		Namespace: r.namespace,
		Type:      r.providerType,
	}

	response, err := r.api.ListProviderVersions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get a list of versions for %s/%s: %s", r.namespace, r.providerType, err)
	}

	// Extract versions from the response
	infos := []ReleaseInfo{}
	for _, version := range response.Versions {
		infos = append(infos, ReleaseInfo{Version: version.Version, ReleasedAt: version.Discovered})
		r.dates.observe(version.Discovered)
	}

	return infos, nil
}

// ResolveReleaseDate returns the release date of a given version.
// The release date is the time when the version was published to the registry.
// It is fetched from the v2 API of the public Terraform Registry on the first
// call.
func (r *TFRegistryProviderRelease) ResolveReleaseDate(ctx context.Context, version string) (*time.Time, error) {
	return r.dates.resolve(version, func() (map[string]time.Time, error) {
		req := &tfregistry.ListProviderVersionsV2Request{
			Namespace: r.namespace,
			Type:      r.providerType,
		}

		response, err := r.api.ListProviderVersionsV2(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to get release dates for %s/%s: %w", r.namespace, r.providerType, err)
		}

		dates := make(map[string]time.Time, len(response.Versions))
		for _, v := range response.Versions {
			if v.PublishedAt != nil {
				dates[v.Version] = *v.PublishedAt
			}
		}
		return dates, nil
	})
}

// tfregistryReleaseDates resolves release dates which are not included in the
// list response of the registry.
//
// There are two types of registries. The OpenTofu Registry returns release
// dates in the list response, so we don't need any additional request. The
// public Terraform Registry doesn't, but we can get them from its v2 API with
// a single request. We detect the type from the list response, not from the
// hostname of the registry.
//
// It is not safe for concurrent use.
type tfregistryReleaseDates struct {
	// inList is a flag which indicates that the registry returns release dates
	// in the list response.
	inList bool

	// cache is a map of raw version strings to release dates fetched from the
	// v2 API. It is nil until fetched.
	cache map[string]time.Time
}

// observe records whether the list response contains a release date.
func (d *tfregistryReleaseDates) observe(releasedAt *time.Time) {
	if releasedAt != nil {
		d.inList = true
	}
}

// resolve returns the release date of a given version.
// A given fetch function is called only once on the first call and the result
// is cached. It returns (nil, nil) if the date is unknown for this version.
func (d *tfregistryReleaseDates) resolve(version string, fetch func() (map[string]time.Time, error)) (*time.Time, error) {
	if d.inList {
		// The registry returns release dates in the list response, but the
		// date for this version is missing. It is a data gap of the version
		// and the v2 API is not available for such a registry.
		return nil, nil
	}

	if d.cache == nil {
		dates, err := fetch()
		if err != nil {
			if errors.Is(err, tfregistry.ErrV2NotSupported) {
				return nil, fmt.Errorf("the registry does not provide release dates, so the minimum release age is not supported for this registry: %w", err)
			}
			return nil, err
		}
		d.cache = dates
	}

	releasedAt, ok := d.cache[version]
	if !ok {
		return nil, nil
	}
	return &releasedAt, nil
}
