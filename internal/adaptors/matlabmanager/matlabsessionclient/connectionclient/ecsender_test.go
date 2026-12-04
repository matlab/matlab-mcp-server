// Copyright 2026 The MathWorks, Inc.

package connectionclient_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	httpclientmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/http/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestECSender_Send_HappyPath(t *testing.T) {
	// Arrange
	mockHttpClient := httpclientmocks.NewMockHttpClient(t)

	expectedBody := []byte(`{"some":"payload"}`)
	expectedResponseBody := []byte(`{"some":"response"}`)

	mockHttpClient.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			if req.URL.String() != "https://localhost:9910/messageservice/json/secure" {
				return false
			}
			if req.Header.Get("mwapikey") != "test-api-key" {
				return false
			}
			if req.Header.Get("mwi-auth-token") != "" {
				return false
			}
			if req.Header.Get("Content-Type") != "application/json" {
				return false
			}
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return false
			}
			return bytes.Equal(body, expectedBody)
		})).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(expectedResponseBody)),
		}, nil).
		Once()

	sender := connectionclient.NewECSenderForTest("localhost", "9910", "", "test-api-key", mockHttpClient)

	// Act
	responseBody, err := sender.Send(t.Context(), "/messageservice/json/secure", expectedBody)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedResponseBody, responseBody)
}

func TestECSender_Send_AppliesBasePath(t *testing.T) {
	// Arrange
	mockHttpClient := httpclientmocks.NewMockHttpClient(t)

	mockHttpClient.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return req.URL.String() == "https://localhost:9910/matlab/messageservice/json/secure"
		})).
		Return(&http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(nil)),
		}, nil).
		Once()

	sender := connectionclient.NewECSenderForTest("localhost", "9910", "/matlab", "test-api-key", mockHttpClient)

	// Act
	_, err := sender.Send(t.Context(), "/messageservice/json/secure", nil)

	// Assert
	require.NoError(t, err)
}

func TestECSender_Send_DoError(t *testing.T) {
	// Arrange
	mockHttpClient := httpclientmocks.NewMockHttpClient(t)

	mockHttpClient.EXPECT().
		Do(mock.Anything).
		Return(nil, assert.AnError).
		Once()

	sender := connectionclient.NewECSenderForTest("localhost", "9910", "", "test-api-key", mockHttpClient)

	// Act
	responseBody, err := sender.Send(t.Context(), "/messageservice/json/secure", nil)

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, responseBody)
}

func TestECSender_Send_NonOKStatus(t *testing.T) {
	// Arrange
	mockHttpClient := httpclientmocks.NewMockHttpClient(t)

	mockHttpClient.EXPECT().
		Do(mock.Anything).
		Return(&http.Response{
			StatusCode: http.StatusInternalServerError,
			Status:     "500 Internal Server Error",
			Body:       io.NopCloser(bytes.NewReader(nil)),
		}, nil).
		Once()

	sender := connectionclient.NewECSenderForTest("localhost", "9910", "", "test-api-key", mockHttpClient)

	// Act
	responseBody, err := sender.Send(t.Context(), "/messageservice/json/secure", nil)

	// Assert
	require.ErrorIs(t, err, connectionclient.ErrUnexpectedStatus)
	assert.Nil(t, responseBody)
}
