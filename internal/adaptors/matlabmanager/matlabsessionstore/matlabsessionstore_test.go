// Copyright 2025-2026 The MathWorks, Inc.

package matlabsessionstore_test

import (
	"context"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionstore"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabsessionstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ctxWithDeadline matches the context the shutdown function hands to StopSession, which it
// derives from context.Background() with a timeout.
func ctxWithDeadline() interface{} {
	return mock.MatchedBy(func(ctx context.Context) bool {
		_, hasDeadline := ctx.Deadline()
		return hasDeadline
	})
}

// newMockActiveSession returns a mock session whose Fingerprint is expected exactly
// fingerprintCalls times. The store reads the fingerprint once on each Add, once on each Remove
// that removes the session, and once when shutdown claims the session. A count of zero
// registers no expectation, so any read fails the test.
func newMockActiveSession(t *testing.T, fingerprint entities.SessionFingerprint, fingerprintCalls int) *mocks.MockActiveSession {
	m := &mocks.MockActiveSession{}
	t.Cleanup(func() { m.AssertExpectations(t) })
	if fingerprintCalls > 0 {
		m.EXPECT().
			Fingerprint().
			Return(fingerprint).
			Times(fingerprintCalls)
	}
	return m
}

func TestNew_HappyPath(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	// Act
	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Assert
	assert.NotNil(t, store)
}

func TestNew_ShutdownFunctionCallsStopSessionOnAllClients(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient1 := newMockActiveSession(t, 100, 2)
	mockClient2 := newMockActiveSession(t, 200, 2)

	mockLogger := testutils.NewInspectableLogger()

	var capturedShutdownFunc func() error

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) {
			capturedShutdownFunc = shutdownFcn
		}).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	mockClient1.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(nil).
		Once()

	mockClient2.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(nil).
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	require.NotNil(t, capturedShutdownFunc)

	_, _, err := store.Add(mockClient1, "")
	require.NoError(t, err)
	_, _, err = store.Add(mockClient2, "")
	require.NoError(t, err)

	// Act
	err = capturedShutdownFunc()

	// Assert
	assert.NoError(t, err)
}

func TestNew_GetGlobalLoggerError(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	expectedError := messages.AnError
	var capturedShutdownFunc func() error

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) {
			capturedShutdownFunc = shutdownFcn
		}).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(nil, expectedError).
		Once()

	matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	require.NotNil(t, capturedShutdownFunc)

	// Act
	err := capturedShutdownFunc()

	// Assert
	require.ErrorIs(t, err, expectedError)
}

func TestNew_ShutdownFunctionHandlesEmptyStore(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	var capturedShutdownFunc func() error

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) {
			capturedShutdownFunc = shutdownFcn
		}).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	require.NotNil(t, capturedShutdownFunc)

	// Act
	err := capturedShutdownFunc()

	// Assert
	require.NoError(t, err)
}

func TestNew_ShutdownFunctionReturnsErrorWhenStopSessionFails(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient1 := newMockActiveSession(t, 100, 2)
	mockClient2 := newMockActiveSession(t, 200, 2)

	mockLogger := testutils.NewInspectableLogger()

	expectedError := assert.AnError
	var capturedShutdownFunc func() error

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) {
			capturedShutdownFunc = shutdownFcn
		}).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	mockClient1.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(nil).
		Once()

	mockClient2.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(expectedError).
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	require.NotNil(t, capturedShutdownFunc)

	_, _, err := store.Add(mockClient1, "")
	require.NoError(t, err)
	_, _, err = store.Add(mockClient2, "")
	require.NoError(t, err)

	// Act
	err = capturedShutdownFunc()

	// Assert
	require.ErrorIs(t, err, expectedError)
}

func TestStore_Add_HappyPath(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient := newMockActiveSession(t, 42, 1)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Act
	sessionID, _, err := store.Add(mockClient, "")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.SessionID(1), sessionID)
}

func TestStore_Add_MultipleClients_ReturnsIncrementingIDs(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient1 := newMockActiveSession(t, 100, 1)
	mockClient2 := newMockActiveSession(t, 200, 1)
	mockClient3 := newMockActiveSession(t, 300, 1)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Act
	sessionID1, _, err := store.Add(mockClient1, "")
	require.NoError(t, err)
	sessionID2, _, err := store.Add(mockClient2, "")
	require.NoError(t, err)
	sessionID3, _, err := store.Add(mockClient3, "")
	require.NoError(t, err)

	// Assert
	assert.Equal(t, entities.SessionID(1), sessionID1)
	assert.Equal(t, entities.SessionID(2), sessionID2)
	assert.Equal(t, entities.SessionID(3), sessionID3)
}

func TestStore_Add_DuplicateFingerprint_ReturnsExistingID(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient1 := newMockActiveSession(t, 42, 1)
	mockClient2 := newMockActiveSession(t, 42, 1)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Act
	sessionID, _, err := store.Add(mockClient1, "")
	require.NoError(t, err)
	assert.Equal(t, entities.SessionID(1), sessionID)

	duplicateID, added, err := store.Add(mockClient2, "")

	// Assert
	require.NoError(t, err)
	assert.False(t, added)
	assert.Equal(t, sessionID, duplicateID)

	// Original session is still retrievable
	retrievedClient, err := store.Get(sessionID)
	require.NoError(t, err)
	assert.Equal(t, mockClient1, retrievedClient)
}

func TestStore_Get_HappyPath(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient := newMockActiveSession(t, 42, 1)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Act
	retrievedClient, err := store.Get(sessionID)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, mockClient, retrievedClient)
}

func TestStore_Get_NonExistentSession_ReturnsError(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	nonExistentSessionID := entities.SessionID(999)

	// Act
	retrievedClient, err := store.Get(nonExistentSessionID)

	// Assert
	require.Error(t, err)
	assert.Nil(t, retrievedClient)
	assert.Contains(t, err.Error(), "session not found")
	assert.Contains(t, err.Error(), "999")
}

func TestStore_Remove_HappyPath(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient := newMockActiveSession(t, 42, 2)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Verify client exists before removal
	retrievedClient, err := store.Get(sessionID)
	require.NoError(t, err)
	assert.Equal(t, mockClient, retrievedClient)

	// Act
	store.Remove(sessionID)

	// Assert
	retrievedClient, err = store.Get(sessionID)
	require.Error(t, err)
	assert.Nil(t, retrievedClient)
	assert.Contains(t, err.Error(), "session not found")
}

func TestStore_Remove_NonExistentSession_NoError(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	nonExistentSessionID := entities.SessionID(999)

	// Act & Assert (should not panic or error)
	store.Remove(nonExistentSessionID)
}

func TestStore_AddGetRemove_MultipleClients(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockClient1 := newMockActiveSession(t, 100, 1)
	mockClient2 := newMockActiveSession(t, 200, 2)
	mockClient3 := newMockActiveSession(t, 300, 1)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Act - Add multiple clients
	sessionID1, _, err := store.Add(mockClient1, "")
	require.NoError(t, err)
	sessionID2, _, err := store.Add(mockClient2, "")
	require.NoError(t, err)
	sessionID3, _, err := store.Add(mockClient3, "")
	require.NoError(t, err)

	// Assert - All clients can be retrieved
	retrievedClient1, err := store.Get(sessionID1)
	require.NoError(t, err)
	assert.Equal(t, mockClient1, retrievedClient1)

	retrievedClient2, err := store.Get(sessionID2)
	require.NoError(t, err)
	assert.Equal(t, mockClient2, retrievedClient2)

	retrievedClient3, err := store.Get(sessionID3)
	require.NoError(t, err)
	assert.Equal(t, mockClient3, retrievedClient3)

	// Act - Remove middle client
	store.Remove(sessionID2)

	// Assert - Client 2 is gone, but 1 and 3 remain
	retrievedClient1, err = store.Get(sessionID1)
	require.NoError(t, err)
	assert.Equal(t, mockClient1, retrievedClient1)

	retrievedClient2, err = store.Get(sessionID2)
	require.Error(t, err)
	assert.Nil(t, retrievedClient2)

	retrievedClient3, err = store.Get(sessionID3)
	require.NoError(t, err)
	assert.Equal(t, mockClient3, retrievedClient3)
}

func TestStore_Subscribe_ReceivesAddedEvent(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	mockClient := newMockActiveSession(t, 42, 1)

	// Act
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Assert
	event := <-events
	assert.Equal(t, matlabsessionstore.Added, event.Type)
	assert.Equal(t, entities.SessionFingerprint(42), event.Fingerprint)
	assert.Equal(t, sessionID, event.SessionID)
	assert.Equal(t, mockClient, event.Session)
}

func TestStore_Subscribe_ReceivesRemovedEvent(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	mockClient := newMockActiveSession(t, 42, 2)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	// Act
	store.Remove(sessionID)

	// Assert
	event := <-events
	assert.Equal(t, matlabsessionstore.Removed, event.Type)
	assert.Equal(t, entities.SessionFingerprint(42), event.Fingerprint)
	assert.Equal(t, sessionID, event.SessionID)
	assert.Equal(t, mockClient, event.Session)
}

func TestStore_Unsubscribe_StopsReceivingEvents(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	events, unsubscribe := store.Subscribe()

	// Act
	unsubscribe()

	// Assert -- channel should be closed
	_, open := <-events
	assert.False(t, open)
}

func TestStore_Update_UpdatesSessionDetails(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	mockClient := newMockActiveSession(t, 42, 1)

	updatedDetails := sessiondiscovery.SessionDetails{
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  42,
			ModifiedTime: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		},
	}
	mockClient.EXPECT().
		SessionDetails().
		Return(sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  42,
				ModifiedTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		}).
		Once()
	mockClient.EXPECT().
		SetSessionMetadata(updatedDetails.SessionMetadata).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	_, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Act
	store.Update(entities.SessionFingerprint(42), updatedDetails.SessionMetadata)
}

func TestStore_Update_PublishesUpdatedEvent(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	mockClient := newMockActiveSession(t, 42, 1)

	updatedDetails := sessiondiscovery.SessionDetails{
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  42,
			ModifiedTime: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		},
	}
	mockClient.EXPECT().
		SessionDetails().
		Return(sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  42,
				ModifiedTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		}).
		Once()
	mockClient.EXPECT().
		SetSessionMetadata(updatedDetails.SessionMetadata).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	// Act
	store.Update(entities.SessionFingerprint(42), updatedDetails.SessionMetadata)

	// Assert
	event := <-events
	assert.Equal(t, matlabsessionstore.Updated, event.Type)
	assert.Equal(t, entities.SessionFingerprint(42), event.Fingerprint)
	assert.Equal(t, sessionID, event.SessionID)
	assert.Equal(t, mockClient, event.Session)
}

func TestStore_Update_NonExistentFingerprint_IsNoOp(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Act & Assert -- should not panic
	store.Update(entities.SessionFingerprint(999), entities.SessionMetadata{})
}

func TestStore_CorrelationID_HappyPath(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	mockClient := newMockActiveSession(t, 42, 1)
	expectedCorrelationID := "session-abc-123"
	sessionID, _, err := store.Add(mockClient, expectedCorrelationID)
	require.NoError(t, err)

	// Act
	result := store.CorrelationID(sessionID)

	// Assert
	assert.Equal(t, expectedCorrelationID, result)
}

func TestStore_CorrelationID_UnknownSession_ReturnsEmpty(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)

	// Act
	result := store.CorrelationID(entities.SessionID(999))

	// Assert
	assert.Empty(t, result)
}

func TestStore_Remove_SecondRemoveReportsNothingRemoved(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	mockClient := newMockActiveSession(t, 42, 2)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Act
	removed, wasRemoved := store.Remove(sessionID)
	removedAgain, wasRemovedAgain := store.Remove(sessionID)

	// Assert
	require.True(t, wasRemoved)
	assert.Equal(t, mockClient, removed)
	assert.False(t, wasRemovedAgain)
	assert.Nil(t, removedAgain)
}

func TestStore_SessionIDByFingerprint_ReturnsStoredSessionID(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	mockClient := newMockActiveSession(t, 42, 1)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Act
	foundID, found := store.SessionIDByFingerprint(entities.SessionFingerprint(42))
	_, missing := store.SessionIDByFingerprint(entities.SessionFingerprint(999))

	// Assert
	require.True(t, found)
	assert.Equal(t, sessionID, foundID)
	assert.False(t, missing)
}

func TestStore_Shutdown_StopsEachSessionOnceAndRejectsFurtherWork(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	mockLogger := testutils.NewInspectableLogger()
	mockClient := newMockActiveSession(t, 42, 2)

	var shutdown func() error
	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) { shutdown = shutdownFcn }).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	mockClient.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(nil).
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	// Act
	require.NoError(t, shutdown())

	// Assert: the session was stopped once, and the store refuses new work.
	_, getErr := store.Get(sessionID)
	require.ErrorIs(t, getErr, matlabsessionstore.ErrStoreShuttingDown)

	mockClient2 := newMockActiveSession(t, 43, 1)
	_, _, addErr := store.Add(mockClient2, "")
	require.ErrorIs(t, addErr, matlabsessionstore.ErrStoreShuttingDown)

	removed, wasRemoved := store.Remove(sessionID)
	assert.False(t, wasRemoved)
	assert.Nil(t, removed)
}

func TestStore_Shutdown_DoesNotHoldLockWhileStopping(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	mockLogger := testutils.NewInspectableLogger()
	mockClient := newMockActiveSession(t, 42, 2)

	var shutdown func() error
	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) { shutdown = shutdownFcn }).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	stopStarted := make(chan struct{})
	releaseStop := make(chan struct{})
	mockClient.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		RunAndReturn(func(_ context.Context, _ entities.Logger) error {
			close(stopStarted)
			<-releaseStop
			return nil
		}).
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	shutdownDone := make(chan error, 1)
	go func() { shutdownDone <- shutdown() }()
	<-stopStarted

	// Act: while the session is still stopping, the store must answer without blocking.
	getReturned := make(chan error, 1)
	go func() {
		_, getErr := store.Get(sessionID)
		getReturned <- getErr
	}()

	// Assert
	select {
	case getErr := <-getReturned:
		require.ErrorIs(t, getErr, matlabsessionstore.ErrStoreShuttingDown)
	case <-time.After(5 * time.Second):
		t.Fatal("store.Get blocked while a session was being stopped during shutdown")
	}

	close(releaseStop)
	require.NoError(t, <-shutdownDone)
}

func TestStore_Update_UnchangedMetadata_PublishesNothing(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	storedMetadata := entities.SessionMetadata{
		Fingerprint:       42,
		ModifiedTime:      time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		DirectoryMappings: []entities.DirectoryMapping{{HostPath: "/a", SandboxPath: "/b", Mode: "ro"}},
		NetworkAllowList:  []string{"example.com"},
	}

	// No SetSessionMetadata expectation: an unchanged update must not touch the session.
	mockClient := newMockActiveSession(t, 42, 1)
	mockClient.EXPECT().
		SessionDetails().
		Return(sessiondiscovery.SessionDetails{SessionMetadata: storedMetadata}).
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	_, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	// Act
	store.Update(entities.SessionFingerprint(42), storedMetadata)

	// Assert
	select {
	case event := <-events:
		t.Fatalf("unexpected event published: %v", event.Type)
	default:
	}
}

func TestStore_Update_ChangedNetworkAllowList_PublishesUpdatedEvent(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	storedMetadata := entities.SessionMetadata{
		Fingerprint:      42,
		ModifiedTime:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		NetworkAllowList: []string{"example.com"},
	}
	updatedMetadata := storedMetadata
	updatedMetadata.NetworkAllowList = []string{"example.com", "example.org"}

	mockClient := newMockActiveSession(t, 42, 1)
	mockClient.EXPECT().
		SessionDetails().
		Return(sessiondiscovery.SessionDetails{SessionMetadata: storedMetadata}).
		Once()
	mockClient.EXPECT().
		SetSessionMetadata(updatedMetadata).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	_, _, err := store.Add(mockClient, "")
	require.NoError(t, err)

	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	// Act
	store.Update(entities.SessionFingerprint(42), updatedMetadata)

	// Assert
	event := <-events
	assert.Equal(t, matlabsessionstore.Updated, event.Type)
}

func TestStore_Remove_FreesFingerprintAndCorrelationID(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	firstID, _, err := store.Add(newMockActiveSession(t, 42, 2), "corr-1")
	require.NoError(t, err)

	// Act
	_, removed := store.Remove(firstID)
	require.True(t, removed)

	// Assert: the fingerprint and correlation ID are gone, so the same session is added again
	// with a new ID and its own correlation ID.
	_, stillIndexed := store.SessionIDByFingerprint(42)
	assert.False(t, stillIndexed)
	assert.Empty(t, store.CorrelationID(firstID))

	secondID, added, err := store.Add(newMockActiveSession(t, 42, 1), "corr-2")
	require.NoError(t, err)
	assert.True(t, added)
	assert.NotEqual(t, firstID, secondID)
	assert.Equal(t, "corr-2", store.CorrelationID(secondID))
}

func TestStore_Shutdown_FreesFingerprintAndCorrelationID(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	mockLogger := testutils.NewInspectableLogger()
	mockClient := newMockActiveSession(t, 42, 2)

	var shutdown func() error
	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) { shutdown = shutdownFcn }).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	mockClient.EXPECT().
		StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
		Return(nil).
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	sessionID, _, err := store.Add(mockClient, "corr-1")
	require.NoError(t, err)

	// Act
	require.NoError(t, shutdown())

	// Assert
	_, stillIndexed := store.SessionIDByFingerprint(42)
	assert.False(t, stillIndexed)
	assert.Empty(t, store.CorrelationID(sessionID))
}

func TestStore_Add_DuplicateFingerprint_PublishesNoEvent(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Return().
		Once()

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	_, _, err := store.Add(newMockActiveSession(t, 42, 1), "")
	require.NoError(t, err)

	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	// Act: a duplicate of a stored session is not added, so nothing is published.
	_, added, err := store.Add(newMockActiveSession(t, 42, 1), "")

	// Assert
	require.NoError(t, err)
	assert.False(t, added)
	select {
	case event := <-events:
		t.Fatalf("unexpected event published: %v", event.Type)
	default:
	}
}

func TestStore_Shutdown_PublishesOneRemovedEventPerSession(t *testing.T) {
	// Arrange
	mockLoggerFactory := &mocks.MockLoggerFactory{}
	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	mockLogger := testutils.NewInspectableLogger()

	var shutdown func() error
	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.AnythingOfType("func() error")).
		Run(func(shutdownFcn func() error) { shutdown = shutdownFcn }).
		Return().
		Once()

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	mockClient1 := newMockActiveSession(t, 42, 2)
	mockClient2 := newMockActiveSession(t, 43, 2)
	for _, client := range []*mocks.MockActiveSession{mockClient1, mockClient2} {
		client.EXPECT().
			StopSession(ctxWithDeadline(), mockLogger.AsMockArg()).
			Return(nil).
			Once()
	}

	store := matlabsessionstore.New(mockLoggerFactory, mockLifecycleSignaler)
	events, unsubscribe := store.Subscribe()
	defer unsubscribe()

	id1, _, err := store.Add(mockClient1, "")
	require.NoError(t, err)
	id2, _, err := store.Add(mockClient2, "")
	require.NoError(t, err)
	// Drain the two Added events.
	require.Equal(t, matlabsessionstore.Added, (<-events).Type)
	require.Equal(t, matlabsessionstore.Added, (<-events).Type)

	// Act
	require.NoError(t, shutdown())

	// Assert: exactly one Removed event for each session, and nothing else.
	removedIDs := make(map[entities.SessionID]int)
	for range 2 {
		event := <-events
		require.Equal(t, matlabsessionstore.Removed, event.Type)
		removedIDs[event.SessionID]++
	}
	assert.Equal(t, map[entities.SessionID]int{id1: 1, id2: 1}, removedIDs)
	select {
	case event := <-events:
		t.Fatalf("unexpected event published: %v", event.Type)
	default:
	}
}
