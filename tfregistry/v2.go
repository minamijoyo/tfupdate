package tfregistry

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"
)

// ErrV2NotSupported is returned when the registry does not implement the v2 API.
// The v2 API is specific to the public Terraform Registry.
var ErrV2NotSupported = errors.New("the registry does not support the v2 API")

// v2Response is a response data for the v2 API in the JSON:API format.
// We define only the fields we need.
type v2Response struct {
	// Included is a list of resources related to the primary data.
	Included []v2Resource `json:"included"`
}

// v2Resource represents a resource object in the JSON:API format.
type v2Resource struct {
	// Type is a type of resource. e.g. provider-versions
	Type string `json:"type"`
	// Attributes is a set of attributes of the resource.
	Attributes v2VersionAttributes `json:"attributes"`
}

// v2VersionAttributes represents attributes of a provider or module version.
type v2VersionAttributes struct {
	// Version is the version string.
	Version string `json:"version"`
	// PublishedAt is the timestamp when the version was published to the registry.
	PublishedAt *time.Time `json:"published-at"`
}

// listVersionsV2 gets a provider or module from the v2 API with all of its
// versions included, and returns attributes of the versions.
// The resourceType is a type of included resources to be extracted.
// e.g. provider-versions
func (c *Client) listVersionsV2(ctx context.Context, subPath string, resourceType string) ([]v2VersionAttributes, error) {
	httpRequest, err := c.newRequest(ctx, "GET", subPath, nil)
	if err != nil {
		return nil, err
	}
	// The newRequest only builds a path, so we set a query string here.
	httpRequest.URL.RawQuery = url.Values{"include": []string{resourceType}}.Encode()

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to HTTP Request: err = %s, req = %#v", err, httpRequest)
	}

	if httpResponse.StatusCode != 200 {
		httpResponse.Body.Close()
		if httpResponse.StatusCode == 404 {
			// We cannot distinguish whether the registry does not implement
			// the v2 API or the requested resource does not exist.
			return nil, fmt.Errorf("%w: unexpected HTTP Status Code: %d", ErrV2NotSupported, httpResponse.StatusCode)
		}
		return nil, fmt.Errorf("unexpected HTTP Status Code: %d", httpResponse.StatusCode)
	}

	var res v2Response
	if err := decodeBody(httpResponse, &res); err != nil {
		return nil, err
	}

	versions := []v2VersionAttributes{}
	for _, resource := range res.Included {
		if resource.Type != resourceType {
			continue
		}
		versions = append(versions, resource.Attributes)
	}

	return versions, nil
}
