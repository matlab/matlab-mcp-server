// Copyright 2025-2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/application/config"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabservices/datatypes"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionstore"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
)

type ConfigFactory interface {
	Config() (config.Config, messages.Error)
}

type MATLABServices interface {
	ListDiscoveredMatlabInfo(logger entities.Logger) datatypes.ListMatlabInfo
	StartLocalMATLABSession(ctx context.Context, logger entities.Logger, request datatypes.LocalSessionDetails) (sessiondiscovery.SessionDetails, func() error, error)
}

type MATLABSessionStore interface {
	Add(session matlabsessionstore.ActiveSession, correlationID string) (entities.SessionID, bool, error)
	Get(sessionID entities.SessionID) (matlabsessionstore.ActiveSession, error)
	Update(fingerprint entities.SessionFingerprint, metadata entities.SessionMetadata)
	CorrelationID(sessionID entities.SessionID) string
	SessionIDByFingerprint(fingerprint entities.SessionFingerprint) (entities.SessionID, bool)
	Remove(sessionID entities.SessionID) (matlabsessionstore.ActiveSession, bool)
}

type MATLABSessionClientFactory interface {
	New(endpoint connectionclient.ConnectionDetails) (entities.MATLABSessionClient, error)
}

type SessionSelector interface {
	SelectSessionToAttachTo(logger entities.Logger) (sessiondiscovery.DiscoveredSession, error)
	MarkSessionAsInactive(details sessiondiscovery.SessionDetails)
}

type MCPClientInfoProvider interface {
	GetClientInfo() entities.MCPClientInfo
}

type ConnectionIndicator interface {
	ShowGreeting(ctx context.Context, sessionLogger entities.Logger, client entities.MATLABSessionClient, greetingInfo entities.GreetingInfo) error
	ApplyConnectedTitle(ctx context.Context, sessionLogger entities.Logger, client entities.MATLABSessionClient, greetingInfo entities.GreetingInfo) (string, error)
	RestoreTitle(ctx context.Context, sessionLogger entities.Logger, client entities.MATLABSessionClient, originalTitle string) error
}

type ArtefactInstaller interface {
	Install(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient) (string, error)
	Release(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient, folder string) error
	ArtefactsExist(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient) (bool, error)
}

type MATLABManager struct {
	configFactory       ConfigFactory
	matlabServices      MATLABServices
	sessionStore        MATLABSessionStore
	clientFactory       MATLABSessionClientFactory
	sessionSelector     SessionSelector
	clientInfoProvider  MCPClientInfoProvider
	connectionIndicator ConnectionIndicator
	artefactInstaller   ArtefactInstaller

	matlabSessionConnectionRetryInterval time.Duration
}

var _ entities.MATLABManager = (*MATLABManager)(nil)

func New(
	configFactory ConfigFactory,
	matlabServices MATLABServices,
	sessionStore MATLABSessionStore,
	clientFactory MATLABSessionClientFactory,
	sessionSelector SessionSelector,
	clientInfoProvider MCPClientInfoProvider,
	connectionIndicator ConnectionIndicator,
	artefactInstaller ArtefactInstaller,
) *MATLABManager {
	return &MATLABManager{
		configFactory:       configFactory,
		matlabServices:      matlabServices,
		sessionStore:        sessionStore,
		clientFactory:       clientFactory,
		sessionSelector:     sessionSelector,
		clientInfoProvider:  clientInfoProvider,
		connectionIndicator: connectionIndicator,
		artefactInstaller:   artefactInstaller,

		matlabSessionConnectionRetryInterval: defaultMATLABSessionConnectionRetryInterval,
	}
}
