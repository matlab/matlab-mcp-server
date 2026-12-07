// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"context"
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
	sessionstoremocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionstore"
	discoverymocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_HappyPath(t *testing.T) {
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

	expectedSessionID := entities.SessionID(42)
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

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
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

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
		// The greeting and title run asynchronously; drain both goroutines before asserting.
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_PassesDiscoveredDetailsToStore(t *testing.T) {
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

	expectedSessionID := entities.SessionID(42)
	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeSandbox, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "discovered-instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata: entities.SessionMetadata{
				SessionType: entities.SessionTypeSandbox,
				InstanceID:  "discovered-instance-id",
				Fingerprint: expectedFingerprint,
			},
		},
		Watcher: mockWatcher,
	}

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}

	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}

	expectedCtx := t.Context()

	expectedCorrelationID := "corrid"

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

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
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

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
		// The greeting and title run asynchronously; drain both goroutines before asserting.
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
	assert.Equal(t, expectedDiscovered.Details, capturedSession.SessionDetails())
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_SessionSelectorError(t *testing.T) {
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

	expectedCtx := t.Context()

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(sessiondiscovery.DiscoveredSession{}, assert.AnError).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_ClientFactoryError(t *testing.T) {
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

	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "key",
		CertificatePEM: []byte("cert"),
	}
	expectedFingerprint := entities.ComputeSessionFingerprint(entities.SessionTypeUnrestricted, entities.ConnectionTypeEmbeddedConnector, expectedConnectionDetails.Host, expectedConnectionDetails.Port, "", "instance-id")
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: expectedFingerprint},
		},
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
		Return(nil, assert.AnError).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_PingFailure(t *testing.T) {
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
		Return().
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, matlabmanager.ErrMATLABSessionNotAlive)
	assert.Empty(t, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_PingCutShortByContext_DoesNotMarkSessionInactive(t *testing.T) {
	// A ping that fails because the caller's context ended says nothing about MATLAB, so the
	// session must not be marked dead.
	testCases := []struct {
		name        string
		newContext  func(t *testing.T) context.Context
		expectedErr error
	}{
		{
			name: "Cancelled",
			newContext: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
			expectedErr: context.Canceled,
		},
		{
			name: "DeadlineExceeded",
			newContext: func(t *testing.T) context.Context {
				ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
				t.Cleanup(cancel)
				return ctx
			},
			expectedErr: context.DeadlineExceeded,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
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

			expectedConnectionDetails := connectionclient.ConnectionDetails{
				Host:           "localhost",
				Port:           "31515",
				APIKey:         "test-api-key",
				CertificatePEM: []byte("cert-content"),
			}
			expectedDiscovered := sessiondiscovery.DiscoveredSession{
				Details: sessiondiscovery.SessionDetails{
					ConnectionDetails: expectedConnectionDetails,
				},
			}
			expectedCtx := tc.newContext(t)

			mockSessionSelector.EXPECT().
				SelectSessionToAttachTo(mockLogger.AsMockArg()).
				Return(expectedDiscovered, nil).
				Once()

			mockSessionStore.EXPECT().
				SessionIDByFingerprint(expectedDiscovered.Details.Fingerprint).
				Return(0, false).
				Once()

			mockClientFactory.EXPECT().
				New(expectedConnectionDetails).
				Return(mockSessionClient, nil).
				Once()

			mockSessionClient.EXPECT().
				Ping(expectedCtx, mockLogger.AsMockArg()).
				Return(entities.PingResponse{IsAlive: false}).
				Once()

			mockArtefactInstaller := &mocks.MockArtefactInstaller{}
			defer mockArtefactInstaller.AssertExpectations(t)
			manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

			// Act
			sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

			// Assert
			require.ErrorIs(t, err, tc.expectedErr)
			require.NotErrorIs(t, err, matlabmanager.ErrMATLABSessionNotAlive)
			assert.Empty(t, sessionID)
		})
	}
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_StopSession_RestoresTitleAndSkipsTeardown(t *testing.T) {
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

	expectedSessionID := entities.SessionID(42)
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

	originalTitle := "Original Title"

	expectedCtx := t.Context()
	// StopSession runs inside the synctest bubble, so its context is created there and assigned before the call.
	var expectedStopCtx context.Context

	var capturedSession matlabsessionstore.ActiveSession

	expectedCorrelationID := "corrid"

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

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Run(func(session matlabsessionstore.ActiveSession, _ string) { capturedSession = session }).
		Return(expectedSessionID, true, nil).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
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
		Return(originalTitle, nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Detaching an externally managed session restores the title but never evals exit().
	mockConnectionIndicator.EXPECT().
		RestoreTitle(mock.MatchedBy(func(ctx context.Context) bool { return ctx == expectedStopCtx }), mockLogger.AsMockArg(), mockSessionClient, originalTitle).
		Return(nil).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	mockArtefactInstaller.EXPECT().
		Release(mock.MatchedBy(func(ctx context.Context) bool { return ctx == expectedStopCtx }), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Return(nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var stopErr error
	synctest.Test(t, func(t *testing.T) {
		_, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
		require.NoError(t, err)
		// Greeting and title run asynchronously; drain both so the captured title is available before teardown.
		synctest.Wait()
		expectedStopCtx = t.Context()
		stopErr = capturedSession.StopSession(expectedStopCtx, mockLogger)
	})

	// Assert
	require.NoError(t, stopErr)
	_, hasDebugLog := mockLogger.DebugLogs()["Skipping session stop for externally managed MATLAB session"]
	assert.True(t, hasDebugLog, "should log that session stop was skipped for the externally managed session")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_AlreadyAttached_ReturnsExistingIDWithoutConnecting(t *testing.T) {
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

	expectedCtx := t.Context()
	expectedSessionID := entities.SessionID(7)
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 42},
		},
	}

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(entities.SessionFingerprint(42)).
		Return(expectedSessionID, true).
		Once()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(storedSessionWith(t, expectedDiscovered.Details), nil).
		Once()

	// No client is created, pinged, or greeted, and nothing is added to the store.

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_DuplicateAdd_StopsDuplicateAndReturnsExistingID(t *testing.T) {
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

	// The watcher starts before the session is added, and the duplicate's stop stops it.
	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)
	watcherStopped := false

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() { watcherStopped = true }).
		Once()

	existingSessionID := entities.SessionID(7)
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

	expectedCorrelationID := "corrid"

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	originalTitle := "Original Title"

	// The duplicate is stopped inside the synctest bubble, where a context from outside it
	// cannot be waited on, so the context is created in the bubble and matched by identity.
	var bubbleCtx context.Context
	matchesBubbleCtx := mock.MatchedBy(func(ctx context.Context) bool { return ctx == bubbleCtx })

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
		Ping(matchesBubbleCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	mockSessionClient.EXPECT().
		FEval(matchesBubbleCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	// The store already holds this session, so Add reports a duplicate.
	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(existingSessionID, false, nil).
		Once()

	mockSessionStore.EXPECT().
		Get(existingSessionID).
		Return(storedSessionWith(t, expectedDiscovered.Details), nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(originalTitle, nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Stopping the duplicate restores the title it changed.
	mockConnectionIndicator.EXPECT().
		RestoreTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, originalTitle).
		Return(nil).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	mockArtefactInstaller.EXPECT().
		Release(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Return(nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		bubbleCtx = t.Context()
		sessionID, err = manager.StartMATLABSession(bubbleCtx, mockLogger, entities.AttachToExistingSession{})
		// Greeting and title run asynchronously; drain them before the duplicate is stopped.
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, existingSessionID, sessionID)
	assert.True(t, watcherStopped, "stopping the duplicate must stop the watcher it started")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_DuplicateAdd_DifferentIdentity_ReturnsCollisionAndStopsDuplicate(t *testing.T) {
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

	// The watcher starts before the session is added, and the duplicate's stop stops it.
	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)
	watcherStopped := false

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() { watcherStopped = true }).
		Once()

	existingSessionID := entities.SessionID(7)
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

	expectedCorrelationID := "corrid"

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	originalTitle := "Original Title"

	// The duplicate is stopped inside the synctest bubble, where a context from outside it
	// cannot be waited on, so the context is created in the bubble and matched by identity.
	var bubbleCtx context.Context
	matchesBubbleCtx := mock.MatchedBy(func(ctx context.Context) bool { return ctx == bubbleCtx })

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
		Ping(matchesBubbleCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	mockSessionClient.EXPECT().
		FEval(matchesBubbleCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	// The store already holds this session, so Add reports a duplicate.
	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(existingSessionID, false, nil).
		Once()

	mockSessionStore.EXPECT().
		Get(existingSessionID).
		Return(storedSessionWith(t, sessiondiscovery.SessionDetails{SessionMetadata: entities.SessionMetadata{InstanceID: "a-different-instance"}}), nil).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(originalTitle, nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Stopping the duplicate restores the title it changed.
	mockConnectionIndicator.EXPECT().
		RestoreTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, originalTitle).
		Return(nil).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	mockArtefactInstaller.EXPECT().
		Release(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Return(nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		bubbleCtx = t.Context()
		sessionID, err = manager.StartMATLABSession(bubbleCtx, mockLogger, entities.AttachToExistingSession{})
		// Greeting and title run asynchronously; drain them before the duplicate is stopped.
		synctest.Wait()
	})

	// Assert
	require.ErrorIs(t, err, matlabmanager.ErrFingerprintCollision)
	assert.Zero(t, sessionID)
	assert.True(t, watcherStopped, "stopping the duplicate must stop the watcher it started")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_DuplicateAdd_LookupFails_ReturnsError(t *testing.T) {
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

	// The watcher starts before the session is added, and the duplicate's stop stops it.
	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)
	watcherStopped := false

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() { watcherStopped = true }).
		Once()

	existingSessionID := entities.SessionID(7)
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

	expectedCorrelationID := "corrid"

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	originalTitle := "Original Title"

	// The duplicate is stopped inside the synctest bubble, where a context from outside it
	// cannot be waited on, so the context is created in the bubble and matched by identity.
	var bubbleCtx context.Context
	matchesBubbleCtx := mock.MatchedBy(func(ctx context.Context) bool { return ctx == bubbleCtx })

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
		Ping(matchesBubbleCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	mockSessionClient.EXPECT().
		FEval(matchesBubbleCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	// The store already holds this session, so Add reports a duplicate.
	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(existingSessionID, false, nil).
		Once()

	mockSessionStore.EXPECT().
		Get(existingSessionID).
		Return(nil, assert.AnError).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(originalTitle, nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Stopping the duplicate restores the title it changed.
	mockConnectionIndicator.EXPECT().
		RestoreTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, originalTitle).
		Return(nil).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	mockArtefactInstaller.EXPECT().
		Release(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Return(nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		bubbleCtx = t.Context()
		sessionID, err = manager.StartMATLABSession(bubbleCtx, mockLogger, entities.AttachToExistingSession{})
		// Greeting and title run asynchronously; drain them before the duplicate is stopped.
		synctest.Wait()
	})

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Zero(t, sessionID)
	assert.True(t, watcherStopped, "stopping the duplicate must stop the watcher it started")
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_AddError_StopsSessionAndWatcher(t *testing.T) {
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

	// The watcher starts before the session is added, and the session's stop stops it.
	mockWatcher := &discoverymocks.MockSessionWatcher{}
	defer mockWatcher.AssertExpectations(t)
	watcherStopped := false

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() { watcherStopped = true }).
		Once()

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

	expectedCorrelationID := "corrid"

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	originalTitle := "Original Title"

	// The duplicate is stopped inside the synctest bubble, where a context from outside it
	// cannot be waited on, so the context is created in the bubble and matched by identity.
	var bubbleCtx context.Context
	matchesBubbleCtx := mock.MatchedBy(func(ctx context.Context) bool { return ctx == bubbleCtx })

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
		Ping(matchesBubbleCtx, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	mockSessionClient.EXPECT().
		FEval(matchesBubbleCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	// The store already holds this session, so Add reports a duplicate.
	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(entities.SessionID(0), false, assert.AnError).
		Once()

	mockClientInfoProvider.EXPECT().
		GetClientInfo().
		Return(clientInfo).
		Once()

	mockConnectionIndicator.EXPECT().
		ApplyConnectedTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(originalTitle, nil).
		Once()

	mockConnectionIndicator.EXPECT().
		ShowGreeting(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, expectedGreetingInfo).
		Return(nil).
		Once()

	// Stopping the session that failed to add restores the title it changed.
	mockConnectionIndicator.EXPECT().
		RestoreTitle(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, originalTitle).
		Return(nil).
		Once()

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	mockArtefactInstaller.EXPECT().
		Release(ctxWithDeadline(), mockLogger.AsMockArg(), mockSessionClient, mcpEvalTestFolder).
		Return(nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		bubbleCtx = t.Context()
		sessionID, err = manager.StartMATLABSession(bubbleCtx, mockLogger, entities.AttachToExistingSession{})
		// Greeting and title run asynchronously; drain them before the duplicate is stopped.
		synctest.Wait()
	})

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Equal(t, entities.SessionID(0), sessionID)
	assert.True(t, watcherStopped, "a failed add must stop the watcher it started")
}

// attachWithReread attaches to a newly stored session whose watcher re-reads with the given
// behaviour, and asserts the store update that follows Add.
func attachWithReread(t *testing.T, reread func(callback func(sessiondiscovery.SessionDetails)) error, expectUpdate *sessiondiscovery.SessionDetails) {
	t.Helper()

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

	expectedSessionID := entities.SessionID(42)
	expectedConnectionDetails := connectionclient.ConnectionDetails{
		Host:           "localhost",
		Port:           "31515",
		APIKey:         "test-api-key",
		CertificatePEM: []byte("cert-content"),
	}
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: expectedConnectionDetails,
			SessionMetadata:   entities.SessionMetadata{Fingerprint: 7},
		},
		Watcher: mockWatcher,
	}

	expectedCorrelationID := "corrid"

	clientInfo := entities.MCPClientInfo{Title: "Claude Code", Name: "claude"}
	expectedGreetingInfo := entities.GreetingInfo{ClientInfo: clientInfo, ShowMATLABDesktop: true}
	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(expectedDiscovered.Details.Fingerprint).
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

	mockSessionClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), entities.FEvalRequest{Function: matlabmanager.CorrelationIDFunction, NumOutputs: 1}).
		Return(entities.FEvalResponse{Outputs: []any{map[string]any{"id": expectedCorrelationID}}}, nil).
		Once()

	mockSessionStore.EXPECT().
		Add(mock.AnythingOfType("*matlabmanager.matlabSessionClient"), expectedCorrelationID).
		Return(expectedSessionID, true, nil).
		Once()

	mockWatcher.EXPECT().
		Start(mock.Anything).
		Return(func() {}).
		Once()

	mockWatcher.EXPECT().
		Reread(mock.Anything).
		RunAndReturn(reread).
		Once()

	if expectUpdate != nil {
		mockSessionStore.EXPECT().
			Update(expectUpdate.Fingerprint, expectUpdate.SessionMetadata).
			Return().
			Once()
	}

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

	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	mockArtefactInstaller.EXPECT().
		Install(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mockSessionClient).
		Return(mcpEvalTestFolder, nil).
		Once()
	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, mockArtefactInstaller)

	// Act
	var sessionID entities.SessionID
	var err error
	synctest.Test(t, func(t *testing.T) {
		sessionID, err = manager.StartMATLABSession(expectedCtx, mockLogger, entities.AttachToExistingSession{})
		synctest.Wait()
	})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedSessionID, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_RereadAfterAdd_AppliesChangedMetadata(t *testing.T) {
	// A file rewritten before Add is applied by the re-read that runs right after Add.
	fresh := sessiondiscovery.SessionDetails{
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  7,
			ModifiedTime: time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC),
		},
	}

	attachWithReread(t,
		func(callback func(sessiondiscovery.SessionDetails)) error {
			callback(fresh)
			return nil
		},
		&fresh,
	)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_RereadAfterAddFails_KeepsSession(t *testing.T) {
	// A failed re-read is not an attach failure; the watcher still delivers later changes.
	attachWithReread(t,
		func(_ func(sessiondiscovery.SessionDetails)) error {
			return assert.AnError
		},
		nil,
	)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_AlreadyAttachedWithDifferentIdentity_ReturnsCollision(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	expectedSessionID := entities.SessionID(7)
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 42, InstanceID: "new-instance"},
		},
	}

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(entities.SessionFingerprint(42)).
		Return(expectedSessionID, true).
		Once()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(storedSessionWith(t, sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 42, InstanceID: "old-instance"},
		}), nil).
		Once()

	// No client is created: a collision is reported before connecting.
	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	manager := matlabmanager.New(mockConfigFactory, &mocks.MockMATLABServices{}, mockSessionStore, &mocks.MockMATLABSessionClientFactory{}, mockSessionSelector, &mocks.MockMCPClientInfoProvider{}, &mocks.MockConnectionIndicator{}, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(t.Context(), mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, matlabmanager.ErrFingerprintCollision)
	assert.Zero(t, sessionID)
}

func TestMATLABManager_StartMATLABSession_AttachToExistingSession_AlreadyAttached_LookupFails_ReturnsError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	expectedSessionID := entities.SessionID(7)
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 42, InstanceID: "new-instance"},
		},
	}

	mockSessionSelector.EXPECT().
		SelectSessionToAttachTo(mockLogger.AsMockArg()).
		Return(expectedDiscovered, nil).
		Once()

	mockSessionStore.EXPECT().
		SessionIDByFingerprint(entities.SessionFingerprint(42)).
		Return(expectedSessionID, true).
		Once()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(nil, assert.AnError).
		Once()

	// No client is created: a collision is reported before connecting.
	mockArtefactInstaller := &mocks.MockArtefactInstaller{}
	defer mockArtefactInstaller.AssertExpectations(t)
	manager := matlabmanager.New(mockConfigFactory, &mocks.MockMATLABServices{}, mockSessionStore, &mocks.MockMATLABSessionClientFactory{}, mockSessionSelector, &mocks.MockMCPClientInfoProvider{}, &mocks.MockConnectionIndicator{}, mockArtefactInstaller)

	// Act
	sessionID, err := manager.StartMATLABSession(t.Context(), mockLogger, entities.AttachToExistingSession{})

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Zero(t, sessionID)
}

// storedSessionWith returns a stored session that reports the given details once.
func storedSessionWith(t *testing.T, details sessiondiscovery.SessionDetails) *sessionstoremocks.MockActiveSession {
	t.Helper()

	stored := &sessionstoremocks.MockActiveSession{}

	stored.EXPECT().
		SessionDetails().
		Return(details).
		Once()

	t.Cleanup(func() { stored.AssertExpectations(t) })
	return stored
}
