// Copyright 2026 The MathWorks, Inc.

//go:build windows

package linkresolver_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/tests/integration"
	"github.com/matlab/matlab-mcp-server/tests/testutils/fakematlab"
	"github.com/stretchr/testify/require"
)

func TestResolver_Resolve_JunctionAsLastElement_ReturnsJunctionTarget(t *testing.T) {
	// Arrange
	base := t.TempDir()
	realBin := filepath.Join(base, "real", "bin")
	binJunction := filepath.Join(base, "binjunction")

	_, err := fakematlab.NewPlaceholder(filepath.Dir(realBin))
	require.NoError(t, err)

	expectedPath, err := filepath.EvalSymlinks(realBin)
	require.NoError(t, err)

	output, err := exec.Command("cmd", "/c", "mklink", "/J", binJunction, realBin).CombinedOutput() //nolint:gosec // test controls both junction paths
	require.NoError(t, err, string(output))

	target := integration.NewEmptyApplication().LinkResolver

	// Act
	result, err := target.Resolve(binJunction)

	// Assert
	require.NoError(t, err)
	require.Equal(t, expectedPath, result)
}
