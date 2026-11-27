// Copyright 2026 The MathWorks, Inc.

package sessionselector

import (
	"errors"
	"slices"
	"sync"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/application/config"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
)

var ErrNoMATLABSessionDiscovered = errors.New("no MATLAB session discovered")

type ConfigFactory interface {
	Config() (config.Config, messages.Error)
}

type SessionDiscoverer interface {
	FromSessionDetails(logger entities.Logger, sessionDetails []byte) (sessiondiscovery.DiscoveredSession, error)
	DiscoverSessions(logger entities.Logger) []sessiondiscovery.DiscoveredSession
}

type SessionSelector struct {
	configFactory     ConfigFactory
	sessionDiscoverer SessionDiscoverer

	mu           sync.Mutex
	deadSessions map[entities.SessionFingerprint]sessiondiscovery.SessionDetails
}

func New(configFactory ConfigFactory, sessionDiscoverer SessionDiscoverer) *SessionSelector {
	return &SessionSelector{
		configFactory:     configFactory,
		sessionDiscoverer: sessionDiscoverer,
		deadSessions:      make(map[entities.SessionFingerprint]sessiondiscovery.SessionDetails),
	}
}

func (s *SessionSelector) SelectSessionToAttachTo(logger entities.Logger) (sessiondiscovery.DiscoveredSession, error) {
	config, err := s.configFactory.Config()
	if err != nil {
		return sessiondiscovery.DiscoveredSession{}, err
	}

	sessionDetails := config.MATLABSessionConnectionDetails()

	if sessionDetails != "" {
		logger.Debug("Attaching to specified existing session")

		discovered, err := s.sessionDiscoverer.FromSessionDetails(logger, []byte(sessionDetails))
		if err != nil {
			return sessiondiscovery.DiscoveredSession{}, err
		}

		return discovered, nil
	}

	logger.Debug("Discovering existing MATLAB sessions to attach to")

	// Dedupe before pruning: pruneDeadSessions keys on fingerprint, so a duplicate could
	// otherwise be compared against the dead session's ModifiedTime instead of the latest copy.
	discoveredSessions := dedupeByFingerprint(s.sessionDiscoverer.DiscoverSessions(logger))

	s.pruneDeadSessions(discoveredSessions)

	discoveredSessions = slices.DeleteFunc(discoveredSessions, func(d sessiondiscovery.DiscoveredSession) bool {
		return s.isSessionDead(d.Details.Fingerprint)
	})

	if len(discoveredSessions) == 0 {
		return sessiondiscovery.DiscoveredSession{}, ErrNoMATLABSessionDiscovered
	}

	return slices.MaxFunc(discoveredSessions, func(a, b sessiondiscovery.DiscoveredSession) int {
		return a.Details.ModifiedTime.Compare(b.Details.ModifiedTime)
	}), nil
}

// dedupeByFingerprint keeps one discovered session per fingerprint, so a session that
// appears in both discovery locations is counted once. The copy with the latest ModifiedTime
// is kept; on a tie the copy discovered first is kept. Results keep their first-seen order.
func dedupeByFingerprint(sessions []sessiondiscovery.DiscoveredSession) []sessiondiscovery.DiscoveredSession {
	indexByFingerprint := make(map[entities.SessionFingerprint]int, len(sessions))
	var deduped []sessiondiscovery.DiscoveredSession
	for _, session := range sessions {
		fingerprint := session.Details.Fingerprint
		index, seen := indexByFingerprint[fingerprint]
		if !seen {
			indexByFingerprint[fingerprint] = len(deduped)
			deduped = append(deduped, session)
			continue
		}
		if session.Details.ModifiedTime.After(deduped[index].Details.ModifiedTime) {
			deduped[index] = session
		}
	}
	return deduped
}
