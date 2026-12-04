// Copyright 2026 The MathWorks, Inc.

package mockconnectionclient_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockconnectionclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_NilEvalHandler_Returns404OnEvalPath(t *testing.T) {
	// Arrange
	server := mockconnectionclient.New(t, nil, nil)
	defer server.Stop()

	// Act
	resp, err := server.HTTPClient().Post(server.URL()+"/messageservice/json/secure", "application/json", nil)
	require.NoError(t, err)
	defer require.NoError(t, resp.Body.Close())

	// Assert
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestNew_NilStateHandler_Returns404OnStatePath(t *testing.T) {
	// Arrange
	server := mockconnectionclient.New(t, nil, nil)
	defer server.Stop()

	// Act
	resp, err := server.HTTPClient().Post(server.URL()+"/messageservice/json/state", "application/json", nil)
	require.NoError(t, err)
	defer require.NoError(t, resp.Body.Close())

	// Assert
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestNew_UnsupportedPath_Returns404(t *testing.T) {
	// Arrange
	evalHandler := func(w http.ResponseWriter, r *http.Request) {}
	stateHandler := func(w http.ResponseWriter, r *http.Request) {}

	server := mockconnectionclient.New(t, evalHandler, stateHandler)
	defer server.Stop()

	// Act
	resp, err := server.HTTPClient().Post(server.URL()+"/some/unsupported/path", "application/json", nil)
	require.NoError(t, err)
	defer require.NoError(t, resp.Body.Close())

	// Assert
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestNew_BothHandlersRegistered_RoutesToEvalHandler(t *testing.T) {
	// Arrange
	evalCalled := false
	stateCalled := false

	server := mockconnectionclient.New(t,
		func(w http.ResponseWriter, r *http.Request) {
			evalCalled = true
		},
		func(w http.ResponseWriter, r *http.Request) {
			stateCalled = true
		},
	)
	defer server.Stop()

	details := server.ConnectionDetails()
	req, err := http.NewRequest(http.MethodPost, server.URL()+"/messageservice/json/secure", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("mwapikey", details.APIKey)

	// Act
	resp, err := server.HTTPClient().Do(req)
	require.NoError(t, err)
	defer require.NoError(t, resp.Body.Close())

	// Assert
	assert.True(t, evalCalled)
	assert.False(t, stateCalled)
}

func TestNew_BothHandlersRegistered_RoutesToStateHandler(t *testing.T) {
	// Arrange
	evalCalled := false
	stateCalled := false

	server := mockconnectionclient.New(t,
		func(w http.ResponseWriter, r *http.Request) {
			evalCalled = true
		},
		func(w http.ResponseWriter, r *http.Request) {
			stateCalled = true
		},
	)
	defer server.Stop()

	details := server.ConnectionDetails()
	req, err := http.NewRequest(http.MethodPost, server.URL()+"/messageservice/json/state", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("mwapikey", details.APIKey)

	// Act
	resp, err := server.HTTPClient().Do(req)
	require.NoError(t, err)
	defer require.NoError(t, resp.Body.Close())

	// Assert
	assert.False(t, evalCalled)
	assert.True(t, stateCalled)
}

func TestRespondWithJSON_SetsContentTypeAndEncodesPayload(t *testing.T) {
	// Arrange
	expectedPayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			EvalResponse: []connectionclient.EvalResponseMessage{
				{
					IsError:     false,
					ResponseStr: "hello",
				},
			},
		},
	}

	recorder := httptest.NewRecorder()

	// Act
	mockconnectionclient.RespondWithJSON(t, recorder, expectedPayload)

	// Assert
	result := recorder.Result()
	defer require.NoError(t, result.Body.Close())

	assert.Equal(t, "application/json", result.Header.Get("Content-Type"))

	var actual connectionclient.ConnectorPayload
	require.NoError(t, json.NewDecoder(result.Body).Decode(&actual))
	assert.Equal(t, expectedPayload, actual)
}

func TestRequireConnectorRequest_WrongMethod_FailsTest(t *testing.T) {
	// Arrange
	recorder := &mockconnectionclient.FailRecorder{}
	handler := mockconnectionclient.RequireConnectorRequest(recorder, "test-key",
		func(w http.ResponseWriter, r *http.Request) {},
	)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("mwapikey", "test-key")
	resp := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(resp, req)

	// Assert
	assert.True(t, recorder.DidFail)
}

func TestRequireConnectorRequest_MissingContentType_FailsTest(t *testing.T) {
	// Arrange
	recorder := &mockconnectionclient.FailRecorder{}
	handler := mockconnectionclient.RequireConnectorRequest(recorder, "test-key",
		func(w http.ResponseWriter, r *http.Request) {},
	)

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("mwapikey", "test-key")
	resp := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(resp, req)

	// Assert
	assert.True(t, recorder.DidFail)
}

func TestRequireConnectorRequest_WrongContentType_FailsTest(t *testing.T) {
	// Arrange
	recorder := &mockconnectionclient.FailRecorder{}
	handler := mockconnectionclient.RequireConnectorRequest(recorder, "test-key",
		func(w http.ResponseWriter, r *http.Request) {},
	)

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("mwapikey", "test-key")
	resp := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(resp, req)

	// Assert
	assert.True(t, recorder.DidFail)
}

func TestRequireConnectorRequest_MissingAPIKey_ReturnsUnauthorized(t *testing.T) {
	// Arrange
	recorder := &mockconnectionclient.FailRecorder{}
	handler := mockconnectionclient.RequireConnectorRequest(recorder, "test-key",
		func(w http.ResponseWriter, r *http.Request) {},
	)

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.False(t, recorder.DidFail)
}

func TestRequireConnectorRequest_WrongAPIKey_ReturnsUnauthorized(t *testing.T) {
	// Arrange
	recorder := &mockconnectionclient.FailRecorder{}
	handler := mockconnectionclient.RequireConnectorRequest(recorder, "test-key",
		func(w http.ResponseWriter, r *http.Request) {},
	)

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("mwapikey", "wrong-key")
	resp := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.False(t, recorder.DidFail)
}

func TestReadConnectorRequest_DeserializesBody(t *testing.T) {
	// Arrange
	expectedPayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			Eval: []connectionclient.EvalMessage{
				{Code: "disp('test')"},
			},
		},
	}

	body, err := json.Marshal(expectedPayload)
	require.NoError(t, err)

	request := httptest.NewRequest(http.MethodPost, "/messageservice/json/secure", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	// Act
	actual := mockconnectionclient.ReadConnectorRequest(t, request)

	// Assert
	assert.Equal(t, expectedPayload, actual)
}

func TestNewAtBasePath_RoutesUnderBasePathOnly(t *testing.T) {
	// Arrange
	evalCalls := 0
	server := mockconnectionclient.NewAtBasePath(t, "/matlab/", func(w http.ResponseWriter, r *http.Request) {
		evalCalls++
	}, nil)
	defer server.Stop()

	// Act
	prefixed := postWithAPIKey(t, server, "/matlab/messageservice/json/secure")
	unprefixed := postWithAPIKey(t, server, "/messageservice/json/secure")

	// Assert
	assert.Equal(t, http.StatusOK, prefixed)
	assert.Equal(t, http.StatusNotFound, unprefixed)
	assert.Equal(t, 1, evalCalls)
	assert.Equal(t, "/matlab/", server.ConnectionDetails().BasePath)
}

func postWithAPIKey(t *testing.T, server *mockconnectionclient.Server, path string) int {
	t.Helper()

	request, err := http.NewRequest(http.MethodPost, server.URL()+path, bytes.NewReader([]byte("{}")))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("mwapikey", server.ConnectionDetails().APIKey)

	response, err := server.HTTPClient().Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())

	return response.StatusCode
}
