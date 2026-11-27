// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"errors"
	"sync"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

type matlabSessionClient struct {
	entities.MATLABSessionClient
	fingerprint    entities.SessionFingerprint
	detailsMu      sync.RWMutex // guards sessionDetails; SetSessionMetadata and SessionDetails can run concurrently
	sessionDetails sessiondiscovery.SessionDetails
	cleanupTasks   []func(ctx context.Context, sessionLogger entities.Logger) error
}

// StopSession runs only the cleanup tasks registered with AddCleanupTask or
// AddCleanupTaskWithContext. Callers decide what teardown means.
func newMATLABSession(client entities.MATLABSessionClient, details sessiondiscovery.SessionDetails) *matlabSessionClient {
	return &matlabSessionClient{
		MATLABSessionClient: client,
		fingerprint:         details.Fingerprint,
		sessionDetails:      details,
	}
}

// AddCleanupTask registers a function to run during StopSession. Cleanup tasks run in
// LIFO order (the most-recently-added task runs first) and every task runs even if an
// earlier one returns an error; their errors are aggregated. Because of the LIFO
// order, a task that must run before others (such as evaluating exit() for a graceful
// shutdown ahead of process teardown) must be added last. Used for process cleanup,
// deregistering file watchers, etc.
func (c *matlabSessionClient) AddCleanupTask(task func() error) {
	c.cleanupTasks = append(c.cleanupTasks, func(_ context.Context, _ entities.Logger) error {
		return task()
	})
}

// Like AddCleanupTask, for tasks that need the StopSession context and logger, such as evaluating
// exit() in MATLAB.
func (c *matlabSessionClient) AddCleanupTaskWithContext(task func(ctx context.Context, sessionLogger entities.Logger) error) {
	c.cleanupTasks = append(c.cleanupTasks, task)
}

func (c *matlabSessionClient) Fingerprint() entities.SessionFingerprint {
	return c.fingerprint
}

func (c *matlabSessionClient) SessionDetails() sessiondiscovery.SessionDetails {
	c.detailsMu.RLock()
	defer c.detailsMu.RUnlock()
	return c.sessionDetails
}

// SetSessionMetadata replaces the metadata. The connection details are kept, because the
// session stays connected with the credentials it connected with.
func (c *matlabSessionClient) SetSessionMetadata(metadata entities.SessionMetadata) {
	c.detailsMu.Lock()
	defer c.detailsMu.Unlock()
	c.sessionDetails.SessionMetadata = metadata
}

func (c *matlabSessionClient) StopSession(ctx context.Context, sessionLogger entities.Logger) error {
	var errs []error
	for i := len(c.cleanupTasks) - 1; i >= 0; i-- {
		if err := c.cleanupTasks[i](ctx, sessionLogger); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
