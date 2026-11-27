// Copyright 2026 The MathWorks, Inc.

package sessionselector_test

import (
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/embeddedconnector"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	configmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/application/config"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/sessionselector"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_HappyPath(t *testing.T) {
	// Arrange
	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	// Act
	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Assert
	assert.NotNil(t, attacher)
}

func TestSessionSelector_SelectSessionToAttachTo_WithSessionDetails_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	sessionDetailsJSON := `{"port":31515,"certificate":"/path/to/cert.pem","apiKey":"test-api-key"}`
	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:           "localhost",
				Port:           "31515",
				APIKey:         "test-api-key",
				CertificatePEM: []byte("cert-content"),
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return(sessionDetailsJSON).
		Once()

	mockSessionDiscoverer.EXPECT().
		FromSessionDetails(mockLogger.AsMockArg(), []byte(sessionDetailsJSON)).
		Return(expectedDiscovered, nil).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedDiscovered, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_HappyPath(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	expectedDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:           "localhost",
				Port:           "31515",
				APIKey:         "test-api-key",
				CertificatePEM: []byte("cert-content"),
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{expectedDiscovered}).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedDiscovered, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_MultipleSessionsUsesFirst(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	firstDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31515",
				APIKey: "first-api-key",
			},
		},
	}
	secondDiscovered := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31516",
				APIKey: "second-api-key",
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{firstDiscovered, secondDiscovered}).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, firstDiscovered, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_SelectsMostRecentByModifiedTime(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	olderSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31515",
				APIKey: "older-key",
			},
			SessionMetadata: entities.SessionMetadata{
				ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC),
			},
		},
	}
	newestSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31516",
				APIKey: "newest-key",
			},
			SessionMetadata: entities.SessionMetadata{
				ModifiedTime: time.Date(2026, 8, 22, 15, 30, 0, 0, time.UTC),
			},
		},
	}
	middleSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31517",
				APIKey: "middle-key",
			},
			SessionMetadata: entities.SessionMetadata{
				ModifiedTime: time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC),
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	// Return sessions in non-sorted order to verify selection logic
	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{olderSession, newestSession, middleSession}).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, newestSession, result)
}

func TestSessionSelector_SelectSessionToAttachTo_ConfigFactoryError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	mockConfigFactory.EXPECT().
		Config().
		Return(nil, messages.AnError).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.ErrorIs(t, err, messages.AnError)
	assert.Empty(t, result.Details.Host)
}

func TestSessionSelector_SelectSessionToAttachTo_WithSessionDetails_FromSessionDetailsError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	sessionDetailsJSON := `invalid json`

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return(sessionDetailsJSON).
		Once()

	mockSessionDiscoverer.EXPECT().
		FromSessionDetails(mockLogger.AsMockArg(), []byte(sessionDetailsJSON)).
		Return(sessiondiscovery.DiscoveredSession{}, assert.AnError).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, result.Details.Host)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_DeadSessionIsFiltered(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	deadSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31515",
				APIKey: "dead-key",
			},
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  123,
				ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC),
			},
		},
	}
	aliveSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31516",
				APIKey: "alive-key",
			},
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  456,
				ModifiedTime: time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	// Discovery returns the dead session with same modifiedTime — stays dead.
	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{deadSession, aliveSession}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(deadSession.Details)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, aliveSession, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_DeadSessionRevivedByModifiedTimeChange(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	originalDetails := sessiondiscovery.SessionDetails{
		ConnectionDetails: embeddedconnector.ConnectionDetails{
			Host:   "localhost",
			Port:   "31515",
			APIKey: "revived-key",
		},
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  123,
			ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC),
		},
	}

	// Discovery returns the session with an updated modifiedTime — session is revived.
	discoveredSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31515",
				APIKey: "revived-key",
			},
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  123,
				ModifiedTime: time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{discoveredSession}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(originalDetails)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, discoveredSession, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_DeadSessionRevivedByAPIKeyChangeAtSameModifiedTime(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	modifiedTime := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)

	// The file was rewritten with a new API key but the same modifiedTime.
	originalDetails := sessiondiscovery.SessionDetails{
		ConnectionDetails: embeddedconnector.ConnectionDetails{
			Host:   "localhost",
			Port:   "31515",
			APIKey: "original-key",
		},
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  123,
			ModifiedTime: modifiedTime,
		},
	}
	discoveredSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31515",
				APIKey: "rewritten-key",
			},
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  123,
				ModifiedTime: modifiedTime,
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{discoveredSession}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(originalDetails)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, discoveredSession, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_DeadSessionRevivedByCertificateChangeAtSameModifiedTime(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	modifiedTime := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)

	// The file was rewritten with a new certificate but the same key and modifiedTime.
	originalDetails := sessiondiscovery.SessionDetails{
		ConnectionDetails: embeddedconnector.ConnectionDetails{
			Host:           "localhost",
			Port:           "31515",
			APIKey:         "same-key",
			CertificatePEM: []byte("original-certificate"),
		},
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  123,
			ModifiedTime: modifiedTime,
		},
	}
	discoveredSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:           "localhost",
				Port:           "31515",
				APIKey:         "same-key",
				CertificatePEM: []byte("rewritten-certificate"),
			},
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  123,
				ModifiedTime: modifiedTime,
			},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{discoveredSession}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(originalDetails)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, discoveredSession, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_AllDeadSessionsReturnsError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	deadSession := sessiondiscovery.SessionDetails{
		ConnectionDetails: embeddedconnector.ConnectionDetails{
			Host:   "localhost",
			Port:   "31515",
			APIKey: "dead-key",
		},
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  123,
			ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC),
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	// Discovery returns the dead session with same modifiedTime — stays dead.
	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{{Details: deadSession}}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(deadSession)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.ErrorIs(t, err, sessionselector.ErrNoMATLABSessionDiscovered)
	assert.Empty(t, result.Details.Host)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_DeadSessionPrunedWhenFileDeleted(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	deadSession := sessiondiscovery.SessionDetails{
		ConnectionDetails: embeddedconnector.ConnectionDetails{
			Host:   "localhost",
			Port:   "31515",
			APIKey: "dead-key",
		},
		SessionMetadata: entities.SessionMetadata{
			Fingerprint:  123,
			ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC),
		},
	}

	aliveSession := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			ConnectionDetails: embeddedconnector.ConnectionDetails{
				Host:   "localhost",
				Port:   "31516",
				APIKey: "alive-key",
			},
			SessionMetadata: entities.SessionMetadata{
				Fingerprint:  456,
				ModifiedTime: time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(deadSession)

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Twice()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Twice()

	// First call: dead session's file is gone (not in discovery results).
	// pruneDeadSessions removes it because fingerprint 123 is absent.
	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{aliveSession}).
		Twice()

	result, err := selector.SelectSessionToAttachTo(mockLogger)
	require.NoError(t, err)
	assert.Equal(t, aliveSession, result)

	// Second call: dead entry was pruned, so if discovery were to return
	// a session with the same fingerprint it would no longer be filtered.
	// Here we just verify the selector works without errors on the second call.

	// Act
	result, err = selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, aliveSession, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_NoSessionsDiscovered(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return(nil).
		Once()

	attacher := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := attacher.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.ErrorIs(t, err, sessionselector.ErrNoMATLABSessionDiscovered)
	assert.Empty(t, result.Details.Host)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_SameSessionInBothLocationsSelectsNewerCopy(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	olderCopy := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 123, ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)},
		},
	}
	newerCopy := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 123, ModifiedTime: time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{olderCopy, newerCopy}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, newerCopy, result)
}

func TestSessionSelector_SelectSessionToAttachTo_Discovery_DeadOlderCopyDoesNotHideNewerCopy(t *testing.T) {
	// Arrange: the newer copy is listed first. Deduping before pruning keeps the newer
	// copy, so the older dead copy does not hide the session.
	mockLogger := testutils.NewInspectableLogger()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockSessionDiscoverer := &mocks.MockSessionDiscoverer{}
	defer mockSessionDiscoverer.AssertExpectations(t)

	olderCopy := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 123, ModifiedTime: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)},
		},
	}
	newerCopy := sessiondiscovery.DiscoveredSession{
		Details: sessiondiscovery.SessionDetails{
			SessionMetadata: entities.SessionMetadata{Fingerprint: 123, ModifiedTime: time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)},
		},
	}

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	mockConfig.EXPECT().
		MATLABSessionConnectionDetails().
		Return("").
		Once()

	mockSessionDiscoverer.EXPECT().
		DiscoverSessions(mockLogger.AsMockArg()).
		Return([]sessiondiscovery.DiscoveredSession{newerCopy, olderCopy}).
		Once()

	selector := sessionselector.New(mockConfigFactory, mockSessionDiscoverer)
	selector.MarkSessionAsInactive(olderCopy.Details)

	// Act
	result, err := selector.SelectSessionToAttachTo(mockLogger)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, newerCopy, result)
}
