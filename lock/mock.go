package lock

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"

	tfaddr "github.com/hashicorp/terraform-registry-address"
	"github.com/minamijoyo/tfupdate/tfregistry"
)

// mockTFRegistryClient is a mock implementation of tfregistry.API
type mockTFRegistryClient struct {
	metadataRes *tfregistry.ProviderPackageMetadataResponse
	err         error
}

var _ tfregistry.API = (*mockTFRegistryClient)(nil)

func (c *mockTFRegistryClient) ProviderPackageMetadata(_ context.Context, _ *tfregistry.ProviderPackageMetadataRequest) (*tfregistry.ProviderPackageMetadataResponse, error) {
	return c.metadataRes, c.err
}

func (c *mockTFRegistryClient) ListModuleVersions(_ context.Context, _ *tfregistry.ListModuleVersionsRequest) (*tfregistry.ListModuleVersionsResponse, error) {
	return nil, nil // dummy implementation as it's not used in tests
}

func (c *mockTFRegistryClient) ListProviderVersions(_ context.Context, _ *tfregistry.ListProviderVersionsRequest) (*tfregistry.ListProviderVersionsResponse, error) {
	return nil, nil // dummy implementation as it's not used in tests
}

func (c *mockTFRegistryClient) ListModuleVersionsV2(_ context.Context, _ *tfregistry.ListModuleVersionsV2Request) (*tfregistry.ListModuleVersionsV2Response, error) {
	return nil, nil // dummy implementation as it's not used in tests
}

func (c *mockTFRegistryClient) ListProviderVersionsV2(_ context.Context, _ *tfregistry.ListProviderVersionsV2Request) (*tfregistry.ListProviderVersionsV2Response, error) {
	return nil, nil // dummy implementation as it's not used in tests
}

// newMockServer returns a new mock server for testing.
func newMockServer() (*http.ServeMux, *url.URL) {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	mockServerURL, _ := url.Parse(server.URL)
	return mux, mockServerURL
}

// newTestClient returns a new client for testing.
func newTestClient(mockServerURL *url.URL, config tfregistry.Config) *ProviderLockClient {
	config.BaseURL = mockServerURL.String()
	c, _ := NewProviderLockClient(config)
	return c
}

// newMockZipData returns new zip format data for testing.
func newMockZipData(filename string, contents string) ([]byte, error) {
	// create a zip file in memory
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	// create a file in the zip file
	w, err := zw.Create(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create a file in zip: err = %s", err)
	}
	_, err = w.Write([]byte(contents))
	if err != nil {
		return nil, fmt.Errorf("failed to write contents to a file: err = %s", err)
	}

	// zip
	err = zw.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to flush a zip file: err = %s", err)
	}

	return buf.Bytes(), nil
}

// newMockShaSumsData returns a new shaSumsData for testing.
// To ensure that the dummy data can be re-used in other test cases, the
// function really creates a zip file in memory and calculates its sha256sum.
func newMockShaSumsData(name string, version string, platforms []string) ([]byte, error) {
	// terraform-provider-dummy_v3.2.1_x5
	filename := fmt.Sprintf("terraform-provider-%s_v%s_x5", name, version)
	lines := []string{}
	for _, platform := range platforms {
		// dummy_3.2.1_darwin_arm64
		contents := fmt.Sprintf("%s_%s_%s", name, version, platform)

		// create a zip file in memory.
		zipData, err := newMockZipData(filename, contents)
		if err != nil {
			return nil, fmt.Errorf("failed to create a zip file in memory: err = %s", err)
		}
		zh := sha256sumAsHexString(zipData)
		zipFilename := "terraform-provider-" + contents + ".zip"
		line := fmt.Sprintf("%s  %s", zh, zipFilename)
		lines = append(lines, line)
	}

	slices.Sort(lines)
	document := strings.Join(lines, "\n")
	return []byte(document), nil
}

// newMockProviderDownloadResponse returns a new ProviderDownloadResponse for testing.
func newMockProviderDownloadResponse(address string, version string, targetPlatform string, allPlatforms []string) (*ProviderDownloadResponse, error) {
	pAddr, err := tfaddr.ParseProviderSource(address)
	if err != nil {
		return nil, fmt.Errorf("failed to parse provider address: %s", address)
	}
	name := pAddr.Type
	// create a zip file in memory.
	zipDataFilename := fmt.Sprintf("terraform-provider-%s_v%s_x5", name, version)
	zipDataContents := fmt.Sprintf("%s_%s_%s", name, version, targetPlatform)
	zipData, err := newMockZipData(zipDataFilename, zipDataContents)
	if err != nil {
		return nil, fmt.Errorf("failed to create a zip file in memory: err = %s", err)
	}
	// create a valid dummy shaSumsData.
	shaSumsData, err := newMockShaSumsData(name, version, allPlatforms)
	if err != nil {
		return nil, fmt.Errorf("failed to create a shaSumsData: err = %s", err)
	}
	filename := fmt.Sprintf("terraform-provider-%s_%s_%s.zip", name, version, targetPlatform)
	return &ProviderDownloadResponse{
		filename:    filename,
		zipData:     zipData,
		shaSumsData: shaSumsData,
	}, nil
}

func newMockProviderPackageMetadataResponse() *ProviderPackageMetadataResponse {
	res := &ProviderPackageMetadataResponse{
		Filename:    "terraform-provider-dummy_3.2.1_darwin_arm64.zip",
		DownloadURL: "https://github.com/opentofu/terraform-provider-dummy/releases/download/v3.2.1/terraform-provider-dummy_3.2.1_darwin_arm64.zip",
		SHASum:      "",
		SHASumsURL:  "https://github.com/opentofu/terraform-provider-dummy/releases/download/v3.2.1/terraform-provider-dummy_3.2.1_SHA256SUMS",
		Packages: map[string]tfregistry.Package{
			"darwin_arm64": {
				Hashes: []string{
					"zh:5622a0fd03420ed1fa83a1a6e90b65fbe34bc74c251b3b47048f14217e93b086",
					"h1:3323G20HW9PA9ONrL6CdQCdCFe6y94kXeOTprq+Zu+w=",
				},
			},
			"darwin_amd64": {
				Hashes: []string{
					"zh:fc5bbdd0a1bd6715b9afddf3aba6acc494425d77015c19579b9a9fa950e532b2",
					"h1:63My0EuWIYHWVwWOxmxWwgrfx+58Tz+nTduelaCCAfs=",
				},
			},
			"linux_amd64": {
				Hashes: []string{
					"zh:c5f0a44e3a3795cb3ee0abb0076097c738294c241f74c145dfb50f2b9fd71fd2",
					"h1:2zotrPRAjGZZMkjJGBGLnIbG+sqhQN30sbwqSDECQFQ=",
				},
			},
			"windows_amd64": {
				Hashes: []string{
					"zh:8b75ff41191a7fe6c5d9129ed19a01eacde5a3797b48b738eefa21f5330c081e",
					"h1:PwmSfP1Tb8io64qqCx9AExzIqnHiZ/ER2l8qVhEEKdw=",
				},
			},
		},
	}

	return res
}

// newMockProviderDownloadResponses returns a new list of ProviderDownloadResponse for testing.
func newMockProviderDownloadResponses(address string, version string, targetPlatforms []string, allPlatforms []string) ([]*ProviderDownloadResponse, error) {
	responses := []*ProviderDownloadResponse{}
	for _, targetPlatform := range targetPlatforms {
		res, err := newMockProviderDownloadResponse(address, version, targetPlatform, allPlatforms)
		if err != nil {
			return nil, err
		}
		responses = append(responses, res)
	}

	return responses, nil
}

// NewMockIndex does not call the real API but returns preset mock provider version metadata.
func NewMockIndex(pvs []*ProviderVersion) Index {
	i := &index{
		providers: make(map[string]*providerIndex),
		papi:      nil,
	}
	for _, pv := range pvs {
		pi, ok := i.providers[pv.address]
		if !ok {
			pi = newProviderIndex(pv.address, i.papi)
			i.providers[pv.address] = pi
		}
		pi.versions[pv.version] = pv
	}

	return i
}

// NewMockProviderVersion returns a mocked ProviderVersion for testing.
// This is actually a setter to all private fields, but should not be used
// except for generating test data from outside the package.
func NewMockProviderVersion(address string, version string, platforms []string, h1Hashes map[string]string, zhHashes map[string]string) *ProviderVersion {
	return &ProviderVersion{
		address:   address,
		version:   version,
		platforms: platforms,
		h1Hashes:  h1Hashes,
		zhHashes:  zhHashes,
	}
}
