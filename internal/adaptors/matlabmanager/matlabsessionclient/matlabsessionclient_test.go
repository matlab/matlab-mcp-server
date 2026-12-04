// Copyright 2025-2026 The MathWorks, Inc.

package matlabsessionclient_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	httpclientmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/http/client"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNew_HappyPath(t *testing.T) {
	// Arrange
	mockHTTPClientFactory := &mocks.MockHttpClientFactory{}
	defer mockHTTPClientFactory.AssertExpectations(t)

	// Act
	factory := matlabsessionclient.NewFactory(mockHTTPClientFactory)

	// Assert
	assert.NotNil(t, factory)
}

func TestFactory_New_HappyPath(t *testing.T) {
	// Arrange
	mockHTTPClientFactory := &mocks.MockHttpClientFactory{}
	defer mockHTTPClientFactory.AssertExpectations(t)

	mockHTTPClient := &httpclientmocks.MockHttpClient{}
	defer mockHTTPClient.AssertExpectations(t)

	expectedCertificatePEM := []byte("some cert")
	mockHTTPClientFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(mockHTTPClient, nil).
		Once()

	factory := matlabsessionclient.NewFactory(mockHTTPClientFactory)

	connectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-api-key",
		CertificatePEM: expectedCertificatePEM,
	}

	// Act
	client, err := factory.New(connectionDetails)

	// Assert
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestFactory_New_HttpClientCreationErrors(t *testing.T) {
	// Arrange
	mockHTTPClientFactory := &mocks.MockHttpClientFactory{}
	defer mockHTTPClientFactory.AssertExpectations(t)

	expectedCertificatePEM := []byte("some cert")
	expectedError := assert.AnError

	mockHTTPClientFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(nil, expectedError).
		Once()

	factory := matlabsessionclient.NewFactory(mockHTTPClientFactory)

	connectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-api-key",
		CertificatePEM: expectedCertificatePEM,
	}

	// Act
	client, err := factory.New(connectionDetails)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Nil(t, client)
}

func TestFactory_New_DefaultConnectionType_SelectsECSender(t *testing.T) {
	// Arrange
	mockHTTPClientFactory := &mocks.MockHttpClientFactory{}
	defer mockHTTPClientFactory.AssertExpectations(t)

	mockHTTPClient := &httpclientmocks.MockHttpClient{}
	defer mockHTTPClient.AssertExpectations(t)
	mockHTTPClient.EXPECT().
		Do(mock.MatchedBy(pingRequestWithHeader("mwapikey", "test-api-key", "mwi-auth-token"))).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(pingOKBody(t))),
		}, nil).
		Once()

	expectedCertificatePEM := []byte("some cert")
	mockHTTPClientFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(mockHTTPClient, nil).
		Once()

	factory := matlabsessionclient.NewFactory(mockHTTPClientFactory)

	connectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-api-key",
		CertificatePEM: expectedCertificatePEM,
	}

	// Act
	client, err := factory.New(connectionDetails)
	require.NoError(t, err)
	pingResponse := client.Ping(t.Context(), testutils.NewInspectableLogger())

	// Assert
	assert.True(t, pingResponse.IsAlive)
}

func TestFactory_New_UnknownConnectionType_ReturnsError(t *testing.T) {
	// Arrange
	mockHTTPClientFactory := &mocks.MockHttpClientFactory{}
	defer mockHTTPClientFactory.AssertExpectations(t)

	factory := matlabsessionclient.NewFactory(mockHTTPClientFactory)

	connectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("some cert"),
		ConnectionType: entities.ConnectionType("bogus"),
	}

	// Act
	client, err := factory.New(connectionDetails)

	// Assert
	require.ErrorContains(t, err, `unsupported connection type "bogus"`)
	assert.Nil(t, client)
}

func TestFactory_New_MATLABProxyWithCertificate_PinsTLS(t *testing.T) {
	// Arrange
	mockHTTPClientFactory := &mocks.MockHttpClientFactory{}
	defer mockHTTPClientFactory.AssertExpectations(t)

	mockHTTPClient := &httpclientmocks.MockHttpClient{}
	defer mockHTTPClient.AssertExpectations(t)
	mockHTTPClient.EXPECT().
		Do(mock.MatchedBy(pingRequestWithHeader("mwi-auth-token", "test-auth-token", "mwapikey"))).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(pingOKBody(t))),
		}, nil).
		Once()

	expectedCertificatePEM := []byte("some cert")
	mockHTTPClientFactory.EXPECT().
		NewClientForSelfSignedTLSServer(expectedCertificatePEM).
		Return(mockHTTPClient, nil).
		Once()

	factory := matlabsessionclient.NewFactory(mockHTTPClientFactory)

	connectionDetails := connectionclient.ConnectionDetails{ //nolint:gosec // test fixture, not a real credential
		Host:           "localhost",
		Port:           "9910",
		APIKey:         "test-auth-token",
		CertificatePEM: expectedCertificatePEM,
		ConnectionType: entities.ConnectionTypeMATLABProxy,
	}

	// Act
	client, err := factory.New(connectionDetails)
	require.NoError(t, err)
	pingResponse := client.Ping(t.Context(), testutils.NewInspectableLogger())

	// Assert
	assert.True(t, pingResponse.IsAlive)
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
