// Copyright 2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
)

func TestRetrieveCorrelationID_HappyPath(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	expectedRequest := entities.FEvalRequest{
		Function:   matlabmanager.CorrelationIDFunction,
		NumOutputs: 1,
	}

	expectedCorrelationID := "k2m9x7q4w1n8b5v3c6z0p2r7t"

	mockClient.EXPECT().
		FEval(ctx, mockLogger.AsMockArg(), expectedRequest).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	// Act
	result := matlabmanager.RetrieveCorrelationIDForTesting(ctx, mockLogger, mockClient)

	// Assert
	assert.Equal(t, expectedCorrelationID, result)
}

func TestCorrelationIDFromOutput_HappyPath(t *testing.T) {
	testCases := []struct {
		Name       string
		Output     any
		ExpectedID string
	}{{
		Name:       "lowercase ID",
		Output:     map[string]any{"id": "k2m9x7q4w1n8b5v3c6z0p2r7t"},
		ExpectedID: "k2m9x7q4w1n8b5v3c6z0p2r7t",
	}, {
		Name:       "mixed-case ID",
		Output:     map[string]any{"id": "7Hq2Lm9XcV4tRz8NpK3wYb"},
		ExpectedID: "7Hq2Lm9XcV4tRz8NpK3wYb",
	}, {
		Name:       "other fields alongside ID",
		Output:     map[string]any{"id": "k2m9x7q4w1n8b5v3c6z0p2r7t", "other": float64(1)},
		ExpectedID: "k2m9x7q4w1n8b5v3c6z0p2r7t",
	}}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			// Act
			result := matlabmanager.CorrelationIDFromOutputForTesting(tc.Output)

			// Assert
			assert.Equal(t, tc.ExpectedID, result)
		})
	}
}

func TestCorrelationIDFromOutput_InvalidOutput_ReturnsEmpty(t *testing.T) {
	testCases := []struct {
		Name   string
		Output any
	}{{
		Name:   "bare string",
		Output: "k2m9x7q4w1n8b5v3c6z0p2r7t",
	}, {
		Name:   "number",
		Output: float64(42),
	}, {
		Name:   "nil",
		Output: nil,
	}, {
		Name:   "no id field",
		Output: map[string]any{"other": "k2m9x7q4w1n8b5v3c6z0p2r7t"},
	}, {
		Name:   "non-string id",
		Output: map[string]any{"id": float64(42)},
	}, {
		Name:   "empty id",
		Output: map[string]any{"id": ""},
	}, {
		Name:   "id with trailing newline",
		Output: map[string]any{"id": "k2m9x7q4w1n8b5v3c6z0p2r7t\n"},
	}, {
		Name:   "id with unexpected characters",
		Output: map[string]any{"id": "00000000-0000-4000-8000-000000000000"},
	}, {
		Name:   "id with non-ASCII letters",
		Output: map[string]any{"id": "示例文本"},
	}}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			// Act
			result := matlabmanager.CorrelationIDFromOutputForTesting(tc.Output)

			// Assert
			assert.Empty(t, result)
		})
	}
}

func TestRetrieveCorrelationID_NoOutputs_ReturnsEmpty(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	expectedRequest := entities.FEvalRequest{
		Function:   matlabmanager.CorrelationIDFunction,
		NumOutputs: 1,
	}

	mockClient.EXPECT().
		FEval(ctx, mockLogger.AsMockArg(), expectedRequest).
		Return(entities.FEvalResponse{}, nil).
		Once()

	// Act
	result := matlabmanager.RetrieveCorrelationIDForTesting(ctx, mockLogger, mockClient)

	// Assert
	assert.Empty(t, result)
}

func TestRetrieveCorrelationID_FEvalError_ReturnsEmpty(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	expectedRequest := entities.FEvalRequest{
		Function:   matlabmanager.CorrelationIDFunction,
		NumOutputs: 1,
	}

	mockClient.EXPECT().
		FEval(ctx, mockLogger.AsMockArg(), expectedRequest).
		Return(entities.FEvalResponse{}, assert.AnError).
		Once()

	// Act
	result := matlabmanager.RetrieveCorrelationIDForTesting(ctx, mockLogger, mockClient)

	// Assert
	assert.Empty(t, result, "FEval error must not surface as a non-empty ID")
}

func TestMATLABManager_GetSessionCorrelationID_HappyPath(t *testing.T) {
	// Arrange
	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	sessionID := entities.SessionID(7)
	expectedCorrelationID := "corr-42"

	mockSessionStore.EXPECT().
		CorrelationID(sessionID).
		Return(expectedCorrelationID).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	result := manager.GetSessionCorrelationID(sessionID)

	// Assert
	assert.Equal(t, expectedCorrelationID, result)
}

func TestMATLABManager_GetSessionCorrelationID_UnknownSession_ReturnsEmpty(t *testing.T) {
	// Arrange
	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	unknownSessionID := entities.SessionID(999)

	mockSessionStore.EXPECT().
		CorrelationID(unknownSessionID).
		Return("").
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	result := manager.GetSessionCorrelationID(unknownSessionID)

	// Assert
	assert.Empty(t, result)
}
