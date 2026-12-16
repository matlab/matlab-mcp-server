// Copyright 2026 The MathWorks, Inc.

//go:build windows

package matlabroot_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/testutils"
	"github.com/matlab/matlab-mcp-server/tests/integration"
	"github.com/matlab/matlab-mcp-server/tests/testutils/fakematlab"
	"github.com/stretchr/testify/require"
)

func TestMATLABRootGetter_GetAll_PathEntryThroughJunction_ReturnsJunctionTargetRoot(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	base := t.TempDir()
	realRoot := filepath.Join(base, "real")
	junctionRoot := filepath.Join(base, "junction")

	_, err := fakematlab.NewPlaceholder(realRoot)
	require.NoError(t, err)

	expectedRoot, err := filepath.EvalSymlinks(realRoot)
	require.NoError(t, err)

	output, err := exec.Command("cmd", "/c", "mklink", "/J", junctionRoot, realRoot).CombinedOutput() //nolint:gosec // test controls both junction paths
	require.NoError(t, err, string(output))

	t.Setenv("PATH", filepath.Join(junctionRoot, "bin"))

	target := integration.NewEmptyApplication().MATLABRootGetter

	// Act
	result := target.GetAll(mockLogger)

	// Assert
	require.Equal(t, []string{expectedRoot}, result)
}

func TestMATLABRootGetter_GetAll_PathEntryIsJunction_ReturnsJunctionTargetRoot(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	base := t.TempDir()
	realRoot := filepath.Join(base, "real")
	binJunction := filepath.Join(base, "binjunction")

	_, err := fakematlab.NewPlaceholder(realRoot)
	require.NoError(t, err)

	expectedRoot, err := filepath.EvalSymlinks(realRoot)
	require.NoError(t, err)

	output, err := exec.Command("cmd", "/c", "mklink", "/J", binJunction, filepath.Join(realRoot, "bin")).CombinedOutput() //nolint:gosec // test controls both junction paths
	require.NoError(t, err, string(output))

	t.Setenv("PATH", binJunction)

	target := integration.NewEmptyApplication().MATLABRootGetter

	// Act
	result := target.GetAll(mockLogger)

	// Assert
	require.Equal(t, []string{expectedRoot}, result)
}
