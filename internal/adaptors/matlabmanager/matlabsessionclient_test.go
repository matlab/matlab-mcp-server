// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/embeddedconnector"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testDetails = sessiondiscovery.SessionDetails{ //nolint:gochecknoglobals // shared read-only test fixture
	SessionMetadata: entities.SessionMetadata{
		Fingerprint: 42,
	},
}

func TestNewMATLABSession_StopSession_NoCleanupTasks(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	client := matlabmanager.NewMATLABSession(mockClient, testDetails)

	// Act
	err := client.StopSession(ctx, mockLogger)

	// Assert
	require.NoError(t, err)
}

func TestNewMATLABSession_StopSession_RunsCleanupTasks(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	taskCalled := false
	client := matlabmanager.NewMATLABSession(mockClient, testDetails)
	client.AddCleanupTask(func() error { taskCalled = true; return nil })

	// Act
	err := client.StopSession(ctx, mockLogger)

	// Assert
	require.NoError(t, err)
	assert.True(t, taskCalled, "cleanup task should be called")
}

func TestNewMATLABSession_StopSession_RunsAllTasksInLIFOOrderAndJoinsErrors(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	errFirst := fmt.Errorf("first task error: %w", assert.AnError)
	errSecond := fmt.Errorf("second task error: %w", assert.AnError)

	var order []int
	client := matlabmanager.NewMATLABSession(mockClient, testDetails)
	client.AddCleanupTask(func() error { order = append(order, 1); return errFirst })
	client.AddCleanupTask(func() error { order = append(order, 2); return errSecond })

	// Act
	err := client.StopSession(ctx, mockLogger)

	// Assert: LIFO order: task 2 runs before task 1
	assert.Equal(t, []int{2, 1}, order)
	require.ErrorIs(t, err, errFirst)
	require.ErrorIs(t, err, errSecond)
}

func TestNewMATLABSession_AddCleanupTaskWithContext_ReceivesContextAndLogger(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	mockLogger := testutils.NewInspectableLogger()
	ctx := t.Context()

	var gotCtx context.Context
	var gotLogger entities.Logger
	client := matlabmanager.NewMATLABSession(mockClient, testDetails)
	client.AddCleanupTaskWithContext(func(taskCtx context.Context, taskLogger entities.Logger) error {
		gotCtx = taskCtx
		gotLogger = taskLogger
		return nil
	})

	// Act
	err := client.StopSession(ctx, mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, ctx, gotCtx, "cleanup task should receive the StopSession context")
	assert.Equal(t, mockLogger, gotLogger, "cleanup task should receive the session logger")
}

func TestMATLABSessionClient_Fingerprint(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	expectedFingerprint := entities.SessionFingerprint(42)

	client := matlabmanager.NewMATLABSession(mockClient, testDetails)

	// Act & Assert
	assert.Equal(t, expectedFingerprint, client.Fingerprint())
}

func TestMATLABSessionClient_SessionDetails(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	details := sessiondiscovery.SessionDetails{
		SessionMetadata: entities.SessionMetadata{
			Fingerprint: 42,
			SessionType: entities.SessionTypeUnrestricted,
			InstanceID:  "test-instance",
		},
	}

	client := matlabmanager.NewMATLABSession(mockClient, details)

	// Act & Assert
	assert.Equal(t, details, client.SessionDetails())
}

func TestMATLABSessionClient_SetSessionMetadata(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	originalDetails := sessiondiscovery.SessionDetails{
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  42,
			ModifiedTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	updatedMetadata := entities.SessionMetadata{
		Fingerprint:  42,
		ModifiedTime: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}

	client := matlabmanager.NewMATLABSession(mockClient, originalDetails)

	// Act
	client.SetSessionMetadata(updatedMetadata)

	// Assert
	assert.Equal(t, updatedMetadata, client.SessionDetails().SessionMetadata)
}

func TestMATLABSessionClient_SetSessionMetadata_KeepsConnectionDetails(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	connectedDetails := sessiondiscovery.SessionDetails{
		ConnectionDetails: embeddedconnector.ConnectionDetails{APIKey: "connected-key"},
		SessionMetadata: entities.SessionMetadata{
			Fingerprint: 42,
		},
	}

	client := matlabmanager.NewMATLABSession(mockClient, connectedDetails)

	// Act
	client.SetSessionMetadata(entities.SessionMetadata{
		Fingerprint:  42,
		ModifiedTime: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	})

	// Assert
	assert.Equal(t, "connected-key", client.SessionDetails().APIKey)
	assert.Equal(t, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), client.SessionDetails().ModifiedTime)
}

func TestMATLABSessionClient_SetAndReadSessionMetadata_ConcurrentAccess(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	client := matlabmanager.NewMATLABSession(mockClient, testDetails)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Act: writers and readers run concurrently; the race detector fails the test on unsynchronized access.
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			client.SetSessionMetadata(entities.SessionMetadata{
				Fingerprint:  42,
				ModifiedTime: base.Add(time.Duration(i) * time.Second),
			})
		}()
		go func() {
			defer wg.Done()
			_ = client.SessionDetails()
		}()
	}
	wg.Wait()

	// Assert
	assert.Equal(t, entities.SessionFingerprint(42), client.SessionDetails().Fingerprint)
}
