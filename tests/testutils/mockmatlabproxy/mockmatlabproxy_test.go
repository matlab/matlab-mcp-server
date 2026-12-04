// Copyright 2026 The MathWorks, Inc.

package mockmatlabproxy_test

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockconnectionclient"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmatlabproxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	basePath       = "/user/test/"
	authToken      = "test-proxy-token"
	proxiedEvalURL = "/user/test/messageservice/json/secure"
)

func TestServer_Forward_ValidToken_ReachesBackendWithBackendAPIKey(t *testing.T) {
	// Arrange
	var backendPath atomic.Value
	backend := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		backendPath.Store(r.URL.Path)
	}, nil)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, backend.ConnectionDetails())

	expectedRequests := []mockmatlabproxy.Request{{Path: proxiedEvalURL, Status: http.StatusOK}}

	// Act
	status := post(t, proxy, proxiedEvalURL, map[string]string{"mwi-auth-token": authToken})

	// Assert
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, proxiedEvalURL, backendPath.Load())
	assert.Equal(t, expectedRequests, proxy.Requests())
}

func TestServer_Forward_WrongToken_ReturnsForbidden(t *testing.T) {
	// Arrange
	backend := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		t.Error("backend reached with a wrong token")
	}, nil)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, backend.ConnectionDetails())

	// Act
	status := post(t, proxy, proxiedEvalURL, map[string]string{"mwi-auth-token": "wrong-token"})

	// Assert
	assert.Equal(t, http.StatusForbidden, status)
}

func TestServer_Forward_EmbeddedConnectorKeyOnly_ReturnsForbidden(t *testing.T) {
	// Arrange
	backend := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		t.Error("backend reached with only the Embedded Connector key")
	}, nil)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, backend.ConnectionDetails())

	// Act
	status := post(t, proxy, proxiedEvalURL, map[string]string{"mwapikey": authToken})

	// Assert
	assert.Equal(t, http.StatusForbidden, status)
}

func TestServer_Forward_OutsideBasePath_ReturnsNotFound(t *testing.T) {
	// Arrange
	backend := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		t.Error("backend reached outside the base path")
	}, nil)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, backend.ConnectionDetails())

	// Act
	status := post(t, proxy, "/messageservice/json/secure", map[string]string{"mwi-auth-token": authToken})

	// Assert
	assert.Equal(t, http.StatusNotFound, status)
}

func TestServer_Forward_NoBackend_ReturnsServiceUnavailable(t *testing.T) {
	// Arrange
	proxy := mockmatlabproxy.New(t, basePath, authToken)

	// Act
	status := post(t, proxy, proxiedEvalURL, map[string]string{"mwi-auth-token": authToken})

	// Assert
	assert.Equal(t, http.StatusServiceUnavailable, status)
}

func TestServer_Forward_BackendStopped_ReturnsServiceUnavailable(t *testing.T) {
	// Arrange
	backend := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {}, nil)

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, backend.ConnectionDetails())
	backend.Stop()

	// Act
	status := post(t, proxy, proxiedEvalURL, map[string]string{"mwi-auth-token": authToken})

	// Assert
	assert.Equal(t, http.StatusServiceUnavailable, status)
}

func TestServer_ClearBackend_ReturnsServiceUnavailable(t *testing.T) {
	// Arrange
	backend := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		t.Error("backend reached after it was cleared")
	}, nil)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, backend.ConnectionDetails())
	proxy.ClearBackend()

	// Act
	status := post(t, proxy, proxiedEvalURL, map[string]string{"mwi-auth-token": authToken})

	// Assert
	assert.Equal(t, http.StatusServiceUnavailable, status)
}

func TestServer_SetBackend_SecondBackend_ReceivesLaterRequests(t *testing.T) {
	// Arrange
	var firstCalls, secondCalls atomic.Int32
	first := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		firstCalls.Add(1)
	}, nil)
	defer first.Stop()
	second := mockconnectionclient.NewAtBasePath(t, basePath, func(w http.ResponseWriter, r *http.Request) {
		secondCalls.Add(1)
	}, nil)
	defer second.Stop()

	proxy := mockmatlabproxy.New(t, basePath, authToken)
	proxy.SetBackend(t, first.ConnectionDetails())
	expectedHeaders := map[string]string{"mwi-auth-token": authToken}
	require.Equal(t, http.StatusOK, post(t, proxy, proxiedEvalURL, expectedHeaders))

	proxy.SetBackend(t, second.ConnectionDetails())

	// Act
	status := post(t, proxy, proxiedEvalURL, expectedHeaders)

	// Assert
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, int32(1), firstCalls.Load())
	assert.Equal(t, int32(1), secondCalls.Load())
}

func TestServer_ConnectionDetails_DescribesAProxySession(t *testing.T) {
	// Arrange
	proxy := mockmatlabproxy.New(t, basePath, authToken)

	// Act
	details := proxy.ConnectionDetails()

	// Assert
	assert.Equal(t, "127.0.0.1", details.Host)
	assert.NotEmpty(t, details.Port)
	assert.Equal(t, basePath, details.BasePath)
	assert.Equal(t, authToken, details.APIKey)
	assert.Equal(t, entities.ConnectionTypeMATLABProxy, details.ConnectionType)
	assert.NotEmpty(t, details.CertificatePEM)
}

func post(t *testing.T, proxy *mockmatlabproxy.Server, path string, headers map[string]string) int {
	t.Helper()

	details := proxy.ConnectionDetails()
	client := clientTrusting(t, details)

	request, err := http.NewRequest(http.MethodPost, "https://"+net.JoinHostPort(details.Host, details.Port)+path, bytes.NewReader([]byte("{}")))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		request.Header.Set(name, value)
	}

	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())

	return response.StatusCode
}

func clientTrusting(t *testing.T, details connectionclient.ConnectionDetails) *http.Client {
	t.Helper()

	trusted := x509.NewCertPool()
	require.True(t, trusted.AppendCertsFromPEM(details.CertificatePEM))

	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: trusted, MinVersion: tls.VersionTLS12}}}
}
