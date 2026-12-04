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

func TestClient_FEval_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedFunction := "size"
	expectedArguments := []string{"a"}
	expectedNumOutputs := 2
	expectedResults := []interface{}{"result1", "result2"}

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError: false,
					Results: expectedResults,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.MatchedBy(func(body []byte) bool {
			payload, ok := parseEvalRequestBody(body)
			if !ok || len(payload.Messages.FEval) != 1 {
				return false
			}
			feval := payload.Messages.FEval[0]
			return feval.Function == expectedFunction &&
				len(feval.Arguments) == len(expectedArguments) &&
				feval.Nargout == expectedNumOutputs
		})).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{
		Function:   expectedFunction,
		Arguments:  expectedArguments,
		NumOutputs: expectedNumOutputs,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedResults, response.Outputs)
}

func TestClient_FEval_MultipleOutputs(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedFunction := "size"
	expectedArguments := []string{"a"}
	expectedNumOutputs := 2
	expectedResults := []interface{}{"2", "3"}

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError: false,
					Results: expectedResults,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.MatchedBy(func(body []byte) bool {
			payload, ok := parseEvalRequestBody(body)
			if !ok || len(payload.Messages.FEval) != 1 {
				return false
			}
			feval := payload.Messages.FEval[0]
			return feval.Function == expectedFunction &&
				len(feval.Arguments) == len(expectedArguments) &&
				feval.Nargout == expectedNumOutputs
		})).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{
		Function:   expectedFunction,
		Arguments:  expectedArguments,
		NumOutputs: expectedNumOutputs,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedResults, response.Outputs)
}

func TestClient_FEval_NoArguments(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedFunction := "rand"
	expectedNumOutputs := 1
	expectedResults := []interface{}{"0.8147"}

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError: false,
					Results: expectedResults,
				},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.MatchedBy(func(body []byte) bool {
			payload, ok := parseEvalRequestBody(body)
			if !ok || len(payload.Messages.FEval) != 1 {
				return false
			}
			feval := payload.Messages.FEval[0]
			return feval.Function == expectedFunction &&
				len(feval.Arguments) == 0 &&
				feval.Nargout == expectedNumOutputs
		})).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{
		Function:   expectedFunction,
		Arguments:  []string{},
		NumOutputs: expectedNumOutputs,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedResults, response.Outputs)
}

func TestClient_FEval_MATLABError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedErrorMessage := "Undefined function 'invalid_function'"

	faultMessage := connectionclient.Fault{Message: expectedErrorMessage}
	faultBytes, _ := json.Marshal(faultMessage)

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError:       true,
					MessageFaults: []json.RawMessage{faultBytes},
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
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{Function: "invalid_function"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), expectedErrorMessage)
	assert.Nil(t, response.Outputs)
}

func TestClient_FEval_MATLABErrorWithMultipleFaults(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedErrorMessage1 := "First error message"
	expectedErrorMessage2 := "Second error message"

	fault1Bytes, _ := json.Marshal(connectionclient.Fault{Message: expectedErrorMessage1})
	fault2Bytes, _ := json.Marshal(connectionclient.Fault{Message: expectedErrorMessage2})

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError:       true,
					MessageFaults: []json.RawMessage{fault1Bytes, fault2Bytes},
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
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{Function: "invalid_function"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), expectedErrorMessage1)
	assert.Contains(t, err.Error(), expectedErrorMessage2)
	assert.Nil(t, response.Outputs)
}

func TestClient_FEval_MATLABErrorWithNoFaults(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError:       true,
					MessageFaults: []json.RawMessage{},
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
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{Function: "invalid_function"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "response was in error state but no fault messages received")
	assert.Nil(t, response.Outputs)
}

func TestClient_FEval_NoResponseMessages(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{Function: "sum"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no response messages received")
	assert.Empty(t, response)
}

func TestClient_FEval_InvalidJSONResponse(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return([]byte("invalid json"), nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.FEval(t.Context(), mockLogger, entities.FEvalRequest{Function: "sum"})

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal response")
	assert.Empty(t, response)
}

func TestClient_FEval_SendError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(nil, assert.AnError).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	ctx := t.Context()
	fevalRequest := entities.FEvalRequest{}

	// Act
	response, err := client.FEval(ctx, mockLogger, fevalRequest)

	// Assert
	require.Error(t, err)
	assert.Empty(t, response)
}

func TestClient_FEval_ContextPropagation(t *testing.T) {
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

	fevalRequest := entities.FEvalRequest{}

	// Act
	response, err := client.FEval(expectedContext, mockLogger, fevalRequest)

	// Assert
	require.Error(t, err)
	assert.Empty(t, response)
}
