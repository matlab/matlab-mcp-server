// Copyright 2025-2026 The MathWorks, Inc.

package connectionclient_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestClient_Ping_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{
				{MessageFaults: []json.RawMessage{}},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(100 * time.Millisecond)

	// Act
	response := client.Ping(t.Context(), mockLogger)

	// Assert
	assert.True(t, response.IsAlive)
}

func TestClient_Ping_MATLABNotAvailable(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	fault := json.RawMessage(`{"message":"MATLAB is not available","faultCode":"MATLAB.PingError"}`)
	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{
				{MessageFaults: []json.RawMessage{fault}},
			},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return(responseBody, nil)

	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(40 * time.Millisecond)

	// Act
	response := client.Ping(t.Context(), mockLogger)

	// Assert
	assert.False(t, response.IsAlive)
}

func TestClient_Ping_NoResponseMessages(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{},
		},
	}
	responseBody, _ := json.Marshal(responsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return(responseBody, nil)

	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(40 * time.Millisecond)

	// Act
	response := client.Ping(t.Context(), mockLogger)

	// Assert
	assert.False(t, response.IsAlive)
}

func TestClient_Ping_InvalidJSONResponse(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return([]byte("invalid json"), nil)

	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(40 * time.Millisecond)

	// Act
	response := client.Ping(t.Context(), mockLogger)

	// Assert
	assert.False(t, response.IsAlive)
}

func TestClient_Ping_Retries(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	okResponsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{{}},
		},
	}
	okResponseBody, _ := json.Marshal(okResponsePayload)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return(nil, assert.AnError).
		Once()

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return(okResponseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(100 * time.Millisecond)

	ctx := t.Context()

	// Act
	response := client.Ping(ctx, mockLogger)

	// Assert
	assert.True(t, response.IsAlive)
}

func TestClient_Ping_Timeout(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/state", mock.Anything).
		Return(nil, assert.AnError)

	pingTimeout := 100 * time.Millisecond
	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(pingTimeout)

	ctx := t.Context()

	// Act
	start := time.Now()
	response := client.Ping(ctx, mockLogger)
	duration := time.Since(start)

	// Assert
	assert.False(t, response.IsAlive, "Should return not alive after timeout")
	assert.GreaterOrEqual(t, duration, pingTimeout, "Should have waited for at least the timeout duration")
}

func TestClient_Ping_ContextPropagation(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	type contextKeyType string
	const contextKey contextKeyType = "uniqueKey"
	const contextKeyValue = "uniqueValue"

	expectedContext := context.WithValue(t.Context(), contextKey, contextKeyValue)

	okResponsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{{}},
		},
	}
	okResponseBody, _ := json.Marshal(okResponsePayload)

	mockSender.EXPECT().
		Send(mock.MatchedBy(func(ctx context.Context) bool {
			return ctx.Value(contextKey) == contextKeyValue
		}), "/messageservice/json/state", mock.Anything).
		Return(okResponseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)
	client.SetPingRetry(10 * time.Millisecond)
	client.SetPingTimeout(100 * time.Millisecond)

	// Act
	response := client.Ping(expectedContext, mockLogger)

	// Assert
	assert.True(t, response.IsAlive)
}
