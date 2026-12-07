// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	configmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/application/config"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager"
	sessionstoremocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMATLABManager_GetMATLABSessionClient_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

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

	mockSessionClient := &sessionstoremocks.MockActiveSession{}
	defer mockSessionClient.AssertExpectations(t)

	expectedSessionID := entities.SessionID(123)
	ctx := t.Context()

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionTimeout().
		Return(5 * time.Second).
		Once()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		Ping(mock.Anything, mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: true}).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	client, err := manager.GetMATLABSessionClient(ctx, mockLogger, expectedSessionID)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, mockSessionClient, client)
}

func TestMATLABManager_GetMATLABSessionClient_Retries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		mockLogger := testutils.NewInspectableLogger()

		mockConfigFactory := &mocks.MockConfigFactory{}
		defer mockConfigFactory.AssertExpectations(t)

		mockConfig := &configmocks.MockConfig{}
		defer mockConfig.AssertExpectations(t)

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

		mockSessionClient := &sessionstoremocks.MockActiveSession{}
		defer mockSessionClient.AssertExpectations(t)

		expectedSessionID := entities.SessionID(123)
		ctx := t.Context()
		retryInterval := 200 * time.Millisecond
		retryTimeout := 300 * time.Millisecond

		mockConfigFactory.EXPECT().
			Config().
			Return(mockConfig, nil).
			Once()

		mockConfig.EXPECT().
			MATLABSessionConnectionTimeout().
			Return(retryTimeout).
			Once()

		mockSessionStore.EXPECT().
			Get(expectedSessionID).
			Return(mockSessionClient, nil).
			Once()

		mockSessionClient.EXPECT().
			Ping(mock.Anything, mockLogger.AsMockArg()).
			Return(entities.PingResponse{IsAlive: false}).
			Once()

		mockSessionClient.EXPECT().
			Ping(mock.Anything, mockLogger.AsMockArg()).
			Return(entities.PingResponse{IsAlive: true}).
			Once()

		manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})
		manager.SetMATLABSessionConnectionRetryInterval(retryInterval)

		// Act
		client, err := manager.GetMATLABSessionClient(ctx, mockLogger, expectedSessionID)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, mockSessionClient, client)
	})
}

func TestMATLABManager_GetMATLABSessionClient_RetryExhausted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		mockLogger := testutils.NewInspectableLogger()

		mockConfigFactory := &mocks.MockConfigFactory{}
		defer mockConfigFactory.AssertExpectations(t)

		mockConfig := &configmocks.MockConfig{}
		defer mockConfig.AssertExpectations(t)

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

		mockSessionClient := &sessionstoremocks.MockActiveSession{}
		defer mockSessionClient.AssertExpectations(t)

		expectedSessionID := entities.SessionID(123)
		expectedSessionDetails := sessiondiscovery.SessionDetails{}
		ctx := t.Context()
		retryInterval := 200 * time.Millisecond
		retryTimeout := 300 * time.Millisecond

		mockConfigFactory.EXPECT().
			Config().
			Return(mockConfig, nil).
			Once()

		mockConfig.EXPECT().
			MATLABSessionConnectionTimeout().
			Return(retryTimeout).
			Once()

		mockSessionStore.EXPECT().
			Get(expectedSessionID).
			Return(mockSessionClient, nil).
			Once()

		mockSessionClient.EXPECT().
			Ping(mock.Anything, mockLogger.AsMockArg()).
			Return(entities.PingResponse{IsAlive: false}).
			Twice()

		// Once the connection timeout expires, the session is marked inactive, removed
		// from the store, and stopped.
		mockSessionClient.EXPECT().
			SessionDetails().
			Return(expectedSessionDetails).
			Once()

		mockSessionSelector.EXPECT().
			MarkSessionAsInactive(expectedSessionDetails).
			Return().
			Once()

		mockSessionStore.EXPECT().
			Remove(expectedSessionID).
			Return(mockSessionClient, true).
			Once()

		mockSessionClient.EXPECT().
			StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
			Return(nil).
			Once()

		manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})
		manager.SetMATLABSessionConnectionRetryInterval(retryInterval)

		// Act
		client, err := manager.GetMATLABSessionClient(ctx, mockLogger, expectedSessionID)

		// Assert
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not alive")
		assert.Nil(t, client)
	})
}

func TestMATLABManager_GetMATLABSessionClient_ConfigFactoryError(t *testing.T) {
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

	expectedSessionID := entities.SessionID(123)
	ctx := t.Context()

	mockConfigFactory.EXPECT().
		Config().
		Return(nil, messages.AnError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	client, err := manager.GetMATLABSessionClient(ctx, mockLogger, expectedSessionID)

	// Assert
	require.ErrorIs(t, err, messages.AnError)
	assert.Nil(t, client)
}

func TestMATLABManager_GetMATLABSessionClient_SessionStoreError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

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

	expectedSessionID := entities.SessionID(123)
	ctx := t.Context()
	expectedError := assert.AnError

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(nil, expectedError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	client, err := manager.GetMATLABSessionClient(ctx, mockLogger, expectedSessionID)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Nil(t, client)
}

func TestMATLABManager_GetMATLABSessionClient_ConcurrentExpiry_StopsSessionOnce(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockSessionClient := &sessionstoremocks.MockActiveSession{}
	defer mockSessionClient.AssertExpectations(t)

	expectedSessionID := entities.SessionID(123)
	expectedSessionDetails := sessiondiscovery.SessionDetails{}

	// The retry interval is longer than the connection timeout, so each call pings exactly once
	// before its deadline expires. That keeps the ping count fixed.
	const connectionTimeout = 50 * time.Millisecond
	const retryInterval = time.Hour

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Times(2)

	mockConfig.EXPECT().
		MATLABSessionConnectionTimeout().
		Return(connectionTimeout).
		Times(2)

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(mockSessionClient, nil).
		Times(2)

	mockSessionClient.EXPECT().
		Ping(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(entities.PingResponse{IsAlive: false}).
		Times(2)

	// Each call marks the session dead before it tries to remove it.
	mockSessionClient.EXPECT().
		SessionDetails().
		Return(expectedSessionDetails).
		Times(2)

	mockSessionSelector.EXPECT().
		MarkSessionAsInactive(expectedSessionDetails).
		Return().
		Times(2)

	// The first removal wins and tears the session down; the second finds nothing to remove.
	mockSessionStore.EXPECT().
		Remove(expectedSessionID).
		Return(mockSessionClient, true).
		Once()

	mockSessionStore.EXPECT().
		Remove(expectedSessionID).
		Return(nil, false).
		Once()

	mockSessionClient.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, &mocks.MockMATLABServices{}, mockSessionStore, &mocks.MockMATLABSessionClientFactory{}, mockSessionSelector, &mocks.MockMCPClientInfoProvider{}, &mocks.MockConnectionIndicator{}, &mocks.MockArtefactInstaller{})
	manager.SetMATLABSessionConnectionRetryInterval(retryInterval)

	// Act
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			_, err := manager.GetMATLABSessionClient(t.Context(), mockLogger, expectedSessionID)
			assert.Error(t, err)
		})
	}
	wg.Wait()
}

func TestMATLABManager_GetMATLABSessionClient_CancelledContext_ReturnsContextErrorWithoutTeardown(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	// No MarkSessionAsInactive, Remove, or StopSession expectations: the caller gave up, so the
	// session must not be torn down. An unexpected call fails the test.
	mockSessionSelector := &mocks.MockSessionSelector{}
	defer mockSessionSelector.AssertExpectations(t)

	mockSessionClient := &sessionstoremocks.MockActiveSession{}
	defer mockSessionClient.AssertExpectations(t)

	expectedSessionID := entities.SessionID(123)

	// No Ping expectation either: retry.Retry checks the context before its first attempt, so a
	// call whose context is already cancelled never pings.
	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionTimeout().
		Return(time.Second).
		Once()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(mockSessionClient, nil).
		Once()

	manager := matlabmanager.New(mockConfigFactory, &mocks.MockMATLABServices{}, mockSessionStore, &mocks.MockMATLABSessionClientFactory{}, mockSessionSelector, &mocks.MockMCPClientInfoProvider{}, &mocks.MockConnectionIndicator{}, &mocks.MockArtefactInstaller{})
	manager.SetMATLABSessionConnectionRetryInterval(5 * time.Millisecond)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// Act
	client, err := manager.GetMATLABSessionClient(ctx, mockLogger, expectedSessionID)

	// Assert
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, client)
}
