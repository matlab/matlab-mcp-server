// Copyright 2026 The MathWorks, Inc.

package binaryversion_test

import (
	"path/filepath"
	"runtime/debug"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/npm/binaryversion"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	binaryversionmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/npm/binaryversion"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const binDir = "/release/bin"

func buildInfo(version, goos, goarch string) *debug.BuildInfo {
	return &debug.BuildInfo{
		Main: debug.Module{Path: "github.com/matlab/matlab-mcp-server", Version: version},
		Settings: []debug.BuildSetting{
			{Key: "GOOS", Value: goos},
			{Key: "GOARCH", Value: goarch},
		},
	}
}

func TestNewBinaryVersion_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	// Act
	result := binaryversion.New(mockOSLayer)

	// Assert
	require.NotNil(t, result)
}

func TestBinaryVersion_Version_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(buildInfo("v1.2.3", "linux", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-arm64")).
		Return(buildInfo("v1.2.3", "darwin", "arm64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-x64")).
		Return(buildInfo("v1.2.3", "darwin", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-windows-x64.exe")).
		Return(buildInfo("v1.2.3", "windows", "amd64"), nil).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	version, err := b.Version(binDir)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "v1.2.3", version)
}

func TestBinaryVersion_Version_ReadBuildInfoFileError(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(nil, messages.AnError).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	_, err := b.Version(binDir)

	// Assert
	require.ErrorIs(t, err, messages.AnError)
}

func TestBinaryVersion_Version_BinaryBuiltForWrongArchitecture(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(buildInfo("v1.2.3", "linux", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-arm64")).
		Return(buildInfo("v1.2.3", "darwin", "amd64"), nil).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	_, err := b.Version(binDir)

	// Assert
	require.ErrorIs(t, err, binaryversion.ErrWrongPlatform)
}

func TestBinaryVersion_Version_BinaryBuiltForWrongOS(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(buildInfo("v1.2.3", "linux", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-arm64")).
		Return(buildInfo("v1.2.3", "darwin", "arm64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-x64")).
		Return(buildInfo("v1.2.3", "darwin", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-windows-x64.exe")).
		Return(buildInfo("v1.2.3", "linux", "amd64"), nil).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	_, err := b.Version(binDir)

	// Assert
	require.ErrorIs(t, err, binaryversion.ErrWrongPlatform)
}

func TestBinaryVersion_Version_BinariesReportDifferentVersions(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(buildInfo("v1.2.3", "linux", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-arm64")).
		Return(buildInfo("v1.2.3", "darwin", "arm64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-x64")).
		Return(buildInfo("v1.2.4", "darwin", "amd64"), nil).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	_, err := b.Version(binDir)

	// Assert
	require.ErrorIs(t, err, binaryversion.ErrVersionMismatch)
}

func TestBinaryVersion_Version_FirstBinaryHasNoModuleVersion(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(buildInfo("", "linux", "amd64"), nil).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	_, err := b.Version(binDir)

	// Assert
	require.ErrorIs(t, err, binaryversion.ErrNoModuleVersion)
}

func TestBinaryVersion_Version_LaterBinaryHasNoModuleVersion(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-linux-x64")).
		Return(buildInfo("v1.2.3", "linux", "amd64"), nil).
		Once()
	mockOSLayer.EXPECT().
		ReadBuildInfoFile(filepath.Join(binDir, "matlab-mcp-server-macos-arm64")).
		Return(buildInfo("", "darwin", "arm64"), nil).
		Once()

	b := binaryversion.New(mockOSLayer)

	// Act
	_, err := b.Version(binDir)

	// Assert
	require.ErrorIs(t, err, binaryversion.ErrNoModuleVersion)
}

func TestBinaryVersion_Names_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &binaryversionmocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	b := binaryversion.New(mockOSLayer)

	// Act
	names := b.Names()

	// Assert
	assert.Equal(t, []string{
		"matlab-mcp-server-linux-x64",
		"matlab-mcp-server-macos-arm64",
		"matlab-mcp-server-macos-x64",
		"matlab-mcp-server-windows-x64.exe",
	}, names)
}
