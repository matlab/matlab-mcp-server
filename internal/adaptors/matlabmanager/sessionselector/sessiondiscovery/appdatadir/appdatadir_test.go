// Copyright 2026 The MathWorks, Inc.

package appdatadir_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery/appdatadir"
	configmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/application/config"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/sessionselector/sessiondiscovery/appdatadir"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	// Act
	result := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Assert
	require.NotNil(t, result)
}

func TestGetter_AppDataDir_Linux(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	expectedHome := filepath.Join("home", "user")

	mockOSLayer.EXPECT().
		GOOS().
		Return("linux").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return(expectedHome, nil).
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(expectedHome, ".MathWorks", "MATLABMCPServer"), result)
}

func TestGetter_AppDataDir_Darwin(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	expectedHome := filepath.Join("Users", "user")

	mockOSLayer.EXPECT().
		GOOS().
		Return("darwin").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return(expectedHome, nil).
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(expectedHome, "Library", "Application Support", "MathWorks", "MATLAB MCP Server"), result)
}

func TestGetter_AppDataDir_Windows(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	expectedAppData := filepath.Join("C:", "Users", "user", "AppData", "Roaming")

	mockOSLayer.EXPECT().
		GOOS().
		Return("windows").
		Once()

	mockOSLayer.EXPECT().
		Getenv("APPDATA").
		Return(expectedAppData).
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(expectedAppData, "MathWorks", "MATLAB MCP Server"), result)
}

func TestGetter_AppDataDir_DarwinHomeDirError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		GOOS().
		Return("darwin").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return("", assert.AnError).
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.Error(t, err)
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, result)
}

func TestGetter_AppDataDir_HomeDirError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		GOOS().
		Return("linux").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return("", assert.AnError).
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.Error(t, err)
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, result)
}

func TestGetter_AppDataDir_WindowsEmptyAPPDATA(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		GOOS().
		Return("windows").
		Once()

	mockOSLayer.EXPECT().
		Getenv("APPDATA").
		Return("").
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APPDATA")
	assert.Empty(t, result)
}

func TestGetter_AppDataDir_UnsupportedOS(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		GOOS().
		Return("freebsd").
		Once()

	getter := appdatadir.New(mockOSLayer, &mocks.MockConfigFactory{})

	// Act
	result, err := getter.AppDataDir()

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "freebsd")
	assert.Empty(t, result)
}

func TestGetter_SandboxDataDir_DefaultWhenNoOverride(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockConfig.EXPECT().
		MATLABSandboxSessionDirectory().
		Return("").
		Once()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	expectedHome := filepath.Join("home", "user")
	expectedVersion := 1

	mockOSLayer.EXPECT().
		GOOS().
		Return("linux").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return(expectedHome, nil).
		Once()

	getter := appdatadir.New(mockOSLayer, mockConfigFactory)

	// Act
	result, err := getter.SandboxDataDir(expectedVersion)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(expectedHome, ".MathWorks", "MATLABSandbox", fmt.Sprintf("v%d", expectedVersion)), result)
}

func TestGetter_SandboxDataDir_UsesOverride(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	expectedOverride := filepath.Join(t.TempDir(), "sessions")

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockConfig.EXPECT().
		MATLABSandboxSessionDirectory().
		Return(expectedOverride).
		Once()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	expectedVersion := 1

	getter := appdatadir.New(mockOSLayer, mockConfigFactory)

	// Act
	result, err := getter.SandboxDataDir(expectedVersion)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedOverride, result)
}

func TestGetter_SandboxDataDir_RelativeOverrideIsRejected(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	expectedRelativeOverride := filepath.Join("relative", "sessions")

	mockConfig.EXPECT().
		MATLABSandboxSessionDirectory().
		Return(expectedRelativeOverride).
		Once()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	expectedVersion := 1

	getter := appdatadir.New(mockOSLayer, mockConfigFactory)

	// Act
	result, err := getter.SandboxDataDir(expectedVersion)

	// Assert
	require.Error(t, err)
	assert.Empty(t, result)
}

func TestGetter_SessionDataDir_AppendsVersionToAppDataDir(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	expectedHome := filepath.Join("home", "user")
	expectedVersion := 2

	mockOSLayer.EXPECT().
		GOOS().
		Return("linux").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return(expectedHome, nil).
		Once()

	getter := appdatadir.New(mockOSLayer, mockConfigFactory)

	// Act
	result, err := getter.SessionDataDir(expectedVersion)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(expectedHome, ".MathWorks", "MATLABMCPServer", fmt.Sprintf("v%d", expectedVersion)), result)
}

func TestGetter_SandboxDataDir_DefaultAppendsVersion(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockConfig := &configmocks.MockConfig{}
	defer mockConfig.AssertExpectations(t)

	mockConfig.EXPECT().
		MATLABSandboxSessionDirectory().
		Return("").
		Once()

	mockConfigFactory := &mocks.MockConfigFactory{}
	defer mockConfigFactory.AssertExpectations(t)

	mockConfigFactory.EXPECT().
		Config().
		Return(mockConfig, nil).
		Once()

	expectedHome := filepath.Join("home", "user")
	expectedVersion := 2

	mockOSLayer.EXPECT().
		GOOS().
		Return("linux").
		Once()

	mockOSLayer.EXPECT().
		UserHomeDir().
		Return(expectedHome, nil).
		Once()

	getter := appdatadir.New(mockOSLayer, mockConfigFactory)

	// Act
	result, err := getter.SandboxDataDir(expectedVersion)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(expectedHome, ".MathWorks", "MATLABSandbox", fmt.Sprintf("v%d", expectedVersion)), result)
}
