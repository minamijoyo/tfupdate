package tfregistry

import (
	"context"
	"fmt"
	"time"
)

// ListModuleVersionsV2Request is a request parameter for the ListModuleVersionsV2 API.
type ListModuleVersionsV2Request struct {
	// The user or organization the module is owned by.
	Namespace string `json:"namespace"`
	// The name of the module.
	Name string `json:"name"`
	// The name of the provider.
	Provider string `json:"provider"`
}

// ListModuleVersionsV2Response is a response data for the ListModuleVersionsV2 API.
type ListModuleVersionsV2Response struct {
	// Versions is a list of available versions.
	Versions []ModuleVersionV2
}

// ModuleVersionV2 represents a single version of a module in the v2 API.
type ModuleVersionV2 struct {
	// Version is the version string.
	Version string
	// PublishedAt is the timestamp when the version was published to the registry.
	// It is nil if the registry does not return it.
	PublishedAt *time.Time
}

// ListModuleVersionsV2 returns all versions of a module for a single provider
// with their published dates.
// This works only for the public Terraform Registry. It returns an error
// wrapping ErrV2NotSupported if the registry does not implement the v2 API.
func (c *Client) ListModuleVersionsV2(ctx context.Context, req *ListModuleVersionsV2Request) (*ListModuleVersionsV2Response, error) {
	if len(req.Namespace) == 0 {
		return nil, fmt.Errorf("invalid request. Namespace is required. req = %#v", req)
	}
	if len(req.Name) == 0 {
		return nil, fmt.Errorf("invalid request. Name is required. req = %#v", req)
	}
	if len(req.Provider) == 0 {
		return nil, fmt.Errorf("invalid request. Provider is required. req = %#v", req)
	}

	subPath := fmt.Sprintf("%s%s/%s/%s", moduleV2Service, req.Namespace, req.Name, req.Provider)

	attrs, err := c.listVersionsV2(ctx, subPath, "module-versions")
	if err != nil {
		return nil, err
	}

	versions := make([]ModuleVersionV2, len(attrs))
	for i, a := range attrs {
		versions[i] = ModuleVersionV2(a)
	}

	return &ListModuleVersionsV2Response{Versions: versions}, nil
}
