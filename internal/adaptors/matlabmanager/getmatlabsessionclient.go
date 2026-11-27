// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"fmt"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionstore"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/time/retry"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

const defaultMATLABSessionConnectionRetryInterval = 100 * time.Millisecond

func (m *MATLABManager) GetMATLABSessionClient(ctx context.Context, sessionLogger entities.Logger, sessionID entities.SessionID) (entities.MATLABSessionClient, error) {
	config, messagesErr := m.configFactory.Config()
	if messagesErr != nil {
		return nil, messagesErr
	}

	client, err := m.sessionStore.Get(sessionID)
	if err != nil {
		return nil, err
	}

	connectionTimeout := config.MATLABSessionConnectionTimeout()
	pingCtx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()

	_, err = retry.Retry(pingCtx, func() (struct{}, bool, error) {
		pingResponse := client.Ping(pingCtx, sessionLogger)
		return struct{}{}, pingResponse.IsAlive, nil
	}, retry.NewLinearRetryStrategy(m.matlabSessionConnectionRetryInterval))

	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		m.teardownDeadSession(ctx, sessionLogger, client, sessionID, connectionTimeout)
		return nil, fmt.Errorf("MATLAB session %v is not alive", sessionID)
	}

	return client, nil
}

// Runs once the ping has failed for the full timeout. The session is marked dead and removed
// before it is stopped, so only the caller that wins the removal stops it. The stop context
// ignores the caller's cancellation, because the ping context has expired, but is bounded by
// timeout.
func (m *MATLABManager) teardownDeadSession(ctx context.Context, sessionLogger entities.Logger, client matlabsessionstore.ActiveSession, sessionID entities.SessionID, timeout time.Duration) {
	m.sessionSelector.MarkSessionAsInactive(client.SessionDetails())

	session, removed := m.sessionStore.Remove(sessionID)
	if !removed {
		return
	}

	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	if err := session.StopSession(stopCtx, sessionLogger.With("session-id", sessionID)); err != nil {
		sessionLogger.WithError(err).Warn("Failed to stop dead MATLAB session")
	}
}
