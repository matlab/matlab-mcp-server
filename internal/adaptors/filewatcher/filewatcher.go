// Copyright 2026 The MathWorks, Inc.

package filewatcher

import (
	"sync"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
	"github.com/matlab/matlab-mcp-server/internal/messages"
)

// The stop function only exists once Start has returned, so stop cannot run before start.
type Watcher interface {
	Start(callback func()) (stop func())
}

type watcherID int64

type watchEntry struct {
	filePath  string
	lastMtime time.Time
	callback  func()
	// statFailed records that the last stat failed, so the callback fires once on the
	// transition to missing rather than on every tick. Guarded by PollingWatcherFactory.mu.
	statFailed bool
	// callbackRunning is set while a callback is in flight. A change seen meanwhile is
	// deferred to a later tick rather than dropped. Guarded by PollingWatcherFactory.mu.
	callbackRunning bool
}

// All watchers share one polling goroutine, started on the first Start. The factory is one-shot:
// it cannot be reused after Shutdown.
type PollingWatcherFactory struct {
	interval      time.Duration
	osLayer       OSLayer
	loggerFactory LoggerFactory
	mu            sync.Mutex
	entries       map[watcherID]*watchEntry
	nextID        watcherID
	stop          chan struct{}
	running       bool
	shutdown      bool
}

type OSLayer interface {
	Stat(filePath string) (osfacade.FileInfo, error)
}

type LifecycleSignaler interface {
	AddShutdownFunction(shutdownFcn func() error)
}

type LoggerFactory interface {
	GetGlobalLogger() (entities.Logger, messages.Error)
}

const defaultPollInterval = 1 * time.Second

func newPollingWatcherFactory(interval time.Duration, osLayer OSLayer, loggerFactory LoggerFactory) *PollingWatcherFactory {
	return &PollingWatcherFactory{
		interval:      interval,
		osLayer:       osLayer,
		loggerFactory: loggerFactory,
		entries:       make(map[watcherID]*watchEntry),
		stop:          make(chan struct{}),
	}
}

func New(osLayer OSLayer, lifecycleSignaler LifecycleSignaler, loggerFactory LoggerFactory) *PollingWatcherFactory {
	factory := newPollingWatcherFactory(defaultPollInterval, osLayer, loggerFactory)
	lifecycleSignaler.AddShutdownFunction(func() error {
		factory.Shutdown()
		return nil
	})
	return factory
}

// logDebug records a debug message about a failed stat. Logging is best effort: if the
// global logger is unavailable, the message is dropped.
func (f *PollingWatcherFactory) logDebug(err error, filePath string, message string) {
	logger, messagesErr := f.loggerFactory.GetGlobalLogger()
	if messagesErr != nil {
		return
	}
	logger.WithError(err).With("filePath", filePath).Debug(message)
}

// No OS resources are allocated until Start is called.
func (f *PollingWatcherFactory) New(filePath string) Watcher {
	f.mu.Lock()
	id := f.nextID
	f.nextID++
	f.mu.Unlock()

	return &pollingWatcher{
		factory:  f,
		id:       id,
		filePath: filePath,
	}
}

// Shutdown stops the polling goroutine and drops all registered watchers. Watchers
// started after Shutdown are inert. Shutdown is idempotent.
func (f *PollingWatcherFactory) Shutdown() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.shutdown {
		return
	}
	f.shutdown = true
	if f.running {
		close(f.stop)
		f.running = false
	}
	clear(f.entries)
}

func (f *PollingWatcherFactory) register(id watcherID, entry *watchEntry) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.shutdown {
		return false
	}
	f.entries[id] = entry
	if !f.running {
		f.running = true
		go f.poll()
	}
	return true
}

func (f *PollingWatcherFactory) unregister(id watcherID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.entries, id)
}

func (f *PollingWatcherFactory) poll() {
	ticker := time.NewTicker(f.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			f.mu.Lock()
			snapshot := make(map[watcherID]*watchEntry, len(f.entries))
			for id, e := range f.entries {
				snapshot[id] = e
			}
			f.mu.Unlock()

			for id, e := range snapshot {
				info, err := f.osLayer.Stat(e.filePath)
				f.checkEntry(id, e, info, err)
			}
		case <-f.stop:
			return
		}
	}
}

// checkEntry decides, under the lock, whether a stat result is a change to report. It
// fires the callback once per transition, and only if the entry is still registered and
// no callback for it is already running.
func (f *PollingWatcherFactory) checkEntry(id watcherID, e *watchEntry, info osfacade.FileInfo, statErr error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.entries[id] != e || e.callbackRunning {
		return
	}

	if statErr != nil {
		if e.statFailed {
			return
		}
		f.logDebug(statErr, e.filePath, "Stat failed; reporting a change to the callback")
		e.statFailed = true
	} else {
		if !e.statFailed && info.ModTime().Equal(e.lastMtime) {
			return
		}
		e.statFailed = false
		e.lastMtime = info.ModTime()
	}

	e.callbackRunning = true
	go func() {
		e.callback()
		f.mu.Lock()
		e.callbackRunning = false
		f.mu.Unlock()
	}()
}

type pollingWatcher struct {
	factory  *PollingWatcherFactory
	id       watcherID
	filePath string
}

// The initial mtime is captured by stat, so the callback fires only on later changes. If that stat
// fails, the first poll tick reports a change.
func (w *pollingWatcher) Start(callback func()) (stop func()) {
	var initialMtime time.Time
	info, err := w.factory.osLayer.Stat(w.filePath)
	if err == nil {
		initialMtime = info.ModTime()
	} else {
		w.factory.logDebug(err, w.filePath, "Initial stat failed; the first poll will report a change")
	}
	if !w.factory.register(w.id, &watchEntry{
		filePath:  w.filePath,
		lastMtime: initialMtime,
		callback:  callback,
	}) {
		return func() {}
	}
	return func() {
		w.factory.unregister(w.id)
	}
}
