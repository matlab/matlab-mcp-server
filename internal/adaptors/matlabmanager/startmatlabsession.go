// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/asyncrunner"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabservices/datatypes"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

var ErrMATLABSessionNotAlive = errors.New("session is not alive")

// ErrFingerprintCollision is returned when a discovered session has the same fingerprint as a
// stored session but a different identity.
var ErrFingerprintCollision = errors.New("MATLAB session fingerprint collides with a stored session")

const greetingTimeout = 3 * time.Second

const titleTimeout = 20 * time.Second

const mcpEvalInstallTimeout = 30 * time.Second

const mcpEvalCheckTimeout = 5 * time.Second

const attachCleanupTimeout = 10 * time.Second

func (m *MATLABManager) StartMATLABSession(ctx context.Context, sessionLogger entities.Logger, startRequest entities.SessionStartRequest) (entities.SessionID, error) {
	var zeroValue entities.SessionID

	switch request := startRequest.(type) {
	case entities.LocalSessionDetails:
		localSessionLogger := sessionLogger.With("matlab-root", request.MATLABRoot)
		details, sessionCleanup, err := m.matlabServices.StartLocalMATLABSession(
			ctx,
			localSessionLogger,
			datatypes.LocalSessionDetails{
				MATLABRoot:             request.MATLABRoot,
				IsStartingDirectorySet: request.IsStartingDirectorySet,
				StartingDirectory:      request.StartingDirectory,
				ShowMATLABDesktop:      request.ShowMATLABDesktop,
			},
		)
		if err != nil {
			return zeroValue, err
		}
		sessionClient, err := m.clientFactory.New(details.ConnectionDetails)
		if err != nil {
			if cleanupErr := sessionCleanup(); cleanupErr != nil {
				sessionLogger.WithError(cleanupErr).Error("Failed to clean up session after client factory error")
			}
			return zeroValue, err
		}
		correlationID := retrieveCorrelationID(ctx, sessionLogger, sessionClient)
		gateClient, _, _ := m.indicateConnection(sessionLogger, sessionClient, request.ShowMATLABDesktop)

		// Normal tool calls go through the greeting gate (gateClient); teardown evals
		// exit() on the raw connector so it never blocks on a pending greeting.
		session := newMATLABSession(gateClient, details)
		session.AddCleanupTask(sessionCleanup)
		// exit() is added AFTER sessionCleanup on purpose: cleanup tasks run in LIFO
		// order, so adding exit() last makes it run first. MATLAB is asked to shut down
		// gracefully before sessionCleanup waits for the process to exit (force-killing
		// on timeout) and removes the session directory. sessionCleanup still runs even
		// if exit() fails, so the process and temp files are never leaked.
		session.AddCleanupTaskWithContext(func(ctx context.Context, sessionLogger entities.Logger) error {
			_, err := sessionClient.Eval(ctx, sessionLogger, entities.EvalRequest{Code: "exit()"})
			return err
		})
		// The instance ID is a fresh UUID, so this fingerprint cannot already be in the store.
		sessionID, _, err := m.sessionStore.Add(session, correlationID)
		return sessionID, err
	case entities.AttachToExistingSession:
		sessionLogger.Info("Attaching to existing session")

		discovered, err := m.sessionSelector.SelectSessionToAttachTo(sessionLogger)
		if err != nil {
			return zeroValue, err
		}

		// Already attached: return the existing session before connecting, so the user
		// is not greeted again. Add's added=false check below covers the race where two
		// attaches both miss this check.
		if existingID, ok := m.sessionStore.SessionIDByFingerprint(discovered.Details.Fingerprint); ok {
			matches, err := m.storedSessionMatches(existingID, discovered.Details)
			if err != nil {
				return zeroValue, err
			}
			if !matches {
				sessionLogger.With("session-id", existingID).Warn("Fingerprint collision: a different session is stored under the same fingerprint")
				return zeroValue, ErrFingerprintCollision
			}
			return existingID, nil
		}

		sessionClient, err := m.clientFactory.New(discovered.Details.ConnectionDetails)
		if err != nil {
			return zeroValue, err
		}

		response := sessionClient.Ping(ctx, sessionLogger)
		if !response.IsAlive {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return zeroValue, ctxErr
			}
			m.sessionSelector.MarkSessionAsInactive(discovered.Details)
			return zeroValue, ErrMATLABSessionNotAlive
		}

		// Before the install, so it still runs within the attach context: the install has its
		// own timeout and can take longer than the attach context allows.
		correlationID := retrieveCorrelationID(ctx, sessionLogger, sessionClient)

		// Stream mcpEval into the userpath before the session is stored, so no tool call can
		// run before it is in place. If that fails but an mcpEval already resolves on the
		// MATLAB path, the attach continues with that copy.
		installCtx, cancelInstall := context.WithTimeout(context.WithoutCancel(ctx), mcpEvalInstallTimeout)
		defer cancelInstall()
		folder, err := m.artefactInstaller.Install(installCtx, sessionLogger, sessionClient)
		if err != nil {
			checkCtx, cancelCheck := context.WithTimeout(context.WithoutCancel(ctx), mcpEvalCheckTimeout)
			exists, checkErr := m.artefactInstaller.ArtefactsExist(checkCtx, sessionLogger, sessionClient)
			cancelCheck()
			sessionLogger.WithError(err).Error("Failed to install mcpEval into MATLAB userpath")
			if checkErr != nil {
				sessionLogger.WithError(checkErr).Error("Failed to check for an existing mcpEval on the MATLAB path")
			}
			if checkErr != nil || !exists {
				return zeroValue, err
			}
			sessionLogger.Error("Continuing with the mcpEval already on the MATLAB path")
			folder = ""
		}

		const showMATLABDesktop = true
		gateClient, titleTask, originalTitle := m.indicateConnection(sessionLogger, sessionClient, showMATLABDesktop)

		session := newMATLABSession(gateClient, discovered.Details)

		// Removes the uuid folder from the MATLAB path and deletes it when the session is
		// detached or stopped. Best effort: a failure is logged, not returned.
		if folder != "" {
			session.AddCleanupTaskWithContext(func(ctx context.Context, sessionLogger entities.Logger) error {
				if err := m.artefactInstaller.Release(ctx, sessionLogger, sessionClient, folder); err != nil {
					sessionLogger.WithError(err).Warn("failed to release mcpEval userpath folder")
				}
				return nil
			})
		}

		// Externally managed session: never terminate MATLAB. On detach, restore the
		// desktop title (if it was changed) on the raw connector and leave MATLAB
		// running.
		session.AddCleanupTaskWithContext(func(ctx context.Context, sessionLogger entities.Logger) error {
			if titleTask.Wait(ctx) && *originalTitle != "" {
				if err := m.connectionIndicator.RestoreTitle(ctx, sessionLogger, sessionClient, *originalTitle); err != nil {
					sessionLogger.WithError(err).Warn("failed to restore MATLAB desktop title on detach")
				}
			}
			sessionLogger.Debug("Skipping session stop for externally managed MATLAB session")
			return nil
		})

		// The watcher and its stop are part of the session before it is published, so the
		// session is complete when Add makes it visible and nothing is registered after
		// Add. The watcher's baseline mtime is taken at Start, so a change after Start is
		// reported on the next poll once the session is in the store.
		stopWatcher := discovered.Watcher.Start(m.sessionFileChangedCallback())
		session.AddCleanupTask(func() error { stopWatcher(); return nil })

		// The attach context may have expired during the install, so the stops below get their
		// own bounded context. Otherwise the Release cleanup would fail and leave the folder.
		stopUnstoredSession := func(warning string) {
			stopCtx, cancelStop := context.WithTimeout(context.WithoutCancel(ctx), attachCleanupTimeout)
			defer cancelStop()
			if stopErr := session.StopSession(stopCtx, sessionLogger); stopErr != nil {
				sessionLogger.WithError(stopErr).Warn(warning)
			}
		}

		sessionID, added, err := m.sessionStore.Add(session, correlationID)
		if err != nil {
			// The session never reached the store. Stopping it restores the title and stops
			// the watcher through its cleanup tasks.
			stopUnstoredSession("Failed to stop session after add error")
			return zeroValue, err
		}
		if !added {
			// Stop our duplicate, which restores the title it changed and stops its watcher.
			stopUnstoredSession("Failed to stop duplicate MATLAB session")
			matches, err := m.storedSessionMatches(sessionID, discovered.Details)
			if err != nil {
				return zeroValue, err
			}
			if !matches {
				sessionLogger.With("session-id", sessionID).Warn("Fingerprint collision: a different session is stored under the same fingerprint")
				return zeroValue, ErrFingerprintCollision
			}
			// Another attach stored this session first. That is expected when two attaches race.
			sessionLogger.With("session-id", sessionID).Debug("Session was attached by a concurrent request")
			return sessionID, nil
		}

		// The file may have changed between discovery and Add. Changes before the watcher
		// started were not reported, and changes while the session was not yet stored were
		// dropped by Update. Re-reading now applies them. Later changes reach the watcher
		// callback, since the watcher was started before this re-read.
		if err := discovered.Watcher.Reread(m.sessionFileChangedCallback()); err != nil {
			sessionLogger.WithError(err).Debug("Could not re-read session file after add; later changes still apply")
		}

		return sessionID, nil
	default:
		return zeroValue, fmt.Errorf("unknown request type: %T", request)
	}
}

// storedSessionMatches reports whether the session stored under sessionID is the discovered
// session.
//
// The fingerprint is a hash of the identity inputs: session type, connection type, host, port,
// base path and instance ID. Sessions with equal inputs have equal fingerprints, so they are the
// same session. Sessions with equal fingerprints and different inputs are a collision. The stored
// inputs are compared directly, not inferred from the hash, so both results are certain. The
// credentials are not identity inputs, so a session whose key was rewritten still matches itself.
//
// A port is bound by one process, so two live sessions cannot share a host and port. A stale
// session file can reuse a host and port, but the session it names is no longer running, and the
// ping then removes it.
//
// If the stored session cannot be read, it is unknown whether it matches, so the error is
// returned.
func (m *MATLABManager) storedSessionMatches(sessionID entities.SessionID, discovered sessiondiscovery.SessionDetails) (bool, error) {
	existing, err := m.sessionStore.Get(sessionID)
	if err != nil {
		return false, fmt.Errorf("could not read stored session %v: %w", sessionID, err)
	}
	stored := existing.SessionDetails()
	return stored.Fingerprint == discovered.Fingerprint &&
		stored.SessionType == discovered.SessionType &&
		stored.ConnectionType == discovered.ConnectionType &&
		stored.InstanceID == discovered.InstanceID &&
		stored.Host == discovered.Host &&
		stored.Port == discovered.Port &&
		stored.BasePath == discovered.BasePath, nil
}

func (m *MATLABManager) sessionFileChangedCallback() func(sessiondiscovery.SessionDetails) {
	return func(details sessiondiscovery.SessionDetails) {
		m.sessionStore.Update(details.Fingerprint, details.SessionMetadata)
	}
}

func (m *MATLABManager) indicateConnection(sessionLogger entities.Logger, client entities.MATLABSessionClient, showMATLABDesktop bool) (*greetingSessionClient, *asyncrunner.Task, *string) {
	greetingInfo := m.greetingInfo(showMATLABDesktop)

	greetingTask := asyncrunner.Run(context.Background(), sessionLogger, greetingTimeout,
		"failed to display MCP connection greeting in MATLAB command window",
		func(ctx context.Context) error {
			return m.connectionIndicator.ShowGreeting(ctx, sessionLogger, client, greetingInfo)
		})

	var originalTitle string
	titleTask := asyncrunner.Run(context.Background(), sessionLogger, titleTimeout,
		"failed to set MATLAB desktop title on connect",
		func(ctx context.Context) error {
			title, err := m.connectionIndicator.ApplyConnectedTitle(ctx, sessionLogger, client, greetingInfo)
			if err != nil {
				return err
			}
			originalTitle = title
			return nil
		})

	return newGreetingSessionClient(client, greetingTask), titleTask, &originalTitle
}

func (m *MATLABManager) greetingInfo(showMATLABDesktop bool) entities.GreetingInfo {
	return entities.GreetingInfo{
		ClientInfo:        m.clientInfoProvider.GetClientInfo(),
		ShowMATLABDesktop: showMATLABDesktop,
	}
}
