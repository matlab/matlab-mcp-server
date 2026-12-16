// Copyright 2026 The MathWorks, Inc.

package linkresolver_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabservices/services/matlablocator/matlabroot/linkresolver"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/matlabmanager/matlabservices/services/matlablocator/matlabroot/linkresolver"
	osfacademocks "github.com/matlab/matlab-mcp-server/mocks/facades/osfacade"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewResolver_HappyPath(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	// Act
	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Assert
	require.NotNil(t, target)
}

func TestResolver_Resolve_NoJunction_ReturnsEvalSymlinksResult(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	expectedPath := filepath.Join("some", "path")
	expectedResolvedPath := filepath.Join("resolved", "path")

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return(expectedResolvedPath, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedResolvedPath).
		Return(mockDirInfo, nil).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Once()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Once()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.NoError(t, err)
	require.Equal(t, expectedResolvedPath, result)
}

func TestResolver_Resolve_DotDotInPath_PassesPathToEvalSymlinksUncleaned(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	// strings.Join keeps the "..", which filepath.Join would clean away
	expectedPath := strings.Join([]string{"alias", "..", "bin"}, string(filepath.Separator))
	expectedResolvedPath := filepath.Join("install", "bin")

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return(expectedResolvedPath, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedResolvedPath).
		Return(mockDirInfo, nil).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Once()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Once()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.NoError(t, err)
	require.Equal(t, expectedResolvedPath, result)
}

func TestResolver_Resolve_JunctionInPath_ReturnsPathThroughJunctionTarget(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	mockJunctionInfo := &osfacademocks.MockFileInfo{}
	defer mockJunctionInfo.AssertExpectations(t)

	mockJunctionMode := &osfacademocks.MockFileMode{}
	defer mockJunctionMode.AssertExpectations(t)

	expectedPath := filepath.Join("root", "junction", "bin")
	expectedJunctionPath := filepath.Join("root", "junction")
	junctionTarget := filepath.Join("target", "real")
	expectedResolvedPath := filepath.Join("target", "real", "bin")

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return("", assert.AnError).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedPath).
		Return(mockDirInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedJunctionPath).
		Return(mockJunctionInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Readlink(expectedJunctionPath).
		Return(junctionTarget, nil).
		Once()

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedResolvedPath).
		Return(expectedResolvedPath, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedResolvedPath).
		Return(mockDirInfo, nil).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Twice()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Twice()

	mockJunctionInfo.EXPECT().
		Mode().
		Return(mockJunctionMode).
		Once()

	mockJunctionMode.EXPECT().
		Type().
		Return(fs.ModeIrregular).
		Once()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.NoError(t, err)
	require.Equal(t, expectedResolvedPath, result)
}

func TestResolver_Resolve_JunctionInPathWithDotDot_CleansPathBeforeWalking(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	mockJunctionInfo := &osfacademocks.MockFileInfo{}
	defer mockJunctionInfo.AssertExpectations(t)

	mockJunctionMode := &osfacademocks.MockFileMode{}
	defer mockJunctionMode.AssertExpectations(t)

	expectedPath := strings.Join([]string{"root", "other", "..", "junction", "bin"}, string(filepath.Separator))
	expectedCleanedPath := filepath.Join("root", "junction", "bin")
	expectedJunctionPath := filepath.Join("root", "junction")
	junctionTarget := filepath.Join("target", "real")
	expectedResolvedPath := filepath.Join("target", "real", "bin")

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return("", assert.AnError).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedCleanedPath).
		Return(mockDirInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedJunctionPath).
		Return(mockJunctionInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Readlink(expectedJunctionPath).
		Return(junctionTarget, nil).
		Once()

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedResolvedPath).
		Return(expectedResolvedPath, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedResolvedPath).
		Return(mockDirInfo, nil).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Twice()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Twice()

	mockJunctionInfo.EXPECT().
		Mode().
		Return(mockJunctionMode).
		Once()

	mockJunctionMode.EXPECT().
		Type().
		Return(fs.ModeIrregular).
		Once()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.NoError(t, err)
	require.Equal(t, expectedResolvedPath, result)
}

func TestResolver_Resolve_JunctionAsLastElement_ReturnsJunctionTarget(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	mockJunctionInfo := &osfacademocks.MockFileInfo{}
	defer mockJunctionInfo.AssertExpectations(t)

	mockJunctionMode := &osfacademocks.MockFileMode{}
	defer mockJunctionMode.AssertExpectations(t)

	expectedPath := filepath.Join("root", "junction")
	expectedResolvedPath := filepath.Join("target", "real")

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return(expectedPath, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedPath).
		Return(mockJunctionInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Readlink(expectedPath).
		Return(expectedResolvedPath, nil).
		Once()

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedResolvedPath).
		Return(expectedResolvedPath, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedResolvedPath).
		Return(mockDirInfo, nil).
		Once()

	mockJunctionInfo.EXPECT().
		Mode().
		Return(mockJunctionMode).
		Once()

	mockJunctionMode.EXPECT().
		Type().
		Return(fs.ModeIrregular).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Once()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Once()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.NoError(t, err)
	require.Equal(t, expectedResolvedPath, result)
}

func TestResolver_Resolve_ErrorWithoutJunction_ReturnsEvalSymlinksError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	expectedPath := filepath.Join("root", "bin")
	expectedError := assert.AnError
	expectedParentPath := filepath.Dir(expectedPath)
	expectedWorkingDirPath := filepath.Dir(expectedParentPath)

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return("", expectedError).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedPath).
		Return(mockDirInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedParentPath).
		Return(mockDirInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedWorkingDirPath).
		Return(mockDirInfo, nil).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Times(3)

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Times(3)

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.ErrorIs(t, err, expectedError)
	require.Empty(t, result)
}

func TestResolver_Resolve_PathDoesNotExist_ReturnsEvalSymlinksError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	expectedPath := filepath.Join("root", "missing")
	expectedError := assert.AnError
	expectedParentPath := filepath.Dir(expectedPath)
	expectedWorkingDirPath := filepath.Dir(expectedParentPath)

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return("", expectedError).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedPath).
		Return(nil, fs.ErrNotExist).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedParentPath).
		Return(mockDirInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedWorkingDirPath).
		Return(mockDirInfo, nil).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Twice()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Twice()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.ErrorIs(t, err, expectedError)
	require.Empty(t, result)
}

func TestResolver_Resolve_IrregularFileThatIsNotJunction_ReturnsEvalSymlinksError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockDirInfo := &osfacademocks.MockFileInfo{}
	defer mockDirInfo.AssertExpectations(t)

	mockDirMode := &osfacademocks.MockFileMode{}
	defer mockDirMode.AssertExpectations(t)

	mockIrregularInfo := &osfacademocks.MockFileInfo{}
	defer mockIrregularInfo.AssertExpectations(t)

	mockIrregularMode := &osfacademocks.MockFileMode{}
	defer mockIrregularMode.AssertExpectations(t)

	expectedPath := filepath.Join("root", "reparsepoint")
	expectedError := assert.AnError
	expectedParentPath := filepath.Dir(expectedPath)
	expectedWorkingDirPath := filepath.Dir(expectedParentPath)

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return("", expectedError).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedPath).
		Return(mockIrregularInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Readlink(expectedPath).
		Return("", fs.ErrNotExist).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedParentPath).
		Return(mockDirInfo, nil).
		Once()

	mockOSLayer.EXPECT().
		Lstat(expectedWorkingDirPath).
		Return(mockDirInfo, nil).
		Once()

	mockIrregularInfo.EXPECT().
		Mode().
		Return(mockIrregularMode).
		Once()

	mockIrregularMode.EXPECT().
		Type().
		Return(fs.ModeIrregular).
		Once()

	mockDirInfo.EXPECT().
		Mode().
		Return(mockDirMode).
		Twice()

	mockDirMode.EXPECT().
		Type().
		Return(fs.ModeDir).
		Twice()

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.ErrorIs(t, err, expectedError)
	require.Empty(t, result)
}

func TestResolver_Resolve_JunctionLoop_ReturnsTooManyJunctionsError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockFileLayer := &mocks.MockFileLayer{}
	defer mockFileLayer.AssertExpectations(t)

	mockJunctionInfo := &osfacademocks.MockFileInfo{}
	defer mockJunctionInfo.AssertExpectations(t)

	mockJunctionMode := &osfacademocks.MockFileMode{}
	defer mockJunctionMode.AssertExpectations(t)

	expectedPath := filepath.Join("root", "junction")

	mockFileLayer.EXPECT().
		EvalSymlinks(expectedPath).
		Return(expectedPath, nil).
		Times(linkresolver.MaxJunctionHops)

	mockOSLayer.EXPECT().
		Lstat(expectedPath).
		Return(mockJunctionInfo, nil).
		Times(linkresolver.MaxJunctionHops)

	mockOSLayer.EXPECT().
		Readlink(expectedPath).
		Return(expectedPath, nil).
		Times(linkresolver.MaxJunctionHops)

	mockJunctionInfo.EXPECT().
		Mode().
		Return(mockJunctionMode).
		Times(linkresolver.MaxJunctionHops)

	mockJunctionMode.EXPECT().
		Type().
		Return(fs.ModeIrregular).
		Times(linkresolver.MaxJunctionHops)

	target := linkresolver.New(
		mockOSLayer,
		mockFileLayer,
	)

	// Act
	result, err := target.Resolve(expectedPath)

	// Assert
	require.ErrorIs(t, err, linkresolver.ErrTooManyJunctions)
	require.Empty(t, result)
}
