// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"sync"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager"
	sessionstoremocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMATLABManager_StopMATLABSession_HappyPath(t *testing.T) {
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

	mockSessionClient := &sessionstoremocks.MockActiveSession{}
	defer mockSessionClient.AssertExpectations(t)

	expectedSessionID := entities.SessionID(123)
	ctx := t.Context()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		StopSession(ctx, mock.Anything).
		Return(nil).
		Once()

	mockSessionStore.EXPECT().
		Remove(expectedSessionID).
		Return(mockSessionClient, true).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	err := manager.StopMATLABSession(ctx, mockLogger, expectedSessionID)

	// Assert
	require.NoError(t, err)
}

func TestMATLABManager_StopMATLABSession_SessionStoreGetError(t *testing.T) {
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

	expectedSessionID := entities.SessionID(123)
	ctx := t.Context()
	expectedError := assert.AnError

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(nil, expectedError).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	err := manager.StopMATLABSession(ctx, mockLogger, expectedSessionID)

	// Assert
	require.ErrorIs(t, err, expectedError)
}

func TestMATLABManager_StopMATLABSession_StopSessionError(t *testing.T) {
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

	mockSessionClient := &sessionstoremocks.MockActiveSession{}
	defer mockSessionClient.AssertExpectations(t)

	expectedSessionID := entities.SessionID(123)
	ctx := t.Context()
	expectedError := assert.AnError

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(mockSessionClient, nil).
		Once()

	mockSessionClient.EXPECT().
		StopSession(ctx, mock.Anything).
		Return(expectedError).
		Once()

	mockSessionStore.EXPECT().
		Remove(expectedSessionID).
		Return(mockSessionClient, true).
		Once()

	manager := matlabmanager.New(mockConfigFactory, mockMATLABServices, mockSessionStore, mockClientFactory, mockSessionSelector, mockClientInfoProvider, mockConnectionIndicator, &mocks.MockArtefactInstaller{})

	// Act
	err := manager.StopMATLABSession(ctx, mockLogger, expectedSessionID)

	// Assert
	require.ErrorIs(t, err, expectedError)
}

func TestMATLABManager_StopMATLABSession_ConcurrentStops_StopsSessionOnce(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockSessionStore := &mocks.MockMATLABSessionStore{}
	defer mockSessionStore.AssertExpectations(t)

	mockSessionClient := &sessionstoremocks.MockActiveSession{}
	defer mockSessionClient.AssertExpectations(t)

	expectedSessionID := entities.SessionID(42)
	expectedCtx := t.Context()

	mockSessionStore.EXPECT().
		Get(expectedSessionID).
		Return(mockSessionClient, nil).
		Times(2)

	// The first removal wins and stops the session; the second finds nothing to remove.
	mockSessionStore.EXPECT().
		Remove(expectedSessionID).
		Return(mockSessionClient, true).
		Once()

	mockSessionStore.EXPECT().
		Remove(expectedSessionID).
		Return(nil, false).
		Once()

	mockSessionClient.EXPECT().
		StopSession(expectedCtx, mockLogger.AsMockArg()).
		Return(nil).
		Once()

	manager := matlabmanager.New(&mocks.MockConfigFactory{}, &mocks.MockMATLABServices{}, mockSessionStore, &mocks.MockMATLABSessionClientFactory{}, &mocks.MockSessionSelector{}, &mocks.MockMCPClientInfoProvider{}, &mocks.MockConnectionIndicator{}, &mocks.MockArtefactInstaller{})

	// Act
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			errs <- manager.StopMATLABSession(expectedCtx, mockLogger, expectedSessionID)
		})
	}
	wg.Wait()
	close(errs)

	// Assert: exactly one stop succeeds, and the other reports that the session is already stopped.
	var succeeded, alreadyStopped int
	for err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		require.ErrorContains(t, err, "already stopped")
		alreadyStopped++
	}
	assert.Equal(t, 1, succeeded)
	assert.Equal(t, 1, alreadyStopped)
}
