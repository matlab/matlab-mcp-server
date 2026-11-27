// Copyright 2026 The MathWorks, Inc.

package sessionselector

import (
	"bytes"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

// MarkSessionAsInactive marks a session as dead so it is excluded from future
// discovery results until its file is updated.
func (s *SessionSelector) MarkSessionAsInactive(details sessiondiscovery.SessionDetails) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deadSessions[details.Fingerprint] = details
}

// pruneDeadSessions removes dead set entries that are either no longer present
// in the latest discovery results (file deleted) or no longer the same session
// (ModifiedTime or credentials changed, so it is eligible for reconnection).
func (s *SessionSelector) pruneDeadSessions(discovered []sessiondiscovery.DiscoveredSession) {
	discoveredByFP := make(map[entities.SessionFingerprint]sessiondiscovery.SessionDetails, len(discovered))
	for _, d := range discovered {
		discoveredByFP[d.Details.Fingerprint] = d.Details
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for fp, deadDetails := range s.deadSessions {
		freshDetails, exists := discoveredByFP[fp]
		if !exists || !isSameDeadSession(deadDetails, freshDetails) {
			delete(s.deadSessions, fp)
		}
	}
}

// isSameDeadSession reports whether a discovered session is still the one that was marked
// dead. A rewritten API key or certificate is a new connection, so it is not the dead session
// even if the ModifiedTime is unchanged.
func isSameDeadSession(dead, fresh sessiondiscovery.SessionDetails) bool {
	return fresh.ModifiedTime.Equal(dead.ModifiedTime) &&
		fresh.APIKey == dead.APIKey &&
		bytes.Equal(fresh.CertificatePEM, dead.CertificatePEM)
}

func (s *SessionSelector) isSessionDead(fingerprint entities.SessionFingerprint) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, dead := s.deadSessions[fingerprint]
	return dead
}
