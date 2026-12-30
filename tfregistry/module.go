package tfregistry

import (
	"context"
)

const (
	// moduleV1Service is a sub path of module v1 service endpoint.
	// The service discovery protocol is not implemented for now.
	// https://www.terraform.io/docs/internals/remote-service-discovery.html
	//
	// Include slashes for later implementation of service discovery.
	// curl https://registry.terraform.io/.well-known/terraform.json
	// {"modules.v1":"/v1/modules/","providers.v1":"/v1/providers/"}
	moduleV1Service = "/v1/modules/"

	// moduleV2Service is a sub path of module v2 service endpoint.
	// The v2 API is not a part of the module registry protocol.
	// See ModuleV2API for details.
	moduleV2Service = "/v2/modules/"
)

// ModuleV1API is an interface for the module v1 service.
type ModuleV1API interface {
	// ListModuleVersions returns all versions of a module for a single provider.
	// This works for both Terraform and OpenTofu registries.
	// https://developer.hashicorp.com/terraform/registry/api-docs#list-available-versions-for-a-specific-module
	// https://opentofu.org/docs/internals/module-registry-protocol/#list-available-versions-for-a-specific-module
	ListModuleVersions(ctx context.Context, req *ListModuleVersionsRequest) (*ListModuleVersionsResponse, error)
}

// ModuleV2API is an interface for the module v2 service.
// Note that the v2 API is not a part of the module registry protocol. It is
// an undocumented API specific to the public Terraform Registry, which is used
// by its web UI. The OpenTofu Registry does not implement it.
type ModuleV2API interface {
	// ListModuleVersionsV2 returns all versions of a module for a single
	// provider with their published dates.
	// This works only for the public Terraform Registry.
	ListModuleVersionsV2(ctx context.Context, req *ListModuleVersionsV2Request) (*ListModuleVersionsV2Response, error)
}
