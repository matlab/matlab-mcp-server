// Copyright 2025-2026 The MathWorks, Inc.

package config

import (
	"sync"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
)

type Parser interface {
	Parse(args []string) ([]entities.Parameter, map[string]any, []string, messages.Error)
}

type OSLayer interface {
	Args() []string
}

type BuildInfo interface {
	FullVersion() string
}

type MessageCatalog interface {
	Get(key messages.MessageKey) string
}

type GenericConfig interface {
	Get(key string) (any, messages.Error)
}

type Config interface {
	GenericConfig

	Version() string
	HelpMode() bool
	VersionMode() bool
	WatchdogMode() bool
	SetupMATLABMode() bool

	BaseDir() string
	ServerInstanceID() string

	// Logger
	LogLevel() entities.LogLevel
	DuplicateLogsToStderr() bool
	RecordToLogger(logger entities.Logger)

	// MATLAB
	UseSingleMATLABSession() bool
	InitializeMATLABOnStartup() bool
	PreferredLocalMATLABRoot() string
	PreferredMATLABStartingDirectory() string
	ShouldShowMATLABDesktop() bool
	MATLABSessionMode() entities.MATLABSessionMode
	MATLABSessionConnectionDetails() string
	MATLABSandboxSessionDirectory() string
	MATLABSessionConnectionTimeout() time.Duration
	MATLABSessionDiscoveryTimeout() time.Duration
	EmbeddedConnectorDetailsTimeout() time.Duration
	ExtensionFiles() []string

	// Telemetry
	DisableTelemetry() bool
	TelemetryCollectorEndpoint() string
	TelemetryCollectionInterval() time.Duration
	TelemetryCollectorEndpointInsecure() bool
	SpecifiedParameters() []string
	AsPIISafeJSONString() string
}

type Factory struct {
	parser         Parser
	osLayer        OSLayer
	buildInfo      BuildInfo
	messageCatalog MessageCatalog

	initOnce       sync.Once
	initError      messages.Error
	configInstance *config
}

func NewFactory(parser Parser, osLayer OSLayer, buildInfo BuildInfo, messageCatalog MessageCatalog) *Factory {
	return &Factory{
		parser:         parser,
		osLayer:        osLayer,
		buildInfo:      buildInfo,
		messageCatalog: messageCatalog,
	}
}

func (f *Factory) Config() (Config, messages.Error) {
	f.initOnce.Do(func() {
		configInstance, err := newConfig(f.osLayer, f.parser, f.buildInfo, f.messageCatalog)
		if err != nil {
			f.initError = err
			return
		}

		f.configInstance = configInstance
	})

	if f.initError != nil {
		return nil, f.initError
	}

	return f.configInstance, nil
}
