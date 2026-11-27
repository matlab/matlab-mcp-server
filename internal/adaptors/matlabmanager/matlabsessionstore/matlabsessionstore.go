// Copyright 2025-2026 The MathWorks, Inc.

package matlabsessionstore

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	"golang.org/x/sync/errgroup"
)

// ErrStoreShuttingDown is returned by operations that would add or look up sessions once
// shutdown has begun.
var ErrStoreShuttingDown = errors.New("session store is shutting down")

// shutdownTimeout bounds the context passed to each session stop during shutdown. Only
// cleanup tasks that honor their context are bounded by it.
const shutdownTimeout = 30 * time.Second

type LoggerFactory interface {
	GetGlobalLogger() (entities.Logger, messages.Error)
}

// The unit stored in the session store.
type ActiveSession interface {
	entities.MATLABSessionClient
	StopSession(ctx context.Context, sessionLogger entities.Logger) error
	Fingerprint() entities.SessionFingerprint
	SessionDetails() sessiondiscovery.SessionDetails
	SetSessionMetadata(metadata entities.SessionMetadata)
}

type LifecycleSignaler interface {
	AddShutdownFunction(shutdownFcn func() error)
}

type EventType int

const (
	Added   EventType = iota
	Updated EventType = iota
	Removed EventType = iota
)

type SessionEvent struct {
	Type        EventType
	Fingerprint entities.SessionFingerprint
	SessionID   entities.SessionID
	Session     ActiveSession // never nil
}

type subscriptionID int64

// byID serves tool handlers by SessionID. idByFP serves fingerprint lookups. correlationIDByID
// records the correlation ID given to Add.
type Store struct {
	l                 sync.RWMutex
	byID              map[entities.SessionID]ActiveSession
	correlationIDByID map[entities.SessionID]string
	idByFP            map[entities.SessionFingerprint]entities.SessionID
	nextID            entities.SessionID
	shuttingDown      bool

	subMu   sync.Mutex
	nextSub subscriptionID
	subs    map[subscriptionID]chan SessionEvent
}

func New(
	loggerFactory LoggerFactory,
	lifecycleSignaler LifecycleSignaler,
) *Store {
	store := &Store{
		byID:              make(map[entities.SessionID]ActiveSession),
		correlationIDByID: make(map[entities.SessionID]string),
		idByFP:            make(map[entities.SessionFingerprint]entities.SessionID),
		nextID:            1,
		subs:              make(map[subscriptionID]chan SessionEvent),
	}

	lifecycleSignaler.AddShutdownFunction(func() error {
		logger, err := loggerFactory.GetGlobalLogger()
		if err != nil {
			return err
		}

		sessions := store.beginShutdown()

		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		wg := new(errgroup.Group)

		for id, session := range sessions {
			wg.Go(func() error {
				err := session.StopSession(ctx, logger)
				if err != nil {
					return fmt.Errorf("error stopping session %v: %w", id, err)
				}
				return nil
			})
		}

		return wg.Wait()
	})

	return store
}

// beginShutdown marks the store as shutting down and claims every session in it. The
// sessions are removed under the lock, so later Add and Get calls fail and concurrent
// stops find nothing to claim. The lock is released before the caller stops the
// returned sessions.
func (s *Store) beginShutdown() map[entities.SessionID]ActiveSession {
	sessions := s.claimAll()

	for id, session := range sessions {
		s.publish(SessionEvent{
			Type:        Removed,
			Fingerprint: session.Fingerprint(),
			SessionID:   id,
			Session:     session,
		})
	}

	return sessions
}

// claimAll marks the store as shutting down and removes every session from it, under the lock.
func (s *Store) claimAll() map[entities.SessionID]ActiveSession {
	s.l.Lock()
	defer s.l.Unlock()

	s.shuttingDown = true
	sessions := s.byID
	s.byID = make(map[entities.SessionID]ActiveSession)
	s.correlationIDByID = make(map[entities.SessionID]string)
	s.idByFP = make(map[entities.SessionFingerprint]entities.SessionID)
	return sessions
}

// Add is idempotent: a fingerprint that is already stored returns the existing SessionID with
// added=false and publishes nothing. The caller that gets added=false must stop the duplicate it
// built.
func (s *Store) Add(session ActiveSession, correlationID string) (entities.SessionID, bool, error) {
	fp := session.Fingerprint()

	id, added, err := s.insert(session, fp, correlationID)
	if err != nil || !added {
		return id, false, err
	}

	s.publish(SessionEvent{
		Type:        Added,
		Fingerprint: fp,
		SessionID:   id,
		Session:     session,
	})

	return id, true, nil
}

// insert stores the session unless the store is shutting down or already holds the fingerprint.
// It returns added=false with the existing SessionID for a duplicate. The lock is released when
// it returns, so the caller can publish without holding it.
func (s *Store) insert(session ActiveSession, fp entities.SessionFingerprint, correlationID string) (entities.SessionID, bool, error) {
	s.l.Lock()
	defer s.l.Unlock()

	if s.shuttingDown {
		return 0, false, ErrStoreShuttingDown
	}
	if existingID, exists := s.idByFP[fp]; exists {
		return existingID, false, nil
	}
	id := s.nextID
	s.nextID++
	s.idByFP[fp] = id
	s.byID[id] = session
	s.correlationIDByID[id] = correlationID
	return id, true, nil
}

// Update applies new metadata to the session with the fingerprint. Credentials are fixed at
// connect time and are never changed here. A no-op if no session has the fingerprint, or if
// the metadata is unchanged, in which case no event is published.
func (s *Store) Update(fingerprint entities.SessionFingerprint, metadata entities.SessionMetadata) {
	id, session, changed := s.applyMetadata(fingerprint, metadata)
	if !changed {
		return
	}

	s.publish(SessionEvent{
		Type:        Updated,
		Fingerprint: fingerprint,
		SessionID:   id,
		Session:     session,
	})
}

// applyMetadata stores the metadata if it differs from the session's current metadata. It
// reports whether anything changed. The lock is released when it returns, so the caller can
// publish without holding it.
func (s *Store) applyMetadata(fingerprint entities.SessionFingerprint, metadata entities.SessionMetadata) (entities.SessionID, ActiveSession, bool) {
	s.l.Lock()
	defer s.l.Unlock()

	id, exists := s.idByFP[fingerprint]
	if !exists {
		return 0, nil, false
	}
	session := s.byID[id]
	if sameMetadata(session.SessionDetails().SessionMetadata, metadata) {
		return 0, nil, false
	}
	session.SetSessionMetadata(metadata)
	return id, session, true
}

// sameMetadata reports whether two sets of metadata are equal. Every field is compared by
// hand, so a field added to SessionMetadata must be added here too.
func sameMetadata(a, b entities.SessionMetadata) bool {
	return a.SessionType == b.SessionType &&
		a.InstanceID == b.InstanceID &&
		a.Fingerprint == b.Fingerprint &&
		a.ModifiedTime.Equal(b.ModifiedTime) &&
		a.Version == b.Version &&
		slices.Equal(a.DirectoryMappings, b.DirectoryMappings) &&
		slices.Equal(a.NetworkAllowList, b.NetworkAllowList)
}

func (s *Store) Get(sessionID entities.SessionID) (ActiveSession, error) {
	s.l.RLock()
	defer s.l.RUnlock()

	if s.shuttingDown {
		return nil, ErrStoreShuttingDown
	}

	session, exists := s.byID[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %v", sessionID)
	}

	return session, nil
}

func (s *Store) CorrelationID(sessionID entities.SessionID) string {
	s.l.RLock()
	defer s.l.RUnlock()

	return s.correlationIDByID[sessionID]
}

func (s *Store) SessionIDByFingerprint(fingerprint entities.SessionFingerprint) (entities.SessionID, bool) {
	s.l.RLock()
	defer s.l.RUnlock()

	sessionID, exists := s.idByFP[fingerprint]
	return sessionID, exists
}

// Only the caller that gets true owns the session's teardown.
func (s *Store) Remove(sessionID entities.SessionID) (ActiveSession, bool) {
	session, fp, removed := s.take(sessionID)
	if !removed {
		return nil, false
	}

	s.publish(SessionEvent{
		Type:        Removed,
		Fingerprint: fp,
		SessionID:   sessionID,
		Session:     session,
	})

	return session, true
}

// take removes the session from the store under the lock and returns it with its fingerprint.
// The lock is released when it returns, so the caller can publish without holding it.
func (s *Store) take(sessionID entities.SessionID) (ActiveSession, entities.SessionFingerprint, bool) {
	s.l.Lock()
	defer s.l.Unlock()

	session, exists := s.byID[sessionID]
	if !exists {
		return nil, 0, false
	}
	fp := session.Fingerprint()
	delete(s.byID, sessionID)
	delete(s.correlationIDByID, sessionID)
	delete(s.idByFP, fp)
	return session, fp, true
}

// Subscribe returns a channel of session events and a function that unsubscribes. Events are
// best effort: each subscriber has a buffer of 16, and when it is full the event is dropped
// rather than blocking the store. Events can also be dropped or arrive out of order relative
// to changes, so a subscriber must treat them as hints and re-read the store to reconcile.
func (s *Store) Subscribe() (events <-chan SessionEvent, unsubscribe func()) {
	s.subMu.Lock()
	defer s.subMu.Unlock()

	id := s.nextSub
	s.nextSub++

	ch := make(chan SessionEvent, 16)
	s.subs[id] = ch

	return ch, func() {
		s.subMu.Lock()
		defer s.subMu.Unlock()

		if _, ok := s.subs[id]; ok {
			close(ch)
			delete(s.subs, id)
		}
	}
}

func (s *Store) publish(event SessionEvent) {
	s.subMu.Lock()
	defer s.subMu.Unlock()

	for _, ch := range s.subs {
		select {
		case ch <- event:
		default:
			// Drop event if subscriber is not keeping up.
		}
	}
}
