// Copyright 2026 The MathWorks, Inc.

package sessiondiscovery_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	filewatchermocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/filewatcher"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	osfacademocks "github.com/matlab/matlab-mcp-server/mocks/facades/osfacade"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNew_HappyPath(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	// Act
	result := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Assert
	require.NotNil(t, result)
}

func TestSessionDiscoverer_FromSessionDetails_HappyPath(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	expectedCertPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")
	expectedPort := "31515"
	expectedAPIKey := "test-api-key"

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      expectedAPIKey,
		"pid":         12345,
	})

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return(expectedCertPEM, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "localhost", result.Details.Host)
	assert.Equal(t, expectedPort, result.Details.Port)
	assert.Equal(t, expectedAPIKey, result.Details.APIKey)
	assert.Equal(t, expectedCertPEM, result.Details.CertificatePEM)
	assert.Empty(t, result.Details.BasePath)
}

func TestSessionDiscoverer_FromSessionDetails_SandboxSession(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        8080,
		"certificate": expectedCertPath,
		"apiKey":      "sandbox-api-key",
		"instanceID":  "yubaba-bathhouse",
		"sessionType": "sandbox",
		"host":        "localhost",
		"basePath":    "/matlab",
		"version":     1,
		"directoryMappings": []map[string]any{
			{"hostPath": "/home/kaonashi/project", "sandboxPath": "/workspace", "mode": "rw"},
			{"hostPath": "/usr/local/MATLAB", "sandboxPath": "/opt/MATLAB", "mode": "ro"},
		},
		"networkAllowList": []string{"mathworks.com", "github.com"},
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.SessionTypeSandbox, result.Details.SessionType)
	assert.Equal(t, "8080", result.Details.Port)
	assert.Equal(t, "/matlab", result.Details.BasePath)
	assert.Equal(t, 1, result.Details.Version)

	require.Len(t, result.Details.DirectoryMappings, 2)
	assert.Equal(t, entities.DirectoryMapping{HostPath: "/home/kaonashi/project", SandboxPath: "/workspace", Mode: "rw"}, result.Details.DirectoryMappings[0])
	assert.Equal(t, entities.DirectoryMapping{HostPath: "/usr/local/MATLAB", SandboxPath: "/opt/MATLAB", Mode: "ro"}, result.Details.DirectoryMappings[1])

	assert.Equal(t, []string{"mathworks.com", "github.com"}, result.Details.NetworkAllowList)
}

func TestSessionDiscoverer_FromSessionDetails_DefaultVersionIs1(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 1, result.Details.Version)
	assert.Empty(t, result.Details.DirectoryMappings)
	assert.Empty(t, result.Details.NetworkAllowList)
}

func TestSessionDiscoverer_FromSessionDetails_BasePathPassedThrough(t *testing.T) {
	// The base path is stored verbatim; normalisation of slashes happens
	// later when the endpoint URL is built via url.JoinPath.
	testCases := []struct {
		name     string
		basePath string
	}{
		{name: "LeadingAndTrailingSlash", basePath: "/matlab/"},
		{name: "NoLeadingSlash", basePath: "proxy/matlab/"},
		{name: "NoTrailingSlash", basePath: "/user/foo"},
		{name: "BareSlash", basePath: "/"},
		{name: "Empty", basePath: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
			defer mockAppDataDirGetter.AssertExpectations(t)

			mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
			defer mockSandboxDataDirGetter.AssertExpectations(t)

			mockOSLayer := &mocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockFilepathLayer := &mocks.MockFilepathLayer{}
			defer mockFilepathLayer.AssertExpectations(t)

			mockWatcherFactory := &mocks.MockFileWatcherFactory{}
			defer mockWatcherFactory.AssertExpectations(t)

			mockPermissionsChecker := &mocks.MockPermissionsChecker{}
			defer mockPermissionsChecker.AssertExpectations(t)

			mockLogger := testutils.NewInspectableLogger()

			expectedCertPath := filepath.Join("path", "to", "cert.pem")
			expectedCertPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")
			expectedPort := "31515"
			expectedAPIKey := "test-api-key"

			sessionJSON := marshallSessionDetails(t, map[string]any{
				"port":        31515,
				"certificate": expectedCertPath,
				"apiKey":      expectedAPIKey,
				"pid":         12345,
				"basePath":    tc.basePath,
			})

			mockPermissionsChecker.EXPECT().
				IsNotWritableByOthers(expectedCertPath, false).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsOwnedByTrustedUser(expectedCertPath).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
				Return(true, nil).
				Once()

			mockOSLayer.EXPECT().
				ReadFile(expectedCertPath).
				Return(expectedCertPEM, nil).
				Once()

			discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

			// Act
			result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "localhost", result.Details.Host)
			assert.Equal(t, expectedPort, result.Details.Port)
			assert.Equal(t, expectedAPIKey, result.Details.APIKey)
			assert.Equal(t, expectedCertPEM, result.Details.CertificatePEM)
			assert.Equal(t, tc.basePath, result.Details.BasePath)
		})
	}
}

func TestSessionDiscoverer_FromSessionDetails_InvalidBasePath(t *testing.T) {
	// A base path carrying a scheme, host, query or fragment could redirect
	// requests away from the local session and must be rejected.
	testCases := []struct {
		name     string
		basePath string
	}{
		{name: "WithScheme", basePath: "https://evil.example.com/matlab/"},
		{name: "WithHost", basePath: "//evil.example.com/matlab/"},
		{name: "WithQuery", basePath: "/matlab/?redirect=evil"},
		{name: "WithFragment", basePath: "/matlab/#frag"},
		{name: "WithDotSegment", basePath: "/matlab/./session/"},
		{name: "WithDotDotSegment", basePath: "/user/alice/../bob/"},
		{name: "WithEncodedDotDotSegment", basePath: "/user/alice/%2e%2e/bob/"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
			defer mockAppDataDirGetter.AssertExpectations(t)

			mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
			defer mockSandboxDataDirGetter.AssertExpectations(t)

			mockOSLayer := &mocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockFilepathLayer := &mocks.MockFilepathLayer{}
			defer mockFilepathLayer.AssertExpectations(t)

			mockWatcherFactory := &mocks.MockFileWatcherFactory{}
			defer mockWatcherFactory.AssertExpectations(t)

			mockPermissionsChecker := &mocks.MockPermissionsChecker{}
			defer mockPermissionsChecker.AssertExpectations(t)

			mockLogger := testutils.NewInspectableLogger()

			expectedCertPath := filepath.Join("path", "to", "cert.pem")
			expectedCertPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

			sessionJSON := marshallSessionDetails(t, map[string]any{
				"port":        31515,
				"certificate": expectedCertPath,
				"apiKey":      "test-api-key",
				"pid":         12345,
				"basePath":    tc.basePath,
			})

			mockPermissionsChecker.EXPECT().
				IsNotWritableByOthers(expectedCertPath, false).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsOwnedByTrustedUser(expectedCertPath).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
				Return(true, nil).
				Once()

			mockOSLayer.EXPECT().
				ReadFile(expectedCertPath).
				Return(expectedCertPEM, nil).
				Once()

			discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

			// Act
			result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

			// Assert
			require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
			assert.Empty(t, result.Details.Host)
		})
	}
}

func TestSessionDiscoverer_FromSessionDetails_LoopbackHostIsAccepted(t *testing.T) {
	testCases := []struct {
		name         string
		host         string
		expectedHost string
	}{
		{name: "Absent", host: "", expectedHost: "localhost"},
		{name: "Localhost", host: "localhost", expectedHost: "localhost"},
		{name: "IPv4Loopback", host: "127.0.0.1", expectedHost: "127.0.0.1"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
			defer mockAppDataDirGetter.AssertExpectations(t)

			mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
			defer mockSandboxDataDirGetter.AssertExpectations(t)

			mockOSLayer := &mocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockFilepathLayer := &mocks.MockFilepathLayer{}
			defer mockFilepathLayer.AssertExpectations(t)

			mockWatcherFactory := &mocks.MockFileWatcherFactory{}
			defer mockWatcherFactory.AssertExpectations(t)

			mockPermissionsChecker := &mocks.MockPermissionsChecker{}
			defer mockPermissionsChecker.AssertExpectations(t)

			mockLogger := testutils.NewInspectableLogger()

			expectedCertPath := filepath.Join("path", "to", "cert.pem")
			certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

			sessionJSON := marshallSessionDetails(t, map[string]any{
				"port":        31515,
				"certificate": expectedCertPath,
				"apiKey":      "test-api-key",
				"pid":         12345,
				"host":        tc.host,
			})

			mockPermissionsChecker.EXPECT().
				IsNotWritableByOthers(expectedCertPath, false).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsOwnedByTrustedUser(expectedCertPath).
				Return(true, nil).
				Once()

			mockPermissionsChecker.EXPECT().
				IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
				Return(true, nil).
				Once()

			mockOSLayer.EXPECT().
				ReadFile(expectedCertPath).
				Return(certPEM, nil).
				Once()

			discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

			// Act
			result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.expectedHost, result.Details.Host)
		})
	}
}

func TestSessionDiscoverer_FromSessionDetails_NonLoopbackHostIsRejected(t *testing.T) {
	// A host other than a loopback name in MATLAB's certificate could send the API key and
	// the code off the machine. The certificate must not be read for such a session.
	testCases := []struct {
		name string
		host string
	}{
		{name: "RemoteName", host: "evil.example.com"},
		{name: "LocalhostPrefixedName", host: "localhost.evil.example.com"},
		{name: "PrivateIPv4", host: "192.168.1.10"},
		{name: "OtherIPv4Loopback", host: "127.0.0.2"},
		{name: "IPv6Loopback", host: "::1"},
		{name: "BracketedIPv6Loopback", host: "[::1]"},
		{name: "HostWithPort", host: "localhost:8080"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
			defer mockAppDataDirGetter.AssertExpectations(t)

			mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
			defer mockSandboxDataDirGetter.AssertExpectations(t)

			mockOSLayer := &mocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockFilepathLayer := &mocks.MockFilepathLayer{}
			defer mockFilepathLayer.AssertExpectations(t)

			mockWatcherFactory := &mocks.MockFileWatcherFactory{}
			defer mockWatcherFactory.AssertExpectations(t)

			mockPermissionsChecker := &mocks.MockPermissionsChecker{}
			defer mockPermissionsChecker.AssertExpectations(t)

			mockLogger := testutils.NewInspectableLogger()

			sessionJSON := marshallSessionDetails(t, map[string]any{
				"port":        31515,
				"certificate": filepath.Join("path", "to", "cert.pem"),
				"apiKey":      "test-api-key",
				"pid":         12345,
				"host":        tc.host,
			})

			discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

			// Act
			result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

			// Assert
			require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
			require.ErrorContains(t, err, "host")
			assert.Empty(t, result.Details.Host)
		})
	}
}

func TestSessionDiscoverer_FromSessionDetails_InvalidJSON(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	invalidJSON := []byte("not valid json")

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, invalidJSON)

	// Assert
	require.Error(t, err)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_MissingPort(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"certificate": "cert.pem",
		"apiKey":      "key",
		"pid":         100,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_PortNotANumber(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := []byte(`{"port":"not-a-number","certificate":"cert.pem","apiKey":"key","pid":100}`)

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.Error(t, err)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_PortNotAnInt(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := []byte(`{"port":"1.5","certificate":"cert.pem","apiKey":"key","pid":100}`)

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.Error(t, err)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_PortBelowRange(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        0,
		"certificate": filepath.Join("path", "to", "cert.pem"),
		"apiKey":      "key",
		"pid":         100,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_PortAboveRange(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        65536,
		"certificate": filepath.Join("path", "to", "cert.pem"),
		"apiKey":      "key",
		"pid":         100,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_EmptyAPIKey(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": "",
		"apiKey":      "",
		"pid":         100,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_CertificateReadError(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedError := assert.AnError

	expectedCertPath := filepath.Join("path", "to", "cert.pem")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "key",
		"pid":         100,
	})

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return(nil, expectedError).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_EmptyCertificatePEM(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-api-key",
		"pid":         100,
	})

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte(""), nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_ConnectionTypeDefault(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.ConnectionTypeEmbeddedConnector, result.Details.ConnectionType)
}

func TestSessionDiscoverer_FromSessionDetails_MatlabProxyConnectionTypeAccepted(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":           8080,
		"certificate":    expectedCertPath,
		"apiKey":         "sandbox-api-key",
		"instanceID":     "yubaba-bathhouse",
		"basePath":       "/matlab",
		"connectionType": "matlab-proxy",
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.ConnectionTypeMATLABProxy, result.Details.ConnectionType)
	assert.Equal(t, "localhost", result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_InvalidConnectionType(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":           31515,
		"apiKey":         "test-key",
		"pid":            12345,
		"connectionType": "bogus",
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_MissingCertificate(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": "",
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_DiscoverSessions_HappyPath(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	expectedModTime := time.Date(2026, 7, 8, 14, 30, 0, 0, time.UTC)
	expectedCertPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")
	expectedPort := 31515
	expectedAPIKey := "test-api-key"

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        expectedPort,
		"certificate": expectedCertPath,
		"apiKey":      expectedAPIKey,
		"pid":         12345,
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	expectedSessionFile := filepath.Join(expectedV1Dir, "sessionDetails.json")
	expectedGlobPattern := filepath.Join(expectedV1Dir, "*.json")

	mockFilepathLayer.EXPECT().
		Glob(expectedGlobPattern).
		Return([]string{expectedSessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedSessionFile).
		Return(sessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return(expectedCertPEM, nil).
		Once()

	mockOSLayer.EXPECT().
		Stat(expectedSessionFile).
		Return(mockFileInfo, nil).
		Once()

	mockFileInfo.EXPECT().
		ModTime().
		Return(expectedModTime).
		Once()

	mockWatcherFactory.EXPECT().
		New(expectedSessionFile).
		Return(mockWatcher).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSessionFile).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	require.Len(t, sessions, 1)
	assert.Equal(t, "localhost", sessions[0].Details.Host)
	assert.Equal(t, fmt.Sprintf("%d", expectedPort), sessions[0].Details.Port)
	assert.Equal(t, expectedAPIKey, sessions[0].Details.APIKey)
	assert.Equal(t, expectedCertPEM, sessions[0].Details.CertificatePEM)
	assert.Equal(t, expectedModTime, sessions[0].Details.ModifiedTime)
}

func TestSessionDiscoverer_DiscoverSessions_AppDataDirError(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedError := assert.AnError

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return("", expectedError).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", expectedError).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	assert.Empty(t, sessions)
	assert.Len(t, mockLogger.DebugLogs(), 1)
}

func TestSessionDiscoverer_DiscoverSessions_NoSessionFiles(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	expectedGlobPattern := filepath.Join(expectedV1Dir, "*.json")
	mockFilepathLayer.EXPECT().
		Glob(expectedGlobPattern).
		Return(nil, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	assert.Empty(t, sessions)
}

func TestSessionDiscoverer_DiscoverSessions_InvalidJSON(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	expectedSessionFile := filepath.Join(expectedV1Dir, "sessionDetails.json")
	expectedGlobPattern := filepath.Join(expectedV1Dir, "*.json")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(expectedGlobPattern).
		Return([]string{expectedSessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedSessionFile).
		Return([]byte("not valid json"), nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSessionFile).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	assert.Empty(t, sessions)
	assert.Contains(t, mockLogger.WarnLogs(), "Skipping invalid session file")
}

func TestSessionDiscoverer_DiscoverSessions_InvalidPort(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	expectedSessionFile := filepath.Join(expectedV1Dir, "sessionDetails.json")
	expectedGlobPattern := filepath.Join(expectedV1Dir, "*.json")

	sessionJSON := []byte(`{"port":"not-a-number","certificate":"cert.pem","apiKey":"key","pid":100}`)

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(expectedGlobPattern).
		Return([]string{expectedSessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedSessionFile).
		Return(sessionJSON, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSessionFile).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	assert.Empty(t, sessions)
	assert.Contains(t, mockLogger.WarnLogs(), "Skipping invalid session file")
}

func TestSessionDiscoverer_DiscoverSessions_CertificateReadError(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedError := assert.AnError

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	expectedSessionFile := filepath.Join(expectedV1Dir, "sessionDetails.json")
	expectedGlobPattern := filepath.Join(expectedV1Dir, "*.json")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "key",
		"pid":         100,
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", expectedError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(expectedGlobPattern).
		Return([]string{expectedSessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedSessionFile).
		Return(sessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return(nil, expectedError).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSessionFile).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	assert.Empty(t, sessions)
	assert.Contains(t, mockLogger.WarnLogs(), "Skipping invalid session file")
}

func TestSessionDiscoverer_DiscoverSessions_BothLocationsHaveSessions(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockMCPFileInfo := &osfacademocks.MockFileInfo{}
	defer mockMCPFileInfo.AssertExpectations(t)

	mockSandboxFileInfo := &osfacademocks.MockFileInfo{}
	defer mockSandboxFileInfo.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	expectedSandboxDir := filepath.Join("home", "user", "MATLABSandbox")
	expectedSandboxV1Dir := filepath.Join(expectedSandboxDir, "v1")

	expectedMCPModTime := time.Date(2026, 7, 8, 14, 0, 0, 0, time.UTC)
	expectedSandboxModTime := time.Date(2026, 7, 8, 15, 0, 0, 0, time.UTC)
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")
	certPath := filepath.Join("path", "to", "cert.pem")
	sandboxCertPath := filepath.Join("path", "to", "sandbox-cert.pem")

	mcpSessionJSON := marshallSessionDetails(t, map[string]any{ //nolint:gosec // test fixture, not a real credential
		"port":        31515,
		"certificate": certPath,
		"apiKey":      "mcp-api-key",
		"pid":         11111,
	})

	sandboxSessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        8080,
		"certificate": sandboxCertPath,
		"apiKey":      "sandbox-api-key",
		"instanceID":  "sandbox-instance-1",
		"sessionType": "sandbox",
	})

	// MCP app data directory
	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mcpSessionFile := filepath.Join(expectedV1Dir, "session1.json")
	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{mcpSessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(mcpSessionFile).
		Return(mcpSessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(certPath).
		Return(certPEM, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sandboxCertPath).
		Return(certPEM, nil).
		Once()

	mockOSLayer.EXPECT().
		Stat(mcpSessionFile).
		Return(mockMCPFileInfo, nil).
		Once()

	mockMCPFileInfo.EXPECT().
		ModTime().
		Return(expectedMCPModTime).
		Once()

	// Sandbox orchestrator directory
	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return(expectedSandboxV1Dir, nil).
		Once()

	sandboxSessionFile := filepath.Join(expectedSandboxV1Dir, "matlab-sandbox-session-sandbox-instance-1.json")
	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedSandboxV1Dir, "*.json")).
		Return([]string{sandboxSessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sandboxSessionFile).
		Return(sandboxSessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		Stat(sandboxSessionFile).
		Return(mockSandboxFileInfo, nil).
		Once()

	mockSandboxFileInfo.EXPECT().
		ModTime().
		Return(expectedSandboxModTime).
		Once()

	mockWatcherFactory.EXPECT().
		New(mcpSessionFile).
		Return(mockWatcher).
		Once()

	mockWatcherFactory.EXPECT().
		New(sandboxSessionFile).
		Return(mockWatcher).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(mcpSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(mcpSessionFile).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(certPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(certPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(certPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(certPath)).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSandboxV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSandboxV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sandboxSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sandboxSessionFile).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(sandboxCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(sandboxCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sandboxCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(sandboxCertPath)).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	require.Len(t, sessions, 2)
	assert.Equal(t, "mcp-api-key", sessions[0].Details.APIKey)
	assert.Equal(t, "31515", sessions[0].Details.Port)
	assert.Equal(t, expectedMCPModTime, sessions[0].Details.ModifiedTime)
	assert.Equal(t, "sandbox-api-key", sessions[1].Details.APIKey)
	assert.Equal(t, "8080", sessions[1].Details.Port)
	assert.Equal(t, expectedSandboxModTime, sessions[1].Details.ModifiedTime)
}

func marshallSessionDetails(t *testing.T, rawData map[string]any) []byte {
	t.Helper()

	data, err := json.Marshal(rawData)
	require.NoError(t, err, "Failed to marshall session details")

	return data
}

func TestSessionDiscoverer_DiscoverSessions_InsecureFolderIsSkipped(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(false, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert: Glob and ReadFile have no expectations, so reaching either fails the test.
	assert.Empty(t, sessions)
	assert.Contains(t, mockLogger.WarnLogs(), "Skipping session folder")
}

func TestSessionDiscoverer_DiscoverSessions_InsecureFileIsNotRead(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	insecureFile := filepath.Join(expectedV1Dir, "session.json")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{insecureFile}, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(insecureFile, false).
		Return(false, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert: ReadFile has no expectation, so reading the insecure file fails the test.
	assert.Empty(t, sessions)
	assert.Contains(t, mockLogger.WarnLogs(), "Skipping invalid session file")
}

func TestSessionDiscoverer_DiscoverSessions_FolderNotOwnedByTrustedUserIsSkipped(t *testing.T) {
	// An owner can change a folder's permissions at any time, so a user-only folder with an
	// untrusted owner is skipped like an insecure one.

	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedV1Dir := filepath.Join("home", "user", "MATLABMCPServer", "v1")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(false, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert: Glob and ReadFile have no expectations, so reaching either fails the test.
	assert.Empty(t, sessions)
	require.Contains(t, mockLogger.WarnLogs(), "Skipping session folder")
	loggedErr, ok := mockLogger.WarnLogs()["Skipping session folder"]["error"].(error)
	require.True(t, ok, "the warning should carry the error")
	require.ErrorIs(t, loggedErr, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, loggedErr, "not owned by a trusted user")
}

func TestSessionDiscoverer_DiscoverSessions_FileNotOwnedByTrustedUserIsNotRead(t *testing.T) {
	// An owner can change a file's permissions at any time, so a user-only session file with an
	// untrusted owner is skipped before it is read.

	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedV1Dir := filepath.Join("home", "user", "MATLABMCPServer", "v1")
	expectedSessionFile := filepath.Join(expectedV1Dir, "session.json")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{expectedSessionFile}, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSessionFile).
		Return(false, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert: ReadFile has no expectation, so reading the file fails the test.
	assert.Empty(t, sessions)
	require.Contains(t, mockLogger.WarnLogs(), "Skipping invalid session file")
	loggedErr, ok := mockLogger.WarnLogs()["Skipping invalid session file"]["error"].(error)
	require.True(t, ok, "the warning should carry the error")
	require.ErrorIs(t, loggedErr, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, loggedErr, "not owned by a trusted user")
}

func TestSessionDiscoverer_SessionWatcher_RereadRejectsFileWhenFolderOwnerBecameUntrusted(t *testing.T) {
	// The folder is re-checked on every re-read, so a folder whose owner changes after attach
	// stops further changes from being applied.

	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedV1Dir := filepath.Join("home", "user", "MATLABMCPServer", "v1")
	expectedSessionFile := filepath.Join(expectedV1Dir, "session.json")
	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  expectedCertPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")
	var capturedCallback func()

	// Discovery accepts the folder and the file.
	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{expectedSessionFile}, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedSessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedSessionFile).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedSessionFile).
		Return(sessionJSON, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return(certPEM, nil).
		Once()

	mockWatcherFactory.EXPECT().
		New(expectedSessionFile).
		Return(mockWatcher).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Run(func(callback func()) {
			capturedCallback = callback
		}).
		Return(func() {}).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	// On the re-read the folder is still user-only, but its owner is no longer trusted, so the
	// session file is not read again.
	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(false, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)
	sessions := discoverer.DiscoverSessions(mockLogger)
	require.Len(t, sessions, 1)

	callbackCount := 0
	sessions[0].Watcher.Start(func(sessiondiscovery.SessionDetails) {
		callbackCount++
	})

	// Act
	capturedCallback()

	// Assert
	assert.Equal(t, 0, callbackCount)
	require.Contains(t, mockLogger.WarnLogs(), "Ignoring session file change in an insecure folder")
	loggedErr, ok := mockLogger.WarnLogs()["Ignoring session file change in an insecure folder"]["error"].(error)
	require.True(t, ok, "the warning should carry the error")
	require.ErrorIs(t, loggedErr, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, loggedErr, "not owned by a trusted user")
}

func TestSessionDiscoverer_FromSessionDetails_UnknownSessionTypeIsRejected(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
		"sessionType": "Sandbox",
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_UnsupportedVersionIsRejected(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	// No ReadFile expectation: the version is rejected before the certificate is read.
	expectedCertPath := filepath.Join("path", "to", "cert.pem")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
		"version":     2,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrUnsupportedVersion)
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_FromSessionDetails_VersionOneWithSandboxIsAccepted(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
		"version":     1,
		"sessionType": "sandbox",
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.SessionTypeSandbox, result.Details.SessionType)
	assert.Equal(t, 1, result.Details.Version)
}

func TestSessionDiscoverer_FromSessionDetails_ErrorNamesFailingField(t *testing.T) {
	// Arrange
	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":   31515,
		"apiKey": "",
		"pid":    12345,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, &mocks.MockOSLayer{}, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	_, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	assert.ErrorContains(t, err, "apiKey")
}

func TestSessionDiscoverer_SessionWatcher_RereadRejectsFileThatBecameInsecure(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	sessionFile := filepath.Join(expectedV1Dir, "session.json")
	certPath := filepath.Join("path", "to", "cert.pem")
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{sessionFile}, nil).
		Once()

	// The folder is checked on discovery and on each re-read.
	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Times(3)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Times(3)

	// Discovery and the first re-read accept the file. The second re-read finds it insecure,
	// so it must not read the file again.
	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sessionFile).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(false, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(sessionJSON, nil).
		Times(2)

	mockOSLayer.EXPECT().
		ReadFile(certPath).
		Return(certPEM, nil).
		Times(2)

	// The certificate is checked on discovery and on the first re-read; the second re-read is rejected first.
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(certPath, false).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(certPath), true).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(certPath).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(certPath)).
		Return(true, nil).
		Times(2)

	var capturedCallback func()

	mockWatcherFactory.EXPECT().
		New(sessionFile).
		Return(mockWatcher).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Run(func(callback func()) {
			capturedCallback = callback
		}).
		Return(func() {}).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)
	sessions := discoverer.DiscoverSessions(mockLogger)
	require.Len(t, sessions, 1)

	callbackCount := 0
	sessions[0].Watcher.Start(func(sessiondiscovery.SessionDetails) {
		callbackCount++
	})

	// Act and Assert: a change to a still-secure file is delivered.
	capturedCallback()
	assert.Equal(t, 1, callbackCount)

	// Act and Assert: a change that leaves the file insecure is not delivered.
	capturedCallback()
	assert.Equal(t, 1, callbackCount)
}

func TestSessionDiscoverer_DiscoverSessions_SandboxLocationErrorIsWarned(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return(nil, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert: discovery continues without the sandbox location, and the error is warned.
	assert.Empty(t, sessions)
	assert.Len(t, mockLogger.WarnLogs(), 1)
}

func TestSessionDiscoverer_FromSessionDetails_InsecureCertificateIsNotRead(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(false, nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert: ReadFile has no expectation, so reading the loose certificate fails the test.
	require.ErrorIs(t, err, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, err, "is writable by other users")
	require.NotContains(t, err.Error(), "certificate folder")
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_SessionWatcher_RereadRejectsFileWhenFolderBecameInsecure(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	sessionFile := filepath.Join(expectedV1Dir, "session.json")
	certPath := filepath.Join("path", "to", "cert.pem")
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{sessionFile}, nil).
		Once()

	// Discovery accepts the folder and file. On the re-read the folder has been loosened, so
	// the session file is never read again.
	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(false, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sessionFile).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(certPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(certPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(certPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(certPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(sessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(certPath).
		Return(certPEM, nil).
		Once()

	var capturedCallback func()

	mockWatcherFactory.EXPECT().
		New(sessionFile).
		Return(mockWatcher).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Run(func(callback func()) {
			capturedCallback = callback
		}).
		Return(func() {}).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)
	sessions := discoverer.DiscoverSessions(mockLogger)
	require.Len(t, sessions, 1)

	callbackCount := 0
	sessions[0].Watcher.Start(func(sessiondiscovery.SessionDetails) {
		callbackCount++
	})

	// Act
	capturedCallback()

	// Assert
	assert.Equal(t, 0, callbackCount)
	assert.Contains(t, mockLogger.WarnLogs(), "Ignoring session file change in an insecure folder")
}

func TestSessionDiscoverer_FromSessionDetails_CertificateInWritableFolderIsNotRead(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("shared", "certs", "cert.pem")

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(false, nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	result, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert: ReadFile has no expectation, so reading the certificate fails the test.
	require.ErrorIs(t, err, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, err, "certificate folder")
	require.ErrorContains(t, err, "is writable by other users")
	assert.Empty(t, result.Details.Host)
}

func TestSessionDiscoverer_SessionWatcher_RereadDeliversCurrentFileContents(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	sessionFile := filepath.Join(expectedV1Dir, "session.json")
	certPath := filepath.Join("path", "to", "cert.pem")
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

	discoveryJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})
	rewrittenJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T15:00:00Z",
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{sessionFile}, nil).
		Once()

	// Discovery and Reread each check the folder and the file, then read them.
	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sessionFile).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(certPath, false).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(certPath), true).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(certPath).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(certPath)).
		Return(true, nil).
		Times(2)

	// The file is rewritten between discovery and Reread, so the second read returns new contents.
	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(discoveryJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(rewrittenJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(certPath).
		Return(certPEM, nil).
		Times(2)

	mockWatcherFactory.EXPECT().
		New(sessionFile).
		Return(mockWatcher).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)
	sessions := discoverer.DiscoverSessions(mockLogger)
	require.Len(t, sessions, 1)

	var delivered []sessiondiscovery.SessionDetails

	// Act
	err := sessions[0].Watcher.Reread(func(details sessiondiscovery.SessionDetails) {
		delivered = append(delivered, details)
	})

	// Assert
	require.NoError(t, err)
	require.Len(t, delivered, 1)
	assert.Equal(t, time.Date(2026, 7, 8, 15, 0, 0, 0, time.UTC), delivered[0].ModifiedTime)
}

func TestSessionDiscoverer_SessionWatcher_RereadRejectsDifferentFingerprint(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	sessionFile := filepath.Join(expectedV1Dir, "session.json")
	certPath := filepath.Join("path", "to", "cert.pem")
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

	discoveryJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})
	// The file now belongs to a different session, so its fingerprint differs.
	otherSessionJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "other-instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{sessionFile}, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sessionFile).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(certPath, false).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(certPath), true).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(certPath).
		Return(true, nil).
		Times(2)

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(certPath)).
		Return(true, nil).
		Times(2)

	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(discoveryJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(otherSessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(certPath).
		Return(certPEM, nil).
		Times(2)

	mockWatcherFactory.EXPECT().
		New(sessionFile).
		Return(mockWatcher).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)
	sessions := discoverer.DiscoverSessions(mockLogger)
	require.Len(t, sessions, 1)

	called := false

	// Act
	err := sessions[0].Watcher.Reread(func(sessiondiscovery.SessionDetails) {
		called = true
	})

	// Assert
	require.Error(t, err)
	assert.False(t, called)
}

func TestSessionDiscoverer_FromSessionDetails_RereadIsNoOpWithoutFile(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")
	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(true, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(expectedCertPath).
		Return([]byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----"), nil).
		Once()

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})
	discovered, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)
	require.NoError(t, err)

	called := false

	// Act
	err = discovered.Watcher.Reread(func(sessiondiscovery.SessionDetails) {
		called = true
	})

	// Assert: nothing to re-read, so no error and no callback.
	require.NoError(t, err)
	assert.False(t, called)
}

func TestSessionDiscoverer_FromSessionDetails_UnsupportedVersionWithChangedFieldTypeIsRejected(t *testing.T) {
	// Arrange: a future version may change a field's type. The version is still reported as
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	// unsupported, not as a JSON error.
	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        map[string]any{"number": 31515},
		"certificate": filepath.Join("path", "to", "cert.pem"),
		"apiKey":      "test-key",
		"version":     2,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	_, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrUnsupportedVersion)
}

func TestSessionDiscoverer_FromSessionDetails_NegativeVersionIsUnsupported(t *testing.T) {
	// Arrange
	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": filepath.Join("path", "to", "cert.pem"),
		"apiKey":      "test-key",
		"version":     -1,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, &mocks.MockOSLayer{}, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	_, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrUnsupportedVersion)
}

func TestSessionDiscoverer_FromSessionDetails_NonIntegerVersionIsInvalid(t *testing.T) {
	// Arrange
	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": filepath.Join("path", "to", "cert.pem"),
		"apiKey":      "test-key",
		"version":     "2",
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, &mocks.MockOSLayer{}, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	_, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert
	require.ErrorIs(t, err, sessiondiscovery.ErrInvalidSessionDetails)
	require.ErrorContains(t, err, "version")
}

func TestSessionDiscoverer_DiscoverSessions_UnsupportedVersionFileIsSkippedWithoutReadingCertificate(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedAppDataDir := filepath.Join("home", "user", "MATLABMCPServer")
	expectedV1Dir := filepath.Join(expectedAppDataDir, "v1")
	sessionFile := filepath.Join(expectedV1Dir, "session.json")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": filepath.Join("path", "to", "cert.pem"),
		"apiKey":      "test-key",
		"instanceID":  "instance",
		"version":     2,
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return(expectedV1Dir, nil).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedV1Dir, "*.json")).
		Return([]string{sessionFile}, nil).
		Once()

	// Only the session file is read. Its certificate has no expectation, so reading it fails the test.
	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(sessionJSON, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedV1Dir, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedV1Dir).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sessionFile).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	assert.Empty(t, sessions)
}

func TestSessionDiscoverer_DiscoverSessions_SandboxOverrideIsTheSessionFolder(t *testing.T) {
	// Arrange
	mockAppDataDirGetter := &mocks.MockAppDataDirGetter{}
	defer mockAppDataDirGetter.AssertExpectations(t)

	mockSandboxDataDirGetter := &mocks.MockSandboxDataDirGetter{}
	defer mockSandboxDataDirGetter.AssertExpectations(t)

	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFilepathLayer := &mocks.MockFilepathLayer{}
	defer mockFilepathLayer.AssertExpectations(t)

	mockWatcherFactory := &mocks.MockFileWatcherFactory{}
	defer mockWatcherFactory.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockWatcher := &filewatchermocks.MockWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedVersion := 1

	expectedOverride := filepath.Join("custom", "sessions")
	sessionFile := filepath.Join(expectedOverride, "session.json")
	certPath := filepath.Join("path", "to", "cert.pem")
	certPEM := []byte("-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----")

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":         31515,
		"certificate":  certPath,
		"apiKey":       "key",
		"instanceID":   "instance",
		"modifiedTime": "2026-07-08T14:00:00Z",
	})

	mockAppDataDirGetter.EXPECT().
		SessionDataDir(expectedVersion).
		Return("", assert.AnError).
		Once()

	mockSandboxDataDirGetter.EXPECT().
		SandboxDataDir(expectedVersion).
		Return(expectedOverride, nil).
		Once()

	// The override is the session folder, so it is searched directly. Nothing is looked up
	// under <override>/v1; a Glob there has no expectation and fails the test.
	mockFilepathLayer.EXPECT().
		Glob(filepath.Join(expectedOverride, "*.json")).
		Return([]string{sessionFile}, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(sessionFile).
		Return(sessionJSON, nil).
		Once()

	mockOSLayer.EXPECT().
		ReadFile(certPath).
		Return(certPEM, nil).
		Once()

	mockWatcherFactory.EXPECT().
		New(sessionFile).
		Return(mockWatcher).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(expectedOverride, true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedOverride).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsUserOnly(sessionFile, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(sessionFile).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(certPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(certPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(certPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(certPath)).
		Return(true, nil).
		Once()

	discoverer := sessiondiscovery.New(mockAppDataDirGetter, mockSandboxDataDirGetter, mockOSLayer, mockFilepathLayer, mockWatcherFactory, mockPermissionsChecker)

	// Act
	sessions := discoverer.DiscoverSessions(mockLogger)

	// Assert
	require.Len(t, sessions, 1)
	assert.Equal(t, "key", sessions[0].Details.APIKey)
}

func TestSessionDiscoverer_FromSessionDetails_CertificateNotOwnedByCurrentUserIsNotRead(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(false, nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	_, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert: ReadFile has no expectation, so reading the certificate fails the test.
	require.ErrorIs(t, err, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, err, "not owned by a trusted user")
}

func TestSessionDiscoverer_FromSessionDetails_CertificateFolderNotOwnedByCurrentUserIsNotRead(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockPermissionsChecker := &mocks.MockPermissionsChecker{}
	defer mockPermissionsChecker.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedCertPath := filepath.Join("path", "to", "cert.pem")

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(expectedCertPath, false).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsNotWritableByOthers(filepath.Dir(expectedCertPath), true).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(expectedCertPath).
		Return(true, nil).
		Once()

	mockPermissionsChecker.EXPECT().
		IsOwnedByTrustedUser(filepath.Dir(expectedCertPath)).
		Return(false, nil).
		Once()

	sessionJSON := marshallSessionDetails(t, map[string]any{
		"port":        31515,
		"certificate": expectedCertPath,
		"apiKey":      "test-key",
		"pid":         12345,
	})

	discoverer := sessiondiscovery.New(&mocks.MockAppDataDirGetter{}, &mocks.MockSandboxDataDirGetter{}, mockOSLayer, &mocks.MockFilepathLayer{}, &mocks.MockFileWatcherFactory{}, mockPermissionsChecker)

	// Act
	_, err := discoverer.FromSessionDetails(mockLogger, sessionJSON)

	// Assert: ReadFile has no expectation, so reading the certificate fails the test.
	require.ErrorIs(t, err, sessiondiscovery.ErrInsecureSessionFile)
	require.ErrorContains(t, err, "certificate folder")
	require.ErrorContains(t, err, "is not owned by a trusted user")
}
