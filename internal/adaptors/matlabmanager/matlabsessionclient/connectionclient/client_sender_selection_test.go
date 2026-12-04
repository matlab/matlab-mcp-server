// Copyright 2026 The MathWorks, Inc.

package connectionclient_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	httpclientmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/http/client"
	connectionclientmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNewForEmbeddedConnector_UsesECSender(t *testing.T) {
	// Arrange
	mockFactory := connectionclientmocks.NewMockHttpClientFactory(t)

	expectedCertificatePEM := []byte("some cert")
	mockHTTPClient := httpclientmocks.NewMockHttpClient(t)
	mockHTTPClient.EXPECT().
		Do(mock.MatchedBy(pingRequestWithHeader("mwapikey", "test-api-key", "mwi-auth-token"))).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(pingOKBody(t))),
		}, nil).
		Once()

	mockFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(mockHTTPClient, nil).
		Once()

	endpoint := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-api-key",
		CertificatePEM: expectedCertificatePEM,
	}

	// Act
	client, err := connectionclient.NewForEmbeddedConnector(endpoint, mockFactory)
	require.NoError(t, err)
	pingResponse := client.Ping(t.Context(), testutils.NewInspectableLogger())

	// Assert
	concrete, ok := client.(*connectionclient.Client)
	require.True(t, ok)
	assert.True(t, connectionclient.IsECSenderForTest(concrete))
	assert.False(t, connectionclient.IsProxySenderForTest(concrete))
	assert.True(t, pingResponse.IsAlive)
}

func TestNewForProxy_HTTPSWithCertificate_UsesPinnedTLS(t *testing.T) {
	// Arrange
	mockFactory := connectionclientmocks.NewMockHttpClientFactory(t)

	expectedCertificatePEM := []byte("some cert")
	mockHTTPClient := httpclientmocks.NewMockHttpClient(t)
	mockHTTPClient.EXPECT().
		Do(mock.MatchedBy(pingRequestWithHeader("mwi-auth-token", "test-auth-token", "mwapikey"))).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(pingOKBody(t))),
		}, nil).
		Once()

	mockFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(mockHTTPClient, nil).
		Once()

	endpoint := connectionclient.ConnectionDetails{ //nolint:gosec // test fixture, not a real credential
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-auth-token",
		CertificatePEM: expectedCertificatePEM,
		ConnectionType: entities.ConnectionTypeMATLABProxy,
	}

	// Act
	client, err := connectionclient.NewForProxy(endpoint, mockFactory)
	require.NoError(t, err)
	pingResponse := client.Ping(t.Context(), testutils.NewInspectableLogger())

	// Assert
	concrete, ok := client.(*connectionclient.Client)
	require.True(t, ok)
	assert.True(t, connectionclient.IsProxySenderForTest(concrete))
	assert.False(t, connectionclient.IsECSenderForTest(concrete))
	assert.True(t, pingResponse.IsAlive)
}

func TestNewForProxy_PinnedTLSClientError_IsReturned(t *testing.T) {
	// Arrange
	mockFactory := connectionclientmocks.NewMockHttpClientFactory(t)

	expectedCertificatePEM := []byte("some cert")
	mockFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(nil, assert.AnError).
		Once()

	endpoint := connectionclient.ConnectionDetails{ //nolint:gosec // test fixture, not a real credential
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-auth-token",
		CertificatePEM: expectedCertificatePEM,
		ConnectionType: entities.ConnectionTypeMATLABProxy,
	}

	// Act
	client, err := connectionclient.NewForProxy(endpoint, mockFactory)

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, client)
}

func TestNewForEmbeddedConnector_MissingCertificate_ReturnsError(t *testing.T) {
	// Arrange
	mockFactory := connectionclientmocks.NewMockHttpClientFactory(t)

	endpoint := connectionclient.ConnectionDetails{
		Host:   "localhost",
		Port:   "9910",
		APIKey: "test-api-key",
	}

	// Act
	client, err := connectionclient.NewForEmbeddedConnector(endpoint, mockFactory)

	// Assert
	require.ErrorIs(t, err, connectionclient.ErrCertificateRequired)
	assert.Nil(t, client)
}

func TestNewForProxy_MissingCertificate_ReturnsError(t *testing.T) {
	// Arrange
	mockFactory := connectionclientmocks.NewMockHttpClientFactory(t)

	endpoint := connectionclient.ConnectionDetails{ //nolint:gosec // test fixture, not a real credential
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-auth-token",
		ConnectionType: entities.ConnectionTypeMATLABProxy,
	}

	// Act
	client, err := connectionclient.NewForProxy(endpoint, mockFactory)

	// Assert
	require.ErrorIs(t, err, connectionclient.ErrCertificateRequired)
	assert.Nil(t, client)
}

func pingRequestWithHeader(headerName, headerValue, absentHeaderName string) func(*http.Request) bool {
	return func(req *http.Request) bool {
		return req.URL.Path == "/messageservice/json/state" &&
			req.Header.Get(headerName) == headerValue &&
			req.Header.Get(absentHeaderName) == ""
	}
}

func pingOKBody(t *testing.T) []byte {
	t.Helper()

	body, err := json.Marshal(connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{{}},
		},
	})
	require.NoError(t, err)

	return body
}
