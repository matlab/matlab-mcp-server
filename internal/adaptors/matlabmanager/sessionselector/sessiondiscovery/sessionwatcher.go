// Copyright 2026 The MathWorks, Inc.

package sessiondiscovery

import (
	"errors"
	"sync"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/filewatcher"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

type FileWatcherFactory interface {
	New(filePath string) filewatcher.Watcher
}

// SessionWatcher adapts a generic file watcher into a session-aware watcher.
// It re-parses the file on change, verifies the fingerprint matches, and only
// then invokes the callback with the updated SessionDetails.
type SessionWatcher interface {
	Start(callback func(SessionDetails)) (stop func())
	// Reread re-parses the file now and invokes the callback with the result. It shares a lock
	// with change callbacks, so an older read is never applied after a newer one. The callback
	// must not call Reread or Start on the same watcher, because the lock is not reentrant.
	Reread(callback func(SessionDetails)) error
}

type DiscoveredSession struct {
	Details SessionDetails
	Watcher SessionWatcher
}

var errFingerprintChanged = errors.New("session file fingerprint does not match")

type sessionWatcher struct {
	inner       filewatcher.Watcher
	rediscover  func() (SessionDetails, error)
	fingerprint entities.SessionFingerprint

	// mu covers each read of the file and its callback. Reads are taken in the order the
	// lock is acquired, so an older read is never applied after a newer one. The file
	// watcher already runs one change callback at a time, so this matters mainly for
	// Reread, which can run alongside a change callback.
	mu sync.Mutex
}

func newSessionWatcher(factory FileWatcherFactory, details SessionDetails, rediscover func() (SessionDetails, error)) *sessionWatcher {
	return &sessionWatcher{
		inner:       factory.New(details.filePath),
		rediscover:  rediscover,
		fingerprint: details.Fingerprint,
	}
}

func (w *sessionWatcher) Start(callback func(SessionDetails)) (stop func()) {
	return w.inner.Start(func() {
		_ = w.Reread(callback)
	})
}

func (w *sessionWatcher) Reread(callback func(SessionDetails)) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	updated, err := w.rediscover()
	if err != nil {
		return err
	}
	if updated.Fingerprint != w.fingerprint {
		return errFingerprintChanged
	}
	callback(updated)
	return nil
}

// noOpSessionWatcher is used for explicit-config sessions that have no file to watch.
type noOpSessionWatcher struct{}

func (noOpSessionWatcher) Start(_ func(SessionDetails)) (stop func()) {
	return func() {}
}

func (noOpSessionWatcher) Reread(_ func(SessionDetails)) error {
	return nil
}
