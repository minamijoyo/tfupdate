package release

import (
	"context"
	"fmt"
	"strings"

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
}

var _ Release = (*TFRegistryModuleRelease)(nil)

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
// release date is not set.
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
	}

	return infos, nil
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
}

var _ Release = (*TFRegistryProviderRelease)(nil)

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
// release date is not set.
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
	}

	return infos, nil
}
