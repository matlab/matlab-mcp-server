// Copyright 2025-2026 The MathWorks, Inc.

package config_test

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/application/config"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/application/parameter/defaultparameters"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	configmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/application/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func defaultParameters() []entities.Parameter {
	return []entities.Parameter{
		defaultparameters.HelpMode(),
		defaultparameters.VersionMode(),
		defaultparameters.WatchdogMode(),
		defaultparameters.SetupMATLABMode(),

		defaultparameters.BaseDir(),
		defaultparameters.ServerInstanceID(),

		defaultparameters.LogLevel(),
		defaultparameters.DuplicateLogsToStderr(),

		defaultparameters.UseSingleMATLABSession(),
		defaultparameters.PreferredLocalMATLABRoot(),
		defaultparameters.PreferredMATLABStartingDirectory(),
		defaultparameters.InitializeMATLABOnStartup(),
		defaultparameters.MATLABDisplayMode(),
		defaultparameters.MATLABSessionMode(),
		defaultparameters.MATLABSessionConnectionDetails(),
		defaultparameters.MATLABSandboxSessionDirectory(),
		defaultparameters.MATLABSessionConnectionTimeout(),
		defaultparameters.MATLABSessionDiscoveryTimeout(),
		defaultparameters.EmbeddedConnectorDetailsTimeout(),

		defaultparameters.DisableTelemetry(),
		defaultparameters.ExtensionFiles(),
		defaultparameters.TelemetryCollectorEndpoint(),
		defaultparameters.TelemetryCollectionInterval(),
		defaultparameters.TelemetryCollectorEndpointInsecure(),
	}
}

func catalogTemplate(key messages.MessageKey) string {
	return messages.NewCatalog(messages.Locale_en_US).Get(key)
}

func configDefaultParsedArgs() map[string]any {
	result := make(map[string]any)
	for _, p := range defaultParameters() {
		result[p.GetID()] = p.GetDefaultValue()
	}
	return result
}

func TestNewConfig_InvalidParameterType(t *testing.T) {
	testCases := []struct {
		key          string
		invalidValue any
		expectedType string
	}{
		{key: defaultparameters.VersionMode().GetID(), invalidValue: "false", expectedType: "bool"},
		{key: defaultparameters.HelpMode().GetID(), invalidValue: "false", expectedType: "bool"},
		{key: defaultparameters.WatchdogMode().GetID(), invalidValue: "false", expectedType: "bool"},
		{key: defaultparameters.SetupMATLABMode().GetID(), invalidValue: "false", expectedType: "bool"},

		{key: defaultparameters.BaseDir().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.ServerInstanceID().GetID(), invalidValue: 123, expectedType: "string"},

		{key: defaultparameters.LogLevel().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.DuplicateLogsToStderr().GetID(), invalidValue: "false", expectedType: "bool"},

		{key: defaultparameters.UseSingleMATLABSession().GetID(), invalidValue: "true", expectedType: "bool"},
		{key: defaultparameters.InitializeMATLABOnStartup().GetID(), invalidValue: "false", expectedType: "bool"},
		{key: defaultparameters.PreferredLocalMATLABRoot().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.PreferredMATLABStartingDirectory().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.MATLABDisplayMode().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.MATLABSessionMode().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.MATLABSessionConnectionDetails().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.MATLABSessionConnectionTimeout().GetID(), invalidValue: "5s", expectedType: "time.Duration"},
		{key: defaultparameters.MATLABSessionDiscoveryTimeout().GetID(), invalidValue: "30s", expectedType: "time.Duration"},
		{key: defaultparameters.EmbeddedConnectorDetailsTimeout().GetID(), invalidValue: "1m", expectedType: "time.Duration"},
		{key: defaultparameters.ExtensionFiles().GetID(), invalidValue: "not-a-slice", expectedType: "[]string"},

		{key: defaultparameters.DisableTelemetry().GetID(), invalidValue: "false", expectedType: "bool"},
		{key: defaultparameters.TelemetryCollectorEndpoint().GetID(), invalidValue: 123, expectedType: "string"},
		{key: defaultparameters.TelemetryCollectionInterval().GetID(), invalidValue: "1m", expectedType: "time.Duration"},
		{key: defaultparameters.TelemetryCollectorEndpointInsecure().GetID(), invalidValue: "false", expectedType: "bool"},
	}

	for _, tc := range testCases {
		t.Run(tc.key, func(t *testing.T) {
			// Arrange
			mockOSLayer := &configmocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockParser := &configmocks.MockParser{}
			defer mockParser.AssertExpectations(t)

			mockBuildInfo := &configmocks.MockBuildInfo{}
			defer mockBuildInfo.AssertExpectations(t)

			mockMessageCatalog := &configmocks.MockMessageCatalog{}
			defer mockMessageCatalog.AssertExpectations(t)

			programName := "testprocess"
			args := []string{programName}

			parsedArgs := configDefaultParsedArgs()
			parsedArgs[tc.key] = tc.invalidValue

			mockOSLayer.EXPECT().
				Args().
				Return(args).
				Once()

			mockParser.EXPECT().
				Parse(args[1:]).
				Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
				Once()

			expectedError := messages.New_StartupErrors_InvalidParameterType_Error(tc.key, tc.expectedType)

			// Act
			cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

			// Assert
			require.Equal(t, expectedError, err)
			assert.Nil(t, cfg)
		})
	}
}

func TestNewConfig_MissingParameter(t *testing.T) {
	parameters := []entities.Parameter{
		defaultparameters.VersionMode(),
		defaultparameters.HelpMode(),
		defaultparameters.WatchdogMode(),
		defaultparameters.SetupMATLABMode(),
		defaultparameters.BaseDir(),
		defaultparameters.ServerInstanceID(),
		defaultparameters.LogLevel(),
		defaultparameters.DuplicateLogsToStderr(),
		defaultparameters.UseSingleMATLABSession(),
		defaultparameters.InitializeMATLABOnStartup(),
		defaultparameters.PreferredLocalMATLABRoot(),
		defaultparameters.PreferredMATLABStartingDirectory(),
		defaultparameters.MATLABDisplayMode(),
		defaultparameters.MATLABSessionMode(),
		defaultparameters.MATLABSessionConnectionDetails(),
		defaultparameters.MATLABSandboxSessionDirectory(),
		defaultparameters.MATLABSessionConnectionTimeout(),
		defaultparameters.MATLABSessionDiscoveryTimeout(),
		defaultparameters.EmbeddedConnectorDetailsTimeout(),
		defaultparameters.ExtensionFiles(),
		defaultparameters.DisableTelemetry(),
		defaultparameters.TelemetryCollectorEndpoint(),
		defaultparameters.TelemetryCollectionInterval(),
		defaultparameters.TelemetryCollectorEndpointInsecure(),
	}

	for _, parameter := range parameters {
		t.Run(parameter.GetID(), func(t *testing.T) {
			// Arrange
			mockOSLayer := &configmocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockParser := &configmocks.MockParser{}
			defer mockParser.AssertExpectations(t)

			mockBuildInfo := &configmocks.MockBuildInfo{}
			defer mockBuildInfo.AssertExpectations(t)

			mockMessageCatalog := &configmocks.MockMessageCatalog{}
			defer mockMessageCatalog.AssertExpectations(t)

			programName := "testprocess"
			args := []string{programName}

			parsedArgs := configDefaultParsedArgs()
			delete(parsedArgs, parameter.GetID())

			mockOSLayer.EXPECT().
				Args().
				Return(args).
				Once()

			mockParser.EXPECT().
				Parse(args[1:]).
				Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
				Once()

			expectedError := messages.New_StartupErrors_InvalidParameterKey_Error(parameter.GetID())

			// Act
			cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

			// Assert
			require.Equal(t, expectedError, err)
			assert.Nil(t, cfg)
		})
	}
}

func TestNewConfig_ParseError(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return(nil, nil, nil, messages.AnError).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.ErrorIs(t, err, messages.AnError)
	assert.Nil(t, cfg, "Config should be nil")
}

func TestNewConfig_InvalidLogLevel(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}
	invalidLevel := "invalid-level"

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.LogLevel().GetID()] = invalidLevel

	expectedError := messages.New_StartupErrors_InvalidLogLevel_Error(invalidLevel)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.Equal(t, expectedError, err)
	assert.Nil(t, cfg, "Config should be nil")
}

func TestNewConfig_InvalidDisplayMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}
	invalidMode := "invalid-mode"

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABDisplayMode().GetID()] = invalidMode

	expectedError := messages.New_StartupErrors_InvalidDisplayMode_Error(invalidMode)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.Equal(t, expectedError, err)
	assert.Nil(t, cfg, "Config should be nil")
}

func TestNewConfig_InvalidMATLABSessionMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}
	invalidMode := "invalid-mode"

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = invalidMode

	expectedError := messages.New_StartupErrors_InvalidMATLABSessionMode_Error(invalidMode)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.Equal(t, expectedError, err)
	assert.Nil(t, cfg, "Config should be nil")
}

func TestConfig_ExtensionFiles_ExpandsPathSeparator(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	fileA := filepath.Join("path", "to", "a.json")
	fileB := filepath.Join("path", "to", "b.json")
	combinedEntry := fileA + string(filepath.ListSeparator) + fileB

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.ExtensionFiles().GetID()] = []string{combinedEntry}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{fileA, fileB}, cfg.ExtensionFiles())
}

func TestConfig_ExtensionFiles_MultipleEntriesWithSeparators(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	fileA := filepath.Join("path", "to", "a.json")
	fileB := filepath.Join("path", "to", "b.json")
	fileC := filepath.Join("path", "to", "c.json")
	combinedEntry := fileA + string(filepath.ListSeparator) + fileB

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.ExtensionFiles().GetID()] = []string{combinedEntry, fileC}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{fileA, fileB, fileC}, cfg.ExtensionFiles())
}

func TestConfig_ExtensionFiles_SingleEntryWithoutSeparator(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	expectedFile := filepath.Join("path", "to", "tools.json")

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.ExtensionFiles().GetID()] = []string{expectedFile}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{expectedFile}, cfg.ExtensionFiles())
}

func TestConfig_ExtensionFiles_NilInput(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.ExtensionFiles().GetID()] = []string(nil)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Nil(t, cfg.ExtensionFiles())
}

func TestConfig_Version_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	expectedVersion := "github.com/matlab/matlab-mcp-server v1.2.3"

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, configDefaultParsedArgs(), []string{}, nil).
		Once()

	mockBuildInfo.EXPECT().
		FullVersion().
		Return(expectedVersion).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	version := cfg.Version()

	// Assert
	require.Equal(t, expectedVersion, version)
}

func TestConfig_SpecifiedParameters_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}
	expectedSpecifiedParameters := []string{"DisableTelemetry", "LogLevel"}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return(defaultParameters(), configDefaultParsedArgs(), expectedSpecifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	result := cfg.SpecifiedParameters()

	// Assert
	require.Equal(t, expectedSpecifiedParameters, result)
}

func TestConfig_InitializeMATLABOnStartup_DisabledWhenNotSingleSession(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.UseSingleMATLABSession().GetID()] = false
	parsedArgs[defaultparameters.InitializeMATLABOnStartup().GetID()] = true

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.False(t, cfg.InitializeMATLABOnStartup(), "InitializeMATLABOnStartup should be false when UseSingleMATLABSession is false")
}

func TestConfig_ShouldShowMATLABDesktop_DefaultsToNoDesktopInInstallAddOnMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.SetupMATLABMode().GetID()] = true

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.False(t, cfg.ShouldShowMATLABDesktop(), "ShouldShowMATLABDesktop should default to false in install add-on mode")
}

func TestNewConfig_MATLABSessionConnectionTimeout_FallsBackToDefaultWhenNotPositive(t *testing.T) {
	testCases := []struct {
		name    string
		timeout time.Duration
	}{
		{name: "zero timeout", timeout: 0},
		{name: "negative timeout", timeout: -time.Minute},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockOSLayer := &configmocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockParser := &configmocks.MockParser{}
			defer mockParser.AssertExpectations(t)

			mockBuildInfo := &configmocks.MockBuildInfo{}
			defer mockBuildInfo.AssertExpectations(t)

			mockMessageCatalog := &configmocks.MockMessageCatalog{}
			defer mockMessageCatalog.AssertExpectations(t)

			programName := "testprocess"
			args := []string{programName}

			parsedArgs := configDefaultParsedArgs()
			parsedArgs[defaultparameters.MATLABSessionConnectionTimeout().GetID()] = tc.timeout
			expectedTimeout := defaultparameters.MATLABSessionConnectionTimeout().GetTypedDefaultValue()

			mockOSLayer.EXPECT().
				Args().
				Return(args).
				Once()

			mockParser.EXPECT().
				Parse(args[1:]).
				Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
				Once()

			// Act
			cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, expectedTimeout, cfg.MATLABSessionConnectionTimeout())
		})
	}
}

func TestNewConfig_MATLABSessionDiscoveryTimeout_FallsBackToDefaultWhenNegative(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionDiscoveryTimeout().GetID()] = -time.Minute
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)
	expectedTimeout := defaultparameters.MATLABSessionDiscoveryTimeout().GetTypedDefaultValue()

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{defaultparameters.MATLABSessionMode().GetID()}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedTimeout, cfg.MATLABSessionDiscoveryTimeout())
}

func TestNewConfig_MATLABSessionDiscoveryTimeout_ZeroIsValid(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionDiscoveryTimeout().GetID()] = time.Duration(0)
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{defaultparameters.MATLABSessionMode().GetID(), defaultparameters.MATLABSessionDiscoveryTimeout().GetID()}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, time.Duration(0), cfg.MATLABSessionDiscoveryTimeout())
}

func TestNewConfig_EmbeddedConnectorDetailsTimeout_FallsBackToDefaultWhenNotPositive(t *testing.T) {
	testCases := []struct {
		name    string
		timeout time.Duration
	}{
		{name: "zero timeout", timeout: 0},
		{name: "negative timeout", timeout: -time.Minute},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockOSLayer := &configmocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockParser := &configmocks.MockParser{}
			defer mockParser.AssertExpectations(t)

			mockBuildInfo := &configmocks.MockBuildInfo{}
			defer mockBuildInfo.AssertExpectations(t)

			mockMessageCatalog := &configmocks.MockMessageCatalog{}
			defer mockMessageCatalog.AssertExpectations(t)

			programName := "testprocess"
			args := []string{programName}

			parsedArgs := configDefaultParsedArgs()
			parsedArgs[defaultparameters.EmbeddedConnectorDetailsTimeout().GetID()] = tc.timeout
			expectedTimeout := defaultparameters.EmbeddedConnectorDetailsTimeout().GetTypedDefaultValue()

			mockOSLayer.EXPECT().
				Args().
				Return(args).
				Once()

			mockParser.EXPECT().
				Parse(args[1:]).
				Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
				Once()

			// Act
			cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, expectedTimeout, cfg.EmbeddedConnectorDetailsTimeout())
		})
	}
}

func TestNewConfig_TelemetryCollectionInterval_FallsBackToDefaultWhenNotPositive(t *testing.T) {
	testCases := []struct {
		name     string
		interval time.Duration
	}{
		{name: "zero interval", interval: 0},
		{name: "negative interval", interval: -time.Minute},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockOSLayer := &configmocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockParser := &configmocks.MockParser{}
			defer mockParser.AssertExpectations(t)

			mockBuildInfo := &configmocks.MockBuildInfo{}
			defer mockBuildInfo.AssertExpectations(t)

			mockMessageCatalog := &configmocks.MockMessageCatalog{}
			defer mockMessageCatalog.AssertExpectations(t)

			programName := "testprocess"
			args := []string{programName}

			parsedArgs := configDefaultParsedArgs()
			parsedArgs[defaultparameters.TelemetryCollectionInterval().GetID()] = tc.interval
			expectedInterval := defaultparameters.TelemetryCollectionInterval().GetTypedDefaultValue()

			mockOSLayer.EXPECT().
				Args().
				Return(args).
				Once()

			mockParser.EXPECT().
				Parse(args[1:]).
				Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
				Once()

			// Act
			cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, expectedInterval, cfg.TelemetryCollectionInterval())
		})
	}
}

func TestConfig_RecordToLogger_HappyPath(t *testing.T) {
	// Arrange
	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.DisableTelemetry().GetID()] = true
	parsedArgs[defaultparameters.PreferredMATLABStartingDirectory().GetID()] = filepath.Join("home", "user")
	parsedArgs[defaultparameters.LogLevel().GetID()] = string(entities.LogLevelDebug)
	parsedArgs[defaultparameters.PreferredLocalMATLABRoot().GetID()] = filepath.Join("home", "matlab")
	parsedArgs[defaultparameters.UseSingleMATLABSession().GetID()] = false

	expectedLogMessage := "Configuration state"
	expectedConfigField := map[string]any{
		defaultparameters.DisableTelemetry().GetID():                 true,
		defaultparameters.PreferredMATLABStartingDirectory().GetID(): filepath.Join("home", "user"),
		defaultparameters.LogLevel().GetID():                         string(entities.LogLevelDebug),
		defaultparameters.PreferredLocalMATLABRoot().GetID():         filepath.Join("home", "matlab"),
		defaultparameters.UseSingleMATLABSession().GetID():           false,
		defaultparameters.InitializeMATLABOnStartup().GetID():        false,
		defaultparameters.MATLABSessionMode().GetID():                string(entities.MATLABSessionModeAuto),
		defaultparameters.MATLABSessionConnectionTimeout().GetID():   5 * time.Second,
		defaultparameters.MATLABSessionDiscoveryTimeout().GetID():    30 * time.Second,
		defaultparameters.DuplicateLogsToStderr().GetID():            false,
	}

	parameters := []entities.Parameter{
		defaultparameters.DisableTelemetry(),
		defaultparameters.UseSingleMATLABSession(),
		defaultparameters.LogLevel(),
		defaultparameters.DuplicateLogsToStderr(),
		defaultparameters.PreferredLocalMATLABRoot(),
		defaultparameters.PreferredMATLABStartingDirectory(),
		defaultparameters.InitializeMATLABOnStartup(),
		defaultparameters.MATLABSessionMode(),
		defaultparameters.MATLABSessionConnectionTimeout(),
		defaultparameters.MATLABSessionDiscoveryTimeout(),
		defaultparameters.HelpMode(),
		defaultparameters.VersionMode(),
		defaultparameters.BaseDir(),
		defaultparameters.WatchdogMode(),
		defaultparameters.SetupMATLABMode(),
		defaultparameters.ServerInstanceID(),
	}

	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	mockParser.EXPECT().
		Parse(args[1:]).
		Return(parameters, parsedArgs, []string{}, nil)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	testLogger := testutils.NewInspectableLogger()

	// Act
	cfg.RecordToLogger(testLogger)

	// Assert
	infoLogs := testLogger.InfoLogs()
	require.Len(t, infoLogs, 1)

	fields, found := infoLogs[expectedLogMessage]
	require.True(t, found, "Expected log message not found")

	for expectedField, expectedValue := range expectedConfigField {
		actualValue, exists := fields[expectedField]
		require.True(t, exists, "%s field not found in log", expectedField)
		assert.Equal(t, expectedValue, actualValue, "%s field has incorrect value", expectedField)
	}
}

func TestConfig_RecordToLogger_OmitsParametersNotRecordedToLog(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	endpointSentinel := "https://sentinel.invalid/v1/metrics"
	parameters := defaultParameters()
	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.TelemetryCollectorEndpoint().GetID()] = endpointSentinel

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return(parameters, parsedArgs, []string{}, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	testLogger := testutils.NewInspectableLogger()

	// Act
	cfg.RecordToLogger(testLogger)

	// Assert
	infoLogs := testLogger.InfoLogs()
	require.Len(t, infoLogs, 1)

	fields, found := infoLogs["Configuration state"]
	require.True(t, found, "Expected log message not found")

	for _, param := range parameters {
		_, logged := fields[param.GetID()]
		assert.Equal(t, param.GetRecordToLog(), logged, "%s presence in the log should match its recordToLog setting", param.GetID())
	}

	for id, value := range fields {
		assert.NotEqual(t, endpointSentinel, value, "%s leaked the telemetry collector endpoint", id)
	}
}

func TestNewConfig_ExistingSessionMode_UsesDisplayMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)
	parsedArgs[defaultparameters.MATLABDisplayMode().GetID()] = string(entities.DisplayModeNoDesktop)

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABDisplayMode().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.False(t, cfg.ShouldShowMATLABDesktop())
}

func TestConfig_RecordToLogger_ExistingSessionMode_DoesNotWarnForDisplayMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)
	parsedArgs[defaultparameters.MATLABDisplayMode().GetID()] = string(entities.DisplayModeNoDesktop)

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABDisplayMode().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	// Act
	cfg.RecordToLogger(mockLogger)

	// Assert
	assert.Empty(t, mockLogger.WarnLogs())
}

func TestConfig_RecordToLogger_ExistingSessionMode_WarnsThatMATLABRootIsIgnored(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	programName := "testprocess"
	args := []string{programName}

	expectedMATLABRoot := filepath.Join("usr", "local", "MATLAB")

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)
	parsedArgs[defaultparameters.PreferredLocalMATLABRoot().GetID()] = expectedMATLABRoot

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.PreferredLocalMATLABRoot().GetID(),
	}

	expectedWarnLogs := testutils.InspectableLogs{
		"Ignored --matlab-root=" + expectedMATLABRoot + ": the server will connect to an existing MATLAB session shared with the server": {},
	}

	mockMessageCatalog.EXPECT().
		Get(messages.ServerArgumentLog_IgnoredLaunchArgumentWhenAttaching).
		Return(catalogTemplate(messages.ServerArgumentLog_IgnoredLaunchArgumentWhenAttaching)).
		Once()

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	// Act
	cfg.RecordToLogger(mockLogger)

	// Assert
	require.Equal(t, expectedWarnLogs, mockLogger.WarnLogs())
}

func TestConfig_RecordToLogger_ExistingSessionMode_WarnsThatInitialWorkingFolderIsIgnored(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	programName := "testprocess"
	args := []string{programName}

	expectedInitialWorkingFolder := filepath.Join("home", "user", "work")

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)
	parsedArgs[defaultparameters.PreferredMATLABStartingDirectory().GetID()] = expectedInitialWorkingFolder

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.PreferredMATLABStartingDirectory().GetID(),
	}

	expectedWarnLogs := testutils.InspectableLogs{
		"Ignored --initial-working-folder=" + expectedInitialWorkingFolder + ": the server will connect to an existing MATLAB session shared with the server": {},
	}

	mockMessageCatalog.EXPECT().
		Get(messages.ServerArgumentLog_IgnoredLaunchArgumentWhenAttaching).
		Return(catalogTemplate(messages.ServerArgumentLog_IgnoredLaunchArgumentWhenAttaching)).
		Once()

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	// Act
	cfg.RecordToLogger(mockLogger)

	// Assert
	require.Equal(t, expectedWarnLogs, mockLogger.WarnLogs())
}

func TestNewConfig_ExistingSessionMode_AllowedWithoutSpecifiedParameters(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeExisting)

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.NotNil(t, cfg)
}

func TestNewConfig_ValidMATLABSessionModes(t *testing.T) {
	testCases := []struct {
		name string
		mode entities.MATLABSessionMode
	}{
		{name: "new", mode: entities.MATLABSessionModeNew},
		{name: "existing", mode: entities.MATLABSessionModeExisting},
		{name: "auto", mode: entities.MATLABSessionModeAuto},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockOSLayer := &configmocks.MockOSLayer{}
			defer mockOSLayer.AssertExpectations(t)

			mockParser := &configmocks.MockParser{}
			defer mockParser.AssertExpectations(t)

			mockBuildInfo := &configmocks.MockBuildInfo{}
			defer mockBuildInfo.AssertExpectations(t)

			mockMessageCatalog := &configmocks.MockMessageCatalog{}
			defer mockMessageCatalog.AssertExpectations(t)

			programName := "testprocess"
			args := []string{programName}

			parsedArgs := configDefaultParsedArgs()
			parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(tc.mode)

			mockOSLayer.EXPECT().
				Args().
				Return(args).
				Once()

			mockParser.EXPECT().
				Parse(args[1:]).
				Return([]entities.Parameter{}, parsedArgs, []string{defaultparameters.MATLABSessionMode().GetID()}, nil).
				Once()

			// Act
			cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.mode, cfg.MATLABSessionMode())
		})
	}
}

func TestNewConfig_AutoSessionMode_InfersExistingWhenConnectionDetailsSpecified(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionConnectionDetails().GetID()] = `{"port":31515}`

	specifiedParameters := []string{defaultparameters.MATLABSessionConnectionDetails().GetID()}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.MATLABSessionModeExisting, cfg.MATLABSessionMode())
}

func TestNewConfig_AutoSessionMode_InferredExistingUsesDisplayMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionConnectionDetails().GetID()] = `{"port":31515}`
	parsedArgs[defaultparameters.MATLABDisplayMode().GetID()] = string(entities.DisplayModeNoDesktop)

	specifiedParameters := []string{
		defaultparameters.MATLABSessionConnectionDetails().GetID(),
		defaultparameters.MATLABDisplayMode().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.MATLABSessionModeExisting, cfg.MATLABSessionMode())
	assert.False(t, cfg.ShouldShowMATLABDesktop())
}

func TestNewConfig_ConnectionDetailsAllowedInAutoSessionMode(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeAuto)
	parsedArgs[defaultparameters.MATLABSessionConnectionDetails().GetID()] = `{"port":31515}`

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABSessionConnectionDetails().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.MATLABSessionModeAuto, cfg.MATLABSessionMode())
	assert.Equal(t, `{"port":31515}`, cfg.MATLABSessionConnectionDetails())
}

func TestNewConfig_NewSessionMode_ConnectionDetailsWin(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	expectedConnectionDetails := `{"port":31515}`

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeNew)
	parsedArgs[defaultparameters.MATLABSessionConnectionDetails().GetID()] = expectedConnectionDetails

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABSessionConnectionDetails().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.MATLABSessionModeExisting, cfg.MATLABSessionMode())
	assert.Equal(t, expectedConnectionDetails, cfg.MATLABSessionConnectionDetails())
}

func TestConfig_RecordToLogger_NewSessionMode_WarnsThatSessionModeIsIgnored(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeNew)
	parsedArgs[defaultparameters.MATLABSessionConnectionDetails().GetID()] = `{"port":31515}`

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABSessionConnectionDetails().GetID(),
	}

	expectedWarnLogs := testutils.InspectableLogs{
		"Ignored --matlab-session-mode=new: MW_MCP_SERVER_MATLAB_SESSION_CONNECTION_DETAILS is set, so the server will connect to an existing MATLAB session instead of starting a new one": {},
	}

	mockMessageCatalog.EXPECT().
		Get(messages.ServerArgumentLog_IgnoredSessionModeForConnectionDetails).
		Return(catalogTemplate(messages.ServerArgumentLog_IgnoredSessionModeForConnectionDetails)).
		Once()

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	// Act
	cfg.RecordToLogger(mockLogger)

	// Assert
	require.Equal(t, expectedWarnLogs, mockLogger.WarnLogs())
}

func TestConfig_RecordToLogger_NewSessionModeWithConnectionDetails_WarnsThatMATLABRootIsIgnored(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	programName := "testprocess"
	args := []string{programName}

	expectedMATLABRoot := filepath.Join("usr", "local", "MATLAB")

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeNew)
	parsedArgs[defaultparameters.MATLABSessionConnectionDetails().GetID()] = `{"port":31515}`
	parsedArgs[defaultparameters.PreferredLocalMATLABRoot().GetID()] = expectedMATLABRoot

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABSessionConnectionDetails().GetID(),
		defaultparameters.PreferredLocalMATLABRoot().GetID(),
	}

	expectedWarnLogs := testutils.InspectableLogs{
		"Ignored --matlab-session-mode=new: MW_MCP_SERVER_MATLAB_SESSION_CONNECTION_DETAILS is set, so the server will connect to an existing MATLAB session instead of starting a new one": {},
		"Ignored --matlab-root=" + expectedMATLABRoot + ": the server will connect to an existing MATLAB session shared with the server":                                                    {},
	}

	mockMessageCatalog.EXPECT().
		Get(messages.ServerArgumentLog_IgnoredSessionModeForConnectionDetails).
		Return(catalogTemplate(messages.ServerArgumentLog_IgnoredSessionModeForConnectionDetails)).
		Once()

	mockMessageCatalog.EXPECT().
		Get(messages.ServerArgumentLog_IgnoredLaunchArgumentWhenAttaching).
		Return(catalogTemplate(messages.ServerArgumentLog_IgnoredLaunchArgumentWhenAttaching)).
		Once()

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	// Act
	cfg.RecordToLogger(mockLogger)

	// Assert
	require.Equal(t, expectedWarnLogs, mockLogger.WarnLogs())
}

func TestConfig_RecordToLogger_AutoSessionMode_DoesNotWarnForLaunchArguments(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeAuto)
	parsedArgs[defaultparameters.PreferredLocalMATLABRoot().GetID()] = filepath.Join("usr", "local", "MATLAB")
	parsedArgs[defaultparameters.PreferredMATLABStartingDirectory().GetID()] = filepath.Join("home", "user", "work")

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.PreferredLocalMATLABRoot().GetID(),
		defaultparameters.PreferredMATLABStartingDirectory().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	// Act
	cfg.RecordToLogger(mockLogger)

	// Assert
	assert.Empty(t, mockLogger.WarnLogs())
}

func TestNewConfig_AutoSessionMode_AcceptsLaunchArguments(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeAuto)
	parsedArgs[defaultparameters.MATLABDisplayMode().GetID()] = string(entities.DisplayModeDesktop)
	parsedArgs[defaultparameters.PreferredLocalMATLABRoot().GetID()] = filepath.Join("usr", "local", "MATLAB")

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABDisplayMode().GetID(),
		defaultparameters.PreferredLocalMATLABRoot().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, entities.MATLABSessionModeAuto, cfg.MATLABSessionMode())
}

func TestNewConfig_AutoSessionMode_DiscoveryTimeoutDefaultsToZero(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeAuto)

	specifiedParameters := []string{defaultparameters.MATLABSessionMode().GetID()}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, time.Duration(0), cfg.MATLABSessionDiscoveryTimeout())
}

func TestNewConfig_AutoSessionMode_RespectsExplicitDiscoveryTimeout(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	expectedTimeout := 10 * time.Second

	parsedArgs := configDefaultParsedArgs()
	parsedArgs[defaultparameters.MATLABSessionMode().GetID()] = string(entities.MATLABSessionModeAuto)
	parsedArgs[defaultparameters.MATLABSessionDiscoveryTimeout().GetID()] = expectedTimeout

	specifiedParameters := []string{
		defaultparameters.MATLABSessionMode().GetID(),
		defaultparameters.MATLABSessionDiscoveryTimeout().GetID(),
	}

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return([]entities.Parameter{}, parsedArgs, specifiedParameters, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedTimeout, cfg.MATLABSessionDiscoveryTimeout())
}

func TestConfig_AsPIISafeJSONString_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &configmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockParser := &configmocks.MockParser{}
	defer mockParser.AssertExpectations(t)

	mockBuildInfo := &configmocks.MockBuildInfo{}
	defer mockBuildInfo.AssertExpectations(t)

	mockMessageCatalog := &configmocks.MockMessageCatalog{}
	defer mockMessageCatalog.AssertExpectations(t)

	programName := "testprocess"
	args := []string{programName}

	parameters := defaultParameters()
	parsedArgs := configDefaultParsedArgs()

	mockOSLayer.EXPECT().
		Args().
		Return(args).
		Once()

	mockParser.EXPECT().
		Parse(args[1:]).
		Return(parameters, parsedArgs, []string{}, nil).
		Once()

	// Act
	cfg, err := config.NewConfig(mockOSLayer, mockParser, mockBuildInfo, mockMessageCatalog)
	require.NoError(t, err)

	result := cfg.AsPIISafeJSONString()

	// Assert
	var parsed map[string]any
	require.NoError(t, json.Unmarshal([]byte(result), &parsed))

	piiSafeParams := []entities.Parameter{
		defaultparameters.HelpMode(),
		defaultparameters.VersionMode(),
		defaultparameters.SetupMATLABMode(),
		defaultparameters.DisableTelemetry(),
		defaultparameters.UseSingleMATLABSession(),
		defaultparameters.LogLevel(),
		defaultparameters.InitializeMATLABOnStartup(),
		defaultparameters.MATLABDisplayMode(),
		defaultparameters.MATLABSessionMode(),
		defaultparameters.MATLABSessionConnectionTimeout(),
		defaultparameters.MATLABSessionDiscoveryTimeout(),
		defaultparameters.WatchdogMode(),
		defaultparameters.TelemetryCollectionInterval(),
		defaultparameters.TelemetryCollectorEndpointInsecure(),
		defaultparameters.DuplicateLogsToStderr(),
	}
	for _, param := range piiSafeParams {
		var expected any
		raw, _ := json.Marshal(parsedArgs[param.GetID()])
		_ = json.Unmarshal(raw, &expected)
		assert.Equal(t, expected, parsed[param.GetID()], "%s should show actual value", param.GetID())
	}

	redactedParams := []entities.Parameter{
		defaultparameters.PreferredLocalMATLABRoot(),
		defaultparameters.PreferredMATLABStartingDirectory(),
		defaultparameters.BaseDir(),
		defaultparameters.ServerInstanceID(),
		defaultparameters.MATLABSessionConnectionDetails(),
		defaultparameters.MATLABSandboxSessionDirectory(),
		defaultparameters.TelemetryCollectorEndpoint(),
	}
	for _, param := range redactedParams {
		assert.Equal(t, config.RedactedValue, parsed[param.GetID()], "%s should be redacted", param.GetID())
	}
}
