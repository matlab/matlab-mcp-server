// Copyright 2026 The MathWorks, Inc.

package connectionclient_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	"github.com/matlab/matlab-mcp-server/tests/integration"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockconnectionclient"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmatlabproxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Eval_HappyPath(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()

	const expectedCode = "disp('Hello World')"
	const expectedOutput = "mock echo: disp('Hello World')"

	server := mockconnectionclient.New(t,
		func(response http.ResponseWriter, request *http.Request) {
			req := mockconnectionclient.ReadConnectorRequest(t, request)
			assert.Len(t, req.Messages.Eval, 1)
			assert.Equal(t, expectedCode, req.Messages.Eval[0].Code)

			mockconnectionclient.RespondWithJSON(t, response, connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					EvalResponse: []connectionclient.EvalResponseMessage{
						{
							IsError:     false,
							ResponseStr: expectedOutput,
						},
					},
				},
			})
		},
		nil,
	)
	defer server.Stop()

	client := newClient(t, server.ConnectionDetails())

	// Act
	response, err := client.Eval(t.Context(), logger, entities.EvalRequest{
		Code: expectedCode,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_FEval_HappyPath(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()

	expectedFunction := "sum"
	expectedArguments := []string{"1", "2"}
	expectedNumOutputs := 1
	expectedResults := []any{expectedFunction, []any{"1", "2"}, float64(expectedNumOutputs)}

	server := mockconnectionclient.New(t,
		func(response http.ResponseWriter, request *http.Request) {
			req := mockconnectionclient.ReadConnectorRequest(t, request)
			assert.Len(t, req.Messages.FEval, 1)
			assert.Equal(t, expectedFunction, req.Messages.FEval[0].Function)
			assert.Equal(t, expectedArguments, req.Messages.FEval[0].Arguments)
			assert.Equal(t, expectedNumOutputs, req.Messages.FEval[0].Nargout)

			mockconnectionclient.RespondWithJSON(t, response, connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					FevalResponse: []connectionclient.FevalResponseMessage{
						{
							IsError: false,
							Results: expectedResults,
						},
					},
				},
			})
		},
		nil,
	)
	defer server.Stop()

	client := newClient(t, server.ConnectionDetails())

	// Act
	response, err := client.FEval(t.Context(), logger, entities.FEvalRequest{
		Function:   expectedFunction,
		Arguments:  expectedArguments,
		NumOutputs: expectedNumOutputs,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedResults, response.Outputs)
}

func TestClient_Ping_HappyPath(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()

	server := mockconnectionclient.New(t,
		nil,
		func(response http.ResponseWriter, request *http.Request) {
			req := mockconnectionclient.ReadConnectorRequest(t, request)
			assert.Len(t, req.Messages.Ping, 1)

			mockconnectionclient.RespondWithJSON(t, response, connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					PingResponse: []connectionclient.PingResponseMessage{
						{},
					},
				},
			})
		},
	)
	defer server.Stop()

	client := newClient(t, server.ConnectionDetails())

	// Act
	response := client.Ping(t.Context(), logger)

	// Assert
	assert.True(t, response.IsAlive)
}

func TestClient_Proxy_EndToEnd(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()

	const expectedCode = "disp('Hello World')"
	const expectedOutput = "mock echo: disp('Hello World')"

	backend := mockconnectionclient.NewAtBasePath(t, "/matlab",
		func(response http.ResponseWriter, request *http.Request) {
			req := mockconnectionclient.ReadConnectorRequest(t, request)
			assert.Len(t, req.Messages.Eval, 1)
			assert.Equal(t, expectedCode, req.Messages.Eval[0].Code)

			mockconnectionclient.RespondWithJSON(t, response, connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					EvalResponse: []connectionclient.EvalResponseMessage{
						{
							IsError:     false,
							ResponseStr: expectedOutput,
						},
					},
				},
			})
		},
		func(response http.ResponseWriter, request *http.Request) {
			req := mockconnectionclient.ReadConnectorRequest(t, request)
			assert.Len(t, req.Messages.Ping, 1)

			mockconnectionclient.RespondWithJSON(t, response, connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					PingResponse: []connectionclient.PingResponseMessage{
						{},
					},
				},
			})
		},
	)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, "/matlab", "test-auth-token")
	proxy.SetBackend(t, backend.ConnectionDetails())

	client := newClient(t, proxy.ConnectionDetails())

	expectedProxyRequests := []mockmatlabproxy.Request{
		{Path: "/matlab/messageservice/json/state", Status: http.StatusOK},
		{Path: "/matlab/messageservice/json/secure", Status: http.StatusOK},
	}

	// Act
	pingResponse := client.Ping(t.Context(), logger)
	evalResponse, err := client.Eval(t.Context(), logger, entities.EvalRequest{
		Code: expectedCode,
	})

	// Assert
	assert.True(t, pingResponse.IsAlive)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, evalResponse.ConsoleOutput)
	assert.Equal(t, expectedProxyRequests, proxy.Requests())
}

func TestClient_Proxy_WrongToken_Fails(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()

	backend := mockconnectionclient.NewAtBasePath(t, "/matlab",
		func(response http.ResponseWriter, request *http.Request) {
			t.Error("eval reached the backend with a wrong token")
		},
		func(response http.ResponseWriter, request *http.Request) {
			t.Error("ping reached the backend with a wrong token")
		},
	)
	defer backend.Stop()

	proxy := mockmatlabproxy.New(t, "/matlab", "test-auth-token")
	proxy.SetBackend(t, backend.ConnectionDetails())

	connectionDetails := proxy.ConnectionDetails()
	connectionDetails.APIKey = "wrong-token"
	client := newClient(t, connectionDetails)
	sessionClient, ok := client.(*connectionclient.Client)
	require.True(t, ok)
	sessionClient.SetPingTimeout(50 * time.Millisecond)

	expectedLastRequest := mockmatlabproxy.Request{Path: "/matlab/messageservice/json/secure", Status: http.StatusForbidden}

	// Act
	pingResponse := client.Ping(t.Context(), logger)
	_, err := client.Eval(t.Context(), logger, entities.EvalRequest{
		Code: "disp('Hello World')",
	})

	// Assert
	assert.False(t, pingResponse.IsAlive)
	require.ErrorIs(t, err, connectionclient.ErrUnexpectedStatus)
	proxyRequests := proxy.Requests()
	require.NotEmpty(t, proxyRequests)
	assert.Equal(t, expectedLastRequest, proxyRequests[len(proxyRequests)-1])
}

func newClient(t *testing.T, connectionDetails connectionclient.ConnectionDetails) entities.MATLABSessionClient {
	application := integration.NewEmptyApplication()

	client, err := application.MATLABClientFactory.New(connectionDetails)
	require.NoError(t, err)

	return client
}
