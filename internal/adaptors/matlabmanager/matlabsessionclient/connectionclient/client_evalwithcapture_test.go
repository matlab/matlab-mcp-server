// Copyright 2025-2026 The MathWorks, Inc.

package connectionclient_test

import (
	"context"
	_ "embed"
	"encoding/base64"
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

//go:embed testdata/matlab_error.json
var matlabErrorJSON string

//go:embed testdata/matlab_error_after_warning.json
var matlabErrorAfterWarningJSON string

//go:embed testdata/multiple_matlab_errors.json
var multipleMATLABErrorsJSON string

func TestClient_EvalWithCapture_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedCode := "disp('Hello World')"
	expectedOutput := "Hello World"

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type:     "execute_result",
			MimeType: []string{"text/plain"},
			Value:    []json.RawMessage{json.RawMessage(`"` + expectedOutput + `"`)},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.MatchedBy(func(body []byte) bool {
			payload, ok := parseEvalRequestBody(body)
			if !ok || len(payload.Messages.FEval) != 1 {
				return false
			}
			feval := payload.Messages.FEval[0]
			return feval.Function == "matlab_mcp.mcpEval" &&
				len(feval.Arguments) == 1 &&
				feval.Arguments[0] == expectedCode
		})).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, entities.EvalRequest{
		Code: expectedCode,
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_EvalWithCapture_ReturnImages(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedImageData := []byte("image data")
	expectedImageBase64 := base64.StdEncoding.EncodeToString(expectedImageData)

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type:     "execute_result",
			MimeType: []string{"image/png"},
			Value:    []json.RawMessage{json.RawMessage(`"` + expectedImageBase64 + `"`)},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, entities.EvalRequest{Code: "plot(1:10)"})

	// Assert
	require.NoError(t, err)
	assert.Empty(t, response.ConsoleOutput)
	assert.Equal(t, [][]byte{expectedImageData}, response.Images)
}

func TestClient_EvalWithCapture_ReturnStreams(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	ctx := t.Context()
	evalRequest := entities.EvalRequest{
		Code: "warning('some warning')",
	}
	expectedOutput := "Warning: some warning"

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: expectedOutput,
				Name: "stderr",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(ctx, mockLogger, evalRequest)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_EvalWithCapture_MultipleStreams_SameName(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "line1\n",
				Name: "stdout",
			},
		},
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "line2\n",
				Name: "stdout",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, entities.EvalRequest{Code: "disp('line1'); disp('line2')"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "line1\nline2\n", response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_EvalWithCapture_MultipleStreams_DifferentNames(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "output",
				Name: "stdout",
			},
		},
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "Warning: warning message",
				Name: "stderr",
			},
		},
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: " continued",
				Name: "stderr",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, entities.EvalRequest{Code: "fprintf('output'); warning('warning message')"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "output\nWarning: warning message continued", response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_EvalWithCapture_MixedStreamsAndResults(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	expectedImageData := []byte("plot_image_data")
	expectedImageBase64 := base64.StdEncoding.EncodeToString(expectedImageData)

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "calculating\n",
				Name: "stdout",
			},
		},
		{
			Type:     "execute_result",
			MimeType: []string{"text/plain"},
			Value:    []json.RawMessage{json.RawMessage(`"y = 10"`)},
		},
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "more output",
				Name: "stdout",
			},
		},
		{
			Type:     "execute_result",
			MimeType: []string{"image/png"},
			Value:    []json.RawMessage{json.RawMessage(`"` + expectedImageBase64 + `"`)},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, entities.EvalRequest{Code: "x = 5; disp('calculating'); y = x * 2; plot(1:y)"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "calculating\n\ny = 10\nmore output", response.ConsoleOutput)
	assert.Equal(t, [][]byte{expectedImageData}, response.Images)
}

func TestClient_EvalWithCapture_StreamsWithInterruptionByExecuteResult(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	entries := []connectionclient.LiveEditorResponseEntry{
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "Warning: first",
				Name: "stderr",
			},
		},
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: " warning message",
				Name: "stderr",
			},
		},
		{
			Type:     "execute_result",
			MimeType: []string{"text/plain"},
			Value:    []json.RawMessage{json.RawMessage(`"x = 1"`)},
		},
		{
			Type: "stream",
			Content: struct {
				Text string `json:"text"`
				Name string `json:"name"`
			}{
				Text: "Warning: second warning",
				Name: "stderr",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponse(t, entries)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, entities.EvalRequest{Code: "warning('first'); x = 1; warning('second')"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "Warning: first warning message\nx = 1\nWarning: second warning", response.ConsoleOutput)
	assert.Nil(t, response.Images)
}

func TestClient_EvalWithCapture_MATLABError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	evalRequest := entities.EvalRequest{
		Code: "disp('before'); undefinedFnXyz()",
	}
	expectedError := connectionclient.MATLABExceptionsError{
		ConsoleOutput: "before\n",
		Exceptions: []connectionclient.MATLABException{
			{
				Identifier: "MATLAB:UndefinedFunction",
				Message:    "Unrecognized function or variable 'undefinedFnXyz'.",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponseFromJSON(t, matlabErrorJSON)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, evalRequest)

	// Assert
	var matlabError connectionclient.MATLABExceptionsError
	require.ErrorAs(t, err, &matlabError)
	require.Equal(t, expectedError, matlabError)
	assert.Empty(t, response)
}

func TestClient_EvalWithCapture_MATLABError_AfterWarning(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	evalRequest := entities.EvalRequest{
		Code: "warning('careful'); error('boom')",
	}
	expectedError := connectionclient.MATLABExceptionsError{
		ConsoleOutput: "Warning: careful",
		Exceptions: []connectionclient.MATLABException{
			{
				Message: "boom",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponseFromJSON(t, matlabErrorAfterWarningJSON)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, evalRequest)

	// Assert
	var matlabError connectionclient.MATLABExceptionsError
	require.ErrorAs(t, err, &matlabError)
	require.Equal(t, expectedError, matlabError)
	assert.Empty(t, response)
}

func TestClient_EvalWithCapture_MultipleMATLABErrors(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	evalRequest := entities.EvalRequest{
		Code: "runAll()",
	}
	expectedError := connectionclient.MATLABExceptionsError{
		Exceptions: []connectionclient.MATLABException{
			{
				Identifier: "first:id",
				Message:    "first failure",
			},
			{
				Identifier: "second:id",
				Message:    "second failure",
			},
		},
	}
	responseBody := buildEvalWithCaptureResponseFromJSON(t, multipleMATLABErrorsJSON)

	mockSender.EXPECT().
		Send(mock.Anything, "/messageservice/json/secure", mock.Anything).
		Return(responseBody, nil).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	// Act
	response, err := client.EvalWithCapture(t.Context(), mockLogger, evalRequest)

	// Assert
	var matlabError connectionclient.MATLABExceptionsError
	require.ErrorAs(t, err, &matlabError)
	require.Equal(t, expectedError, matlabError)
	assert.Empty(t, response)
}

func TestClient_EvalWithCapture_SendError(t *testing.T) {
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
	response, err := client.EvalWithCapture(ctx, mockLogger, evalRequest)

	// Assert
	require.Error(t, err)
	assert.Empty(t, response)
}

func TestClient_EvalWithCapture_ContextPropagation(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSender := mocks.NewMockSender(t)

	type contextKeyType string
	const contextKey contextKeyType = "uniqueKey"
	const contextKeyValue = "uniqueValue"

	expectedContext := context.WithValue(t.Context(), contextKey, contextKeyValue)
	expectedError := assert.AnError

	mockSender.EXPECT().
		Send(mock.MatchedBy(func(ctx context.Context) bool {
			return ctx.Value(contextKey) == contextKeyValue
		}), mock.Anything, mock.Anything).
		Return(nil, expectedError).
		Once()

	client := connectionclient.NewClientForTest(mockSender)

	evalRequest := entities.EvalRequest{
		Code: "ver",
	}

	// Act
	response, err := client.EvalWithCapture(expectedContext, mockLogger, evalRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, response)
}
