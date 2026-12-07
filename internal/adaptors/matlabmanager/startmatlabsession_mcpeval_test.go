// Copyright 2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionstore"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager"
	discoverymocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const mcpEvalTestFolder = "/matlab/userpath/0b9f2c3e-1111-2222-3333-444455556666"

func hasDeadline(ctx context.Context) bool {
	_, hasDeadline := ctx.Deadline()
	return hasDeadline
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_InstalledBeforeAddAndReleasedOnStop(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()
	var expectedStopCtx context.Context

	installed := false
	installedAtAdd := false
	var storedSession matlabsessionstore.ActiveSession

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(expectedCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Run(func(_ context.Context, _ entities.Logger, _ entities.MATLABSessionClient) { installed = true }).
		Return(mcpEvalTestFolder, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": "corrid"}}}, nil).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), "corrid").
		Run(func(session matlabsessionstore.ActiveSession, _ string) {
			installedAtAdd = installed
			storedSession = session
		}).
		Return(entities.SessionID(42), true, nil).
		Once()

	mockWatcher.EXPECT().
		Reread(mock.Anything).
		Return(nil).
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

	mockArtefactInstaller.EXPECT().
		Release(mock.MatchedBy(func(ctx context.Context) bool { return ctx == expectedStopCtx }), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Return(nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err, stopErr error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
		// The greeting and title run asynchronously; drain them before stopping the session.
		synctest.Wait()
		expectedStopCtx = t.Context()
		stopErr = storedSession.StopSession(expectedStopCtx, mockLogger)
	})

	// Assert
	require.NoError(t, err)
	require.NoError(t, stopErr)
	assert.Equal(t, entities.SessionID(42), sessionID)
	assert.True(t, installedAtAdd, "mcpEval must be installed before the session is stored")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_InstallFailsButExists_AttachContinuesWithoutRelease(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	installErr := errors.New("userpath is not writable")

	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(expectedCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return("", installErr).
		Once()

	mockArtefactInstaller.EXPECT().
		ArtefactsExist(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(true, nil).
		Once()

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": "corrid"}}}, nil).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
		Once()

	var storedSession matlabsessionstore.ActiveSession
	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), "corrid").
		Run(func(session matlabsessionstore.ActiveSession, _ string) { storedSession = session }).
		Return(entities.SessionID(42), true, nil).
		Once()

	mockWatcher.EXPECT().
		Reread(mock.Anything).
		Return(nil).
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

	// No Release expectation: nothing was installed, so stopping must not release a folder.

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err, stopErr error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
		synctest.Wait()
		stopErr = storedSession.StopSession(t.Context(), mockLogger)
	})

	// Assert
	require.NoError(t, err)
	require.NoError(t, stopErr)
	assert.Equal(t, entities.SessionID(42), sessionID)
	_, hasInstallErrorLog := mockLogger.ErrorLogs()["Failed to install mcpEval into MATLAB userpath"]
	assert.True(t, hasInstallErrorLog, "the install failure must be logged")
	_, hasContinueLog := mockLogger.ErrorLogs()["Continuing with the mcpEval already on the MATLAB path"]
	assert.True(t, hasContinueLog, "continuing with the existing mcpEval must be logged")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_InstallFailsAndNotOnPath_AttachFails(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	installErr := errors.New("userpath is not writable")

	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(expectedCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	// The correlation ID is read before the install, so it runs even when the install fails.
	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": "corrid"}}}, nil).
		Once()

	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return("", installErr).
		Once()

	mockArtefactInstaller.EXPECT().
		ArtefactsExist(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(false, nil).
		Once()

	// No greeting, watcher, or store add: the attach stops at the install.

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, installErr)
	assert.Equal(t, entities.SessionID(0), sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_InstallTimesOut_ExistsCheckGetsLiveContext(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(expectedCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	// The correlation ID is read before the install, so it runs even when the install fails.
	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": "corrid"}}}, nil).
		Once()

	// The install runs until its own timeout expires.
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		RunAndReturn(func(ctx context.Context, _ entities.Logger, _ entities.MATLABSessionClient) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		}).
		Once()

	// The check must not inherit the expired install context.
	mockArtefactInstaller.EXPECT().
		ArtefactsExist(mock.MatchedBy(func(ctx context.Context) bool { return hasDeadline(ctx) && ctx.Err() == nil }), mockLogger.AsMockArg(), mockSessionClient).
		Return(false, nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
	})

	// Assert
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Equal(t, entities.SessionID(0), sessionID)
	_, hasCheckErrorLog := mockLogger.ErrorLogs()["Failed to check for an existing mcpEval on the MATLAB path"]
	assert.False(t, hasCheckErrorLog, "the check must run, not fail on an expired context")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_InstallAndExistsCheckFail_AttachFails(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	installErr := errors.New("userpath is not writable")
	checkErr := errors.New("connection lost")

	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(expectedCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	// The correlation ID is read before the install, so it runs even when the install fails.
	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": "corrid"}}}, nil).
		Once()

	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return("", installErr).
		Once()

	mockArtefactInstaller.EXPECT().
		ArtefactsExist(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(false, checkErr).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, installErr)
	assert.Equal(t, entities.SessionID(0), sessionID)
	_, hasCheckErrorLog := mockLogger.ErrorLogs()["Failed to check for an existing mcpEval on the MATLAB path"]
	assert.True(t, hasCheckErrorLog, "the failed existence check must be logged")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_SessionNotAlive_DoesNotInstall(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	// No expectations: an install before the ping check fails the test.
	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(expectedCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: false}).
		Once()

	mockSessionSelector.EXPECT().
		MarkSessionAsInactive(expectedDiscovered.Details).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, matlabmanager.ErrMATLABSessionNotAlive)
	assert.Equal(t, entities.SessionID(0), sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_MCPEval_AttachContextExpiresDuringInstall_CorrelationIDAndReleaseStillWork(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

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

	mockSessionClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockSessionClient.AssertExpectations(t)

	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
		Watcher: mockWatcher,
	}

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	expectedCorrelationID := "corrid"

	// The attach context is short, as in auto mode, and the install outlasts it. It is created
	// in the synctest bubble so its timeout runs on the bubble's clock.
	const attachTimeout = 500 * time.Millisecond
	// Liveness is recorded when each call is made: AssertExpectations re-runs matchers outside
	// the bubble, where a bubble context's Err cannot be read.
	var attachCtx context.Context
	matchesAttachCtx := mock.MatchedBy(func(ctx context.Context) bool { return ctx == attachCtx })
	var correlationCtxLive, releaseCtxLive bool

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedFingerprint).
		Return(0, false).
		Once()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockClientFactory.EXPECT().
		New(expectedConnectionDetails).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(matchesAttachCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	// The correlation ID is read while the attach context is still live.
	mockSessionClient.EXPECT().
		FEval(matchesAttachCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Run(func(ctx context.Context, _ entities.Logger, _ entities.FEvalRequest) {
			correlationCtxLive = ctx.Err() == nil
		}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		RunAndReturn(func(_ context.Context, _ entities.Logger, _ entities.MATLABSessionClient) (string, error) {
			time.Sleep(2 * attachTimeout)
			return mcpEvalTestFolder, nil
		}).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(entities.SessionID(0), false, assert.AnError).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	// No original title, so the stop does not restore one.
	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return("", nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Stopping the session that failed to add must not reuse the expired attach context.
	mockArtefactInstaller.EXPECT().
		Release(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Run(func(ctx context.Context, _ entities.Logger, _ entities.MATLABSessionClient, _ string) {
			releaseCtxLive = ctx.Err() == nil
		}).
		Return(nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		var cancel context.CancelFunc
		attachCtx, cancel = context.WithTimeout(t.Context(), attachTimeout)
		defer cancel()
		sessionID, err = manager.StartMATLABSession(attachCtx, mockLogger, entities.AttachToExistingSession{})
		// Greeting and title run asynchronously; drain them before the bubble ends.
		synctest.Wait()
	})

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Equal(t, entities.SessionID(0), sessionID)
	assert.True(t, correlationCtxLive, "the correlation ID must be read before the attach context expires")
	assert.True(t, releaseCtxLive, "the release must not reuse the expired attach context")
}
