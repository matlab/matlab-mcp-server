// Copyright 2026 The MathWorks, Inc.

package npmtarball_test

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/npm/npmtarball"
	"github.com/matlab/matlab-mcp-server/internal/messages"
	npmtarballmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/npm/npmtarball"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTarball_Run_HappyPath(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "")
	out := filepath.Join(t.TempDir(), "npm", "matlab-mcp-server.tgz")

	mockBinaries.EXPECT().
		Version(in.BinDir).
		Return("v1.2.3", nil).
		Once()
	mockBinaries.EXPECT().
		Names().
		Return(releaseBinaries()).
		Once()

	tarball := npmtarball.New(mockBinaries)
	var stdout bytes.Buffer

	// Act
	err := tarball.Run(&stdout, io.Discard, []string{
		"--bin-dir", in.BinDir,
		"--readme", in.ReadmePath,
		"--license", in.LicensePath,
		"--licenses", in.LicensesDir,
		"--out", out,
	})

	// Assert
	require.NoError(t, err)
	assert.Contains(t, stdout.String(), "Wrote "+out+" (version v1.2.3)")

	content, err := os.ReadFile(out) //nolint:gosec // Test file path from t.TempDir()
	require.NoError(t, err)
	assert.Equal(t, "1.2.3", packageJSON(t, readEntries(t, content))["version"])
}

func TestTarball_Run_ReleaseRejectsBuildMetadataAndWritesNothing(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "")
	outDir := filepath.Join(t.TempDir(), "npm")
	out := filepath.Join(outDir, "matlab-mcp-server.tgz")

	mockBinaries.EXPECT().
		Version(in.BinDir).
		Return("v1.2.3+dirty", nil).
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
		"--release",
	})

	// Assert
	require.ErrorIs(t, err, npmtarball.ErrNotReleaseVersion)
	leftovers, readErr := os.ReadDir(outDir)
	require.NoError(t, readErr)
	assert.Empty(t, leftovers, "a failed run must leave neither the tarball nor a temporary file")
}

func TestTarball_Run_FailedRunRemovesExistingTarball(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "")
	out := filepath.Join(t.TempDir(), "matlab-mcp-server.tgz")
	require.NoError(t, os.WriteFile(out, []byte("previous tarball"), fixtureFilePermissions))
	require.NoError(t, os.Remove(in.ReadmePath))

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
	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.NoFileExists(t, out)
}

func TestTarball_Run_VersionError(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "")
	out := filepath.Join(t.TempDir(), "matlab-mcp-server.tgz")

	mockBinaries.EXPECT().
		Version(in.BinDir).
		Return("", messages.AnError).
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
	require.ErrorIs(t, err, messages.AnError)
	assert.NoFileExists(t, out)
}

func TestTarball_Run_RequiresEveryFlag(t *testing.T) {
	all := map[string]string{
		"bin-dir":  "bin",
		"readme":   "README.md",
		"license":  "LICENSE.md",
		"licenses": "licenses",
		"out":      "out.tgz",
	}
	for missing := range all {
		t.Run(missing, func(t *testing.T) {
			// Arrange
			mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
			defer mockBinaries.AssertExpectations(t)

			var args []string
			for name, value := range all {
				if name != missing {
					args = append(args, "--"+name, value)
				}
			}
			tarball := npmtarball.New(mockBinaries)

			// Act
			err := tarball.Run(io.Discard, io.Discard, args)

			// Assert
			require.ErrorIs(t, err, npmtarball.ErrMissingFlag)
		})
	}
}

func TestTarball_Run_RejectsLeftoverArgument(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "")
	out := filepath.Join(t.TempDir(), "matlab-mcp-server.tgz")
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Run(io.Discard, io.Discard, []string{
		"--bin-dir", in.BinDir,
		"--readme", in.ReadmePath,
		"--license", in.LicensePath,
		"--licenses", in.LicensesDir,
		"--out", out,
		"stray",
		"--release",
	})

	// Assert
	require.ErrorIs(t, err, npmtarball.ErrInvalidFlags)
	require.ErrorContains(t, err, `"stray"`)
	assert.NoFileExists(t, out)
}

func TestTarball_Run_UnknownFlag(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Run(io.Discard, io.Discard, []string{"--no-such-flag"})

	// Assert
	require.ErrorIs(t, err, npmtarball.ErrInvalidFlags)
}
