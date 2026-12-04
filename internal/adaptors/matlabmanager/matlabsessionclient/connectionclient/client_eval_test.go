// Copyright 2025-2026 The MathWorks, Inc.

package connectionclient_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestClient_Eval_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedCode := "disp('Hello World')"
	expectedOutput := "Hello World"

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			EvalResponse: []connectionclient.EvalResponseMessage{
				{
					IsError:     false,
					ResponseStr: expectedOutput,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.MatchedBy(func(body []byte) bool {
			payload, ok := parseEvalRequestBody(body)
			if !ok || len(payload.Messages.Eval) != 1 {
				return false
			}
			return payload.Messages.Eval[0].Code == expectedCode
		})).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.Eval(t.Context(), mockLogger, entities.EvalRequest{
		Code: expectedCode,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_Eval_MATLABError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedCode := "invalid_function()"
	expectedErrorMessage := "Undefined function 'invalid_function'"

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			EvalResponse: []connectionclient.EvalResponseMessage{
				{
					IsError:     true,
					ResponseStr: expectedErrorMessage,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	evalRequest := entities.EvalRequest{
		Code: expectedCode,
	}

	// Act
	response, err := client.Eval(t.Context(), mockLogger, evalRequest)

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), expectedErrorMessage)
	assert.Empty(t, response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_Eval_InvalidJSONResponse(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return([]byte("invalid json"), nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.Eval(t.Context(), mockLogger, entities.EvalRequest{Code: "ver"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal response")
	assert.Empty(t, response)
}

func TestClient_Eval_NoResponseMessages(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			EvalResponse: []connectionclient.EvalResponseMessage{},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.Eval(t.Context(), mockLogger, entities.EvalRequest{Code: "ver"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no response messages received")
	assert.Empty(t, response)
}

func TestClient_Eval_SendError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(nil, assert.AnError).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	ctx := t.Context()
	evalRequest := entities.EvalRequest{
		Code: "ver",
	}

	// Act
	response, err := client.Eval(ctx, mockLogger, evalRequest)

	// Assert
	require.Error(t, err)
	assert.Empty(t, response)
}

func TestClient_Eval_ReturnsPromptType(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedPromptType := 1

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			EvalResponse: []connectionclient.EvalResponseMessage{
				{
					IsError:     false,
					ResponseStr: "output",
					PromptType:  expectedPromptType,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.Eval(t.Context(), mockLogger, entities.EvalRequest{Code: "dbstack"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedPromptType, response.PromptType)
}

func TestClient_Eval_Error_StillReturnsPromptType(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedPromptType := 2

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			EvalResponse: []connectionclient.EvalResponseMessage{
				{
					IsError:     true,
					ResponseStr: "some error",
					PromptType:  expectedPromptType,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.Eval(t.Context(), mockLogger, entities.EvalRequest{Code: "bad_code"})

	// Assert
	require.Error(t, err)
	assert.Equal(t, expectedPromptType, response.PromptType)
}

func TestClient_Eval_ContextPropagation(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	type contextKeyType string
	const contextKey contextKeyType = "uniqueKey"
	const contextKeyValue = "uniqueValue"

	expectedContext := context.WithValue(t.Context(), contextKey, contextKeyValue)

	mockSender.EXPECT().
		Send(mock.MatchedBy(func(ctx context.Context) bool {
			return ctx.Value(contextKey) == contextKeyValue
		}), mock.Anything, mock.Anything).
		Return(nil, assert.AnError).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	evalRequest := entities.EvalRequest{
		Code: "ver",
	}

	// Act
	response, err := client.Eval(expectedContext, mockLogger, evalRequest)

	// Assert
	require.Error(t, err)
	assert.Empty(t, response)
}
