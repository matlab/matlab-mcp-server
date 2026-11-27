// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"fmt"

	"github.com/matlab/matlab-mcp-server/internal/entities"
)

func (m *MATLABManager) StopMATLABSession(ctx context.Context, sessionLogger entities.Logger, sessionID entities.SessionID) error {
	// Get reports an unknown session. Removal below is the authoritative claim.
	if _, err := m.sessionStore.Get(sessionID); err != nil {
		return err
	}

	// Remove first, so that only the caller that wins the removal stops the session and
	// concurrent stops cannot run the teardown twice. A stop, including a detach, does not
	// mark the session dead: death is only recorded when the session stops answering pings.
	session, removed := m.sessionStore.Remove(sessionID)
	if !removed {
		return fmt.Errorf("MATLAB session %v is already stopped", sessionID)
	}

	return session.StopSession(ctx, sessionLogger.With("session-id", sessionID))
}
