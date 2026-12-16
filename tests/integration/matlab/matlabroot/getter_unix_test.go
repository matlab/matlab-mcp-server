// Copyright 2026 The MathWorks, Inc.

//go:build !windows

package matlabroot_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/testutils"
	"github.com/matlab/matlab-mcp-server/tests/integration"
	"github.com/matlab/matlab-mcp-server/tests/testconfig"
	"github.com/matlab/matlab-mcp-server/tests/testutils/fakematlab"
	"github.com/stretchr/testify/require"
)

const folderPermissions os.FileMode = 0o750

func TestMATLABRootGetter_GetAll_PathEntryThroughSymlink_ReturnsSymlinkTargetRoot(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	base := t.TempDir()
	realRoot := filepath.Join(base, "real")
	symlinkRoot := filepath.Join(base, "symlink")

	_, err := fakematlab.NewPlaceholder(realRoot)
	require.NoError(t, err)

	expectedRoot, err := filepath.EvalSymlinks(realRoot)
	require.NoError(t, err)

	require.NoError(t, os.Symlink(realRoot, symlinkRoot))

	t.Setenv("PATH", filepath.Join(symlinkRoot, "bin"))

	target := integration.NewEmptyApplication().MATLABRootGetter

	// Act
	result := target.GetAll(mockLogger)

	// Assert
	require.Equal(t, []string{expectedRoot}, result)
}

func TestMATLABRootGetter_GetAll_SymlinkedExecutableOnPath_ReturnsExecutableTargetRoot(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	base := t.TempDir()
	realRoot := filepath.Join(base, "real")
	linkFolder := filepath.Join(base, "links")

	placeholder, err := fakematlab.NewPlaceholder(realRoot)
	require.NoError(t, err)

	expectedRoot, err := filepath.EvalSymlinks(realRoot)
	require.NoError(t, err)

	require.NoError(t, os.Mkdir(linkFolder, folderPermissions))
	require.NoError(t, os.Symlink(placeholder.Path(), filepath.Join(linkFolder, testconfig.MATLABExeName)))

	t.Setenv("PATH", linkFolder)

	target := integration.NewEmptyApplication().MATLABRootGetter

	// Act
	result := target.GetAll(mockLogger)

	// Assert
	require.Equal(t, []string{expectedRoot}, result)
}

func TestMATLABRootGetter_GetAll_DotDotAfterSymlinkedFolder_AppliesDotDotToSymlinkTarget(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	base := t.TempDir()
	installRoot := filepath.Join(base, "install")
	nestedFolder := filepath.Join(installRoot, "nested")
	aliasFolder := filepath.Join(base, "alias")

	_, err := fakematlab.NewPlaceholder(installRoot)
	require.NoError(t, err)

	expectedRoot, err := filepath.EvalSymlinks(installRoot)
	require.NoError(t, err)

	require.NoError(t, os.Mkdir(nestedFolder, folderPermissions))
	require.NoError(t, os.Symlink(nestedFolder, aliasFolder))

	// strings.Join keeps the "..", which filepath.Join would clean away
	t.Setenv("PATH", strings.Join([]string{aliasFolder, "..", "bin"}, string(filepath.Separator)))

	target := integration.NewEmptyApplication().MATLABRootGetter

	// Act
	result := target.GetAll(mockLogger)

	// Assert
	require.Equal(t, []string{expectedRoot}, result)
}
