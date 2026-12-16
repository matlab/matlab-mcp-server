// Copyright 2026 The MathWorks, Inc.

//go:build !windows

package npmtarball_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/npm/npmtarball"
	npmtarballmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/npm/npmtarball"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTarball_Run_WritesWorldReadableFile(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "")
	out := filepath.Join(t.TempDir(), "matlab-mcp-server.tgz")

	mockBinaries.EXPECT().
		Version(in.BinDir).
		Return("v1.2.3", nil).
		Once()
	mockBinaries.EXPECT().
		Names().
		Return(releaseBinaries()).
		Once()

	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Run(io.Discard, io.Discard, []string{
		"--bin-dir", in.BinDir,
		"--readme", in.ReadmePath,
		"--license", in.LicensePath,
		"--licenses", in.LicensesDir,
		"--out", out,
	})

	// Assert
	require.NoError(t, err)
	info, err := os.Stat(out)
	require.NoError(t, err)
	assert.Equal(t, expectedFileMode, info.Mode().Perm())
}
