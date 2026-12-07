// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"context"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabservices/datatypes"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionstore"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ctxWithDeadline matches the context handed to greeting/title tasks, which
// asyncrunner derives from context.Background() with a timeout.
func ctxWithDeadline() interface{} {
	return mock.MatchedBy(func(ctx context.Context) bool {
		_, hasDeadline := ctx.Deadline()
		return hasDeadline
	})
}

func TestMATLABManager_StartMATLABSession_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	sessionCleanupFunc := func() error { return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	expectedCorrelationIDRequest := entities.FEvalRequest{
		Function:   matlabmanager.CorrelationIDFunction,
		NumOutputs: 1,
	}

	expectedCorrelationID := "abc123"

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), expectedCorrelationIDRequest).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		// The greeting and title run asynchronously; drain both goroutines before asserting.
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
}

func TestMATLABManager_StartMATLABSession_NoDesktop_GreetingReceivesShowMATLABDesktopFalse(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	sessionCleanupFunc := func() error { return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      false,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: false}

	expectedCtx := t.Context()

	expectedCorrelationID := "abc123"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      false,
	}

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		// The greeting and title run asynchronously; drain both goroutines before asserting.
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
}

func TestMATLABManager_StartMATLABSession_GreetingError_IsSwallowed(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	sessionCleanupFunc := func() error { return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()

	expectedCorrelationID := "corrid"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	// gate greeting behind title so the Warn write can't race with the title task formatting the logger
	titleArgsFormatted := make(chan struct{})

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Run(func(context.Context, entities.Logger, entities.MATLABSessionClient, entities.GreetingInfo) {
			close(titleArgsFormatted)
		}).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Run(func(context.Context, entities.Logger, entities.MATLABSessionClient, entities.GreetingInfo) {
			<-titleArgsFormatted
		}).
		Return(assert.AnError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		// The greeting and title run asynchronously; drain both goroutines before asserting.
		synctest.Wait()
	})

	// Assert -- the connection still succeeds even though the greeting failed.
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
	_, hasWarnLog := mockLogger.WarnLogs()["failed to display MCP connection greeting in MATLAB command window"]
	assert.True(t, hasWarnLog, "greeting failure should be logged at Warn")
}

func TestMATLABManager_StartMATLABSession_MATLABServicesError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedError := assert.AnError

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	expectedCtx := t.Context()

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(sessiondiscovery.SessionDetails{}, nil, expectedError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, sessionID)
}

func TestMATLABManager_StartMATLABSession_ClientFactoryError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "12345",
	}
	cleanupCalled := false
	sessionCleanupFunc := func() error { cleanupCalled = true; return nil }
	expectedError := assert.AnError

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	expectedCtx := t.Context()

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(nil, expectedError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, sessionID)
	assert.True(t, cleanupCalled, "session cleanup should be called when client factory fails")
}

func TestMATLABManager_StartMATLABSession_LocalSession_PopulatesSessionDetails(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)
	expectedInstanceID := "test-instance-id"

	connectionDetails := connectionclient.ConnectionDetails{
		Host:     "localhost",
		Port:     "1234",
		BasePath: "/matlab",
	}

	sessionCleanupFunc := func() error { return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: false}

	expectedCtx := t.Context()

	expectedCorrelationID := "corrid"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, expectedInstanceID), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	var capturedSession matlabsessionstore.ActiveSession
	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Run(func(session matlabsessionstore.ActiveSession, _ string) { capturedSession = session }).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
	}

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		// The greeting and title run asynchronously; drain both goroutines before asserting.
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)

	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, connectionDetails.ConnectionType, connectionDetails.Host, connectionDetails.Port, connectionDetails.BasePath, expectedInstanceID)
	capturedDetails := capturedSession.SessionDetails()
	assert.Equal(t, entities.SessionTypeUnrestricted, capturedDetails.SessionType)
	assert.Equal(t, expectedInstanceID, capturedDetails.InstanceID)
	assert.Equal(t, connectionDetails, capturedDetails.ConnectionDetails)
	assert.Equal(t, expectedFingerprint, capturedDetails.Fingerprint)
}

func TestMATLABManager_StartMATLABSession_LocalStopSession_EvalsExitThenCleanup(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	cleanupCalled := false
	sessionCleanupFunc := func() error { cleanupCalled = true; return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()

	var capturedSession matlabsessionstore.ActiveSession

	expectedCorrelationID := "corrid"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Run(func(session matlabsessionstore.ActiveSession, _ string) { capturedSession = session }).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Teardown evals exit() on the raw connector (added last, so LIFO runs it first),
	// then runs session cleanup.
	mockSessionClient.EXPECT().
		Eval(mock.Anything, mockLogger.AsMockArg(), entities.EvalRequest{Code: "exit()"}).
		Return(entities.EvalResponse{}, nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	var stopErr error
	synctest.Test(t, func(t *testing.T) {
		_, err := manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		require.NoError(t, err)
		// Greeting and title run asynchronously; drain both before teardown.
		synctest.Wait()
		stopErr = capturedSession.StopSession(t.Context(), mockLogger)
	})

	// Assert
	require.NoError(t, stopErr)
	assert.True(t, cleanupCalled, "session cleanup should run after exit() succeeds")
}

func TestMATLABManager_StartMATLABSession_LocalStopSession_EvalError_StillRunsCleanup(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	cleanupCalled := false
	sessionCleanupFunc := func() error { cleanupCalled = true; return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()
	expectedError := assert.AnError

	var capturedSession matlabsessionstore.ActiveSession

	expectedCorrelationID := "corrid"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Run(func(session matlabsessionstore.ActiveSession, _ string) { capturedSession = session }).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// exit() fails, but process cleanup must still run so the process and temp files
	// are not leaked. Its error is aggregated into StopSession's result.
	mockSessionClient.EXPECT().
		Eval(mock.Anything, mockLogger.AsMockArg(), entities.EvalRequest{Code: "exit()"}).
		Return(entities.EvalResponse{}, expectedError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	var stopErr error
	synctest.Test(t, func(t *testing.T) {
		_, err := manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		require.NoError(t, err)
		// Greeting and title run asynchronously; drain both before teardown.
		synctest.Wait()
		stopErr = capturedSession.StopSession(t.Context(), mockLogger)
	})

	// Assert
	require.ErrorIs(t, stopErr, expectedError)
	assert.True(t, cleanupCalled, "session cleanup must still run even when exit() fails")
}

func TestMATLABManager_StartMATLABSession_LocalStopSession_PendingGreetingWithDeadline_StillRunsCleanup(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	cleanupCalled := false
	sessionCleanupFunc := func() error { cleanupCalled = true; return nil }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()

	var capturedSession matlabsessionstore.ActiveSession

	expectedCorrelationID := "corrid"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Run(func(session matlabsessionstore.ActiveSession, _ string) { capturedSession = session }).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	// greeting stays pending until the test releases it, modelling a connection greeting that has not finished when teardown starts. The channel is made inside the synctest bubble so a goroutine blocked on it counts as durably blocked.
	var releaseGreeting chan struct{}

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Run(func(_ context.Context, _ entities.Logger, _ entities.MATLABSessionClient, _ entities.GreetingInfo) {
			<-releaseGreeting
		}).
		Return(nil).
		Once()

	// Teardown evals exit() on the raw connector, so it does not wait on the pending
	// greeting; with the stop context still valid, exit() succeeds and cleanup runs.
	mockSessionClient.EXPECT().
		Eval(mock.Anything, mockLogger.AsMockArg(), entities.EvalRequest{Code: "exit()"}).
		RunAndReturn(func(ctx context.Context, _ entities.Logger, _ entities.EvalRequest) (entities.EvalResponse, error) {
			return entities.EvalResponse{}, ctx.Err()
		}).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	var stopErr error
	synctest.Test(t, func(t *testing.T) {
		releaseGreeting = make(chan struct{})

		_, err := manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		require.NoError(t, err)

		// The stop context still has time left when teardown starts, but expires within
		// the greeting timeout, so anything that waits on the pending greeting burns it.
		stopCtx, cancel := context.WithTimeout(t.Context(), 1*time.Second)
		defer cancel()
		stopErr = capturedSession.StopSession(stopCtx, mockLogger)

		close(releaseGreeting)
		synctest.Wait()
	})

	// Assert
	assert.True(t, cleanupCalled, "session cleanup must run when teardown does not wait on the pending greeting")
	require.NoError(t, stopErr)
}

func TestMATLABManager_StartMATLABSession_LocalStopSession_CleanupError_IsPropagated(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockMATLABServices := &mocks.MockMATLABServices{}
	defer mockMATLABServices.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockClientFactory := &mocks.MockMATLABSessionClientFactory{}
	defer mockClientFactory.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockClientInfoProvider := &mocks.MockMCPClientInfoProvider{}
	defer mockClientInfoProvider.AssertExpectations(t)

	mockConnectionIndicator := &mocks.MockConnectionIndicator{}
	defer mockConnectionIndicator.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	expectedMATLABRoot := filepath.Join("path", "to", "matlab", "R2023a")
	expectedSessionID := entities.SessionID(123)

	connectionDetails := connectionclient.ConnectionDetails{
		Host: "localhost",
		Port: "1234",
	}

	expectedCleanupError := assert.AnError
	sessionCleanupFunc := func() error { return expectedCleanupError }

	expectedLocalSessionDetails := datatypes.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	clientInfo := entities.MCPClientInfo{Title: "Visual Studio Code", Name: "vscode"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()

	var capturedSession matlabsessionstore.ActiveSession

	expectedCorrelationID := "corrid"

	mockMATLABServices.EXPECT().
		StartLocalMATLABSession(expectedCtx, mockLogger.AsMockArg(), expectedLocalSessionDetails).
		Return(localSessionDetails(connectionDetails, "test-instance-id"), sessionCleanupFunc, nil).
		Once()

	mockClientFactory.EXPECT().
		New(connectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Run(func(session matlabsessionstore.ActiveSession, _ string) { capturedSession = session }).
		Return(expectedSessionID, true, nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// exit() succeeds, so cleanup runs and its error surfaces from StopSession.
	mockSessionClient.EXPECT().
		Eval(mock.Anything, mockLogger.AsMockArg(), entities.EvalRequest{Code: "exit()"}).
		Return(entities.EvalResponse{}, nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	startRequest := entities.LocalSessionDetails{
		MATLABRoot:             expectedMATLABRoot,
		IsStartingDirectorySet: false,
		ShowMATLABDesktop:      true,
	}

	// Act
	var stopErr error
	synctest.Test(t, func(t *testing.T) {
		_, err := manager.StartMATLABSession(expectedCtx, mockLogger, startRequest)
		require.NoError(t, err)
		// Greeting and title run asynchronously; drain both before teardown.
		synctest.Wait()
		stopErr = capturedSession.StopSession(t.Context(), mockLogger)
	})

	// Assert
	require.ErrorIs(t, stopErr, expectedCleanupError)
}

// localSessionDetails is what the local service returns for a freshly started session.
func localSessionDetails(connectionDetails connectionclient.ConnectionDetails, instanceID string) sessiondiscovery.SessionDetails {
	return sessiondiscovery.SessionDetails{
		ConnectionDetails: connectionDetails,
		SessionMetadata: entities.SessionMetadata{
			Fingerprint: entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, connectionDetails.ConnectionType, connectionDetails.Host, connectionDetails.Port, connectionDetails.BasePath, instanceID),
			InstanceID:  instanceID,
			SessionType: entities.SessionTypeUnrestricted,
		},
	}
}
