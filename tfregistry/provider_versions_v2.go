package tfregistry

import (
	"context"
	"fmt"
	"time"
)

// ListProviderVersionsV2Request is a request parameter for ListProviderVersionsV2 API.
type ListProviderVersionsV2Request struct {
	// The user or organization the provider is owned by.
	Namespace string `json:"namespace"`
	// The type name of the provider.
	Type string `json:"type"`
}

// ListProviderVersionsV2Response is a response data for ListProviderVersionsV2 API.
type ListProviderVersionsV2Response struct {
	// Versions is a list of available versions.
	Versions []ProviderVersionV2
}

// ProviderVersionV2 represents a single version of a provider in the v2 API.
type ProviderVersionV2 struct {
	// Version is the version string.
	Version string
	// PublishedAt is the timestamp when the version was published to the registry.
	// It is nil if the registry does not return it.
	PublishedAt *time.Time
}

// ListProviderVersionsV2 returns all versions of a provider with their
// published dates.
// This works only for the public Terraform Registry. It returns an error
// wrapping ErrV2NotSupported if the registry does not implement the v2 API.
func (c *Client) ListProviderVersionsV2(ctx context.Context, req *ListProviderVersionsV2Request) (*ListProviderVersionsV2Response, error) {
	if len(req.Namespace) == 0 {
		return nil, fmt.Errorf("invalid request. Namespace is required. req = %#v", req)
	}
	if len(req.Type) == 0 {
		return nil, fmt.Errorf("invalid request. Type is required. req = %#v", req)
	}

	subPath := fmt.Sprintf("%s%s/%s", providerV2Service, req.Namespace, req.Type)

	attrs, err := c.listVersionsV2(ctx, subPath, "provider-versions")
	if err != nil {
		return nil, err
	}

	versions := make([]ProviderVersionV2, len(attrs))
	for i, a := range attrs {
		versions[i] = ProviderVersionV2(a)
	}

	return &ListProviderVersionsV2Response{Versions: versions}, nil
}
