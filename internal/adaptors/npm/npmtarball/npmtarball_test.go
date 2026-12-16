// Copyright 2026 The MathWorks, Inc.

package npmtarball_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/npm/npmtarball"
	npmtarballmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/npm/npmtarball"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fixtureDirPermissions  fs.FileMode = 0o750
	fixtureFilePermissions fs.FileMode = 0o600
	expectedFileMode       fs.FileMode = 0o644
	expectedExecutableMode fs.FileMode = 0o755
)

type entry struct {
	header  *tar.Header
	content []byte
}

func TestNewTarball_HappyPath(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	// Act
	result := npmtarball.New(mockBinaries)

	// Assert
	require.NotNil(t, result)
}

func TestTarball_Write_HappyPath(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	tarball := npmtarball.New(mockBinaries)

	// Act
	var buf bytes.Buffer
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	entries := readEntries(t, buf.Bytes())
	assert.Equal(t, "1.2.3", packageJSON(t, entries)["version"])
	assert.Equal(t, []byte("binary matlab-mcp-server-macos-arm64"), entries["package/bin/matlab-mcp-server-macos-arm64"].content)
	assert.Equal(t, []byte("beta license"), entries["package/licenses/example_com_beta-5e6f7a8b/LICENSE.txt"].content)
}

func TestTarball_Write_SetsFixedModes(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	expectedModes := map[string]fs.FileMode{
		"package/package.json": expectedFileMode,
		"package/index.js":     expectedExecutableMode,
		"package/README.md":    expectedFileMode,
		"package/LICENSE.md":   expectedFileMode,
		"package/licenses/example_com_alpha-1a2b3c4d/LICENSE":        expectedFileMode,
		"package/licenses/example_com_alpha-1a2b3c4d/component.json": expectedFileMode,
		"package/licenses/example_com_beta-5e6f7a8b/LICENSE.txt":     expectedFileMode,
		"package/bin/matlab-mcp-server-linux-x64":                    expectedExecutableMode,
		"package/bin/matlab-mcp-server-macos-arm64":                  expectedExecutableMode,
		"package/bin/matlab-mcp-server-macos-x64":                    expectedExecutableMode,
		"package/bin/matlab-mcp-server-windows-x64.exe":              expectedFileMode,
	}
	tarball := npmtarball.New(mockBinaries)

	// Act
	var buf bytes.Buffer
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	modes := make(map[string]fs.FileMode)
	for name, e := range readEntries(t, buf.Bytes()) {
		modes[name] = fs.FileMode(e.header.Mode) //nolint:gosec // tar header modes are permission bits
	}
	assert.Equal(t, expectedModes, modes)
}

func TestTarball_Write_IsReproducible(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	tarball := npmtarball.New(mockBinaries)

	// Act
	var first, second bytes.Buffer
	require.NoError(t, tarball.Write(&first, in))
	require.NoError(t, tarball.Write(&second, in))

	// Assert
	assert.Equal(t, first.Bytes(), second.Bytes())
}

func TestTarball_Write_EntriesAreFixedTimeRegularFilesUnderPackage(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	expectedModTime := time.Date(1985, time.October, 26, 8, 15, 0, 0, time.UTC)
	tarball := npmtarball.New(mockBinaries)

	// Act
	var buf bytes.Buffer
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	for name, e := range readEntries(t, buf.Bytes()) {
		assert.True(t, expectedModTime.Equal(e.header.ModTime), "%s has mod time %s", name, e.header.ModTime)
		assert.True(t, strings.HasPrefix(name, "package/"), "%s is outside package/", name)
		assert.Equal(t, byte(tar.TypeReg), e.header.Typeflag, "%s is not a regular file", name)
	}
}

func TestTarball_Write_PackageJSONPreservesTemplateFields(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	tarball := npmtarball.New(mockBinaries)

	// Act
	var buf bytes.Buffer
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	pkg := packageJSON(t, readEntries(t, buf.Bytes()))

	assert.Equal(t, "@mathworks/matlab-mcp-server", pkg["name"])
	assert.Equal(t, "io.github.matlab/matlab-mcp-server", pkg["mcpName"])
	assert.Equal(t, "module", pkg["type"])
	assert.Equal(t, map[string]any{"matlab-mcp-server": "./index.js"}, pkg["bin"])
	assert.Equal(t, []any{"index.js", "bin/", "README.md", "LICENSE.md", "licenses/"}, pkg["files"])
	assert.NotContains(t, pkg, "scripts", "the package must not declare install scripts")
	assert.Equal(t, map[string]any{"access": "public", "registry": "https://registry.npmjs.org/"}, pkg["publishConfig"])

	engines, ok := pkg["engines"].(map[string]any)
	require.True(t, ok)
	assert.NotEmpty(t, engines["node"])
}

func TestTarball_Write_WrapperStartsWithNodeShebang(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	tarball := npmtarball.New(mockBinaries)

	// Act
	var buf bytes.Buffer
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	wrapper := readEntries(t, buf.Bytes())["package/index.js"].content
	assert.True(t, bytes.HasPrefix(wrapper, []byte("#!/usr/bin/env node\n")))
}

func TestTarball_Write_PseudoVersionKeepsPrereleaseAndBuildMetadata(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v0.15.1-0.20261014173842-01d8ec4e4333+dirty")
	tarball := npmtarball.New(mockBinaries)

	// Act
	var buf bytes.Buffer
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "0.15.1-0.20261014173842-01d8ec4e4333+dirty", packageJSON(t, readEntries(t, buf.Bytes()))["version"])
}

func TestTarball_Write_ReleaseRejectsNonReleaseVersion(t *testing.T) {
	for _, version := range []string{"v0.15.0+dirty", "v0.15.1-0.20261014173842-01d8ec4e4333", "v0.15.0-rc.1"} {
		t.Run(version, func(t *testing.T) {
			// Arrange
			mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
			defer mockBinaries.AssertExpectations(t)

			in := writeInputs(t, version)
			in.Release = true
			tarball := npmtarball.New(mockBinaries)

			// Act
			err := tarball.Write(io.Discard, in)

			// Assert
			require.ErrorIs(t, err, npmtarball.ErrNotReleaseVersion)
		})
	}
}

func TestTarball_Write_ReleaseAcceptsCleanVersion(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v0.15.0")
	in.Release = true
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Write(io.Discard, in)

	// Assert
	require.NoError(t, err)
}

func TestTarball_Write_RejectsVersionWithoutModuleVersion(t *testing.T) {
	for _, version := range []string{"(devel)", "(unknown)", "", "v", "1.2.3"} {
		t.Run(version, func(t *testing.T) {
			// Arrange
			mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
			defer mockBinaries.AssertExpectations(t)

			in := writeInputs(t, version)
			tarball := npmtarball.New(mockBinaries)

			// Act
			err := tarball.Write(io.Discard, in)

			// Assert
			require.ErrorIs(t, err, npmtarball.ErrNotModuleVersion)
		})
	}
}

func TestTarball_Write_MissingBinary(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	require.NoError(t, os.Remove(filepath.Join(in.BinDir, "matlab-mcp-server-macos-x64")))
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Write(io.Discard, in)

	// Assert
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestTarball_Write_MissingLicensesFolder(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	require.NoError(t, os.RemoveAll(in.LicensesDir))
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Write(io.Discard, in)

	// Assert
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestTarball_Write_EmptyLicensesFolder(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	require.NoError(t, os.RemoveAll(in.LicensesDir))
	require.NoError(t, os.MkdirAll(filepath.Join(in.LicensesDir, "example_com_alpha-1a2b3c4d"), fixtureDirPermissions))
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Write(io.Discard, in)

	// Assert
	require.ErrorIs(t, err, npmtarball.ErrNoFilesToShip)
}

func TestTarball_Write_LicensesFolderRejectsSymlink(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	if err := os.Symlink(in.LicensePath, filepath.Join(in.LicensesDir, "LINKED")); err != nil {
		t.Skipf("cannot create a symlink here: %v", err)
	}
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Write(io.Discard, in)

	// Assert
	require.ErrorIs(t, err, npmtarball.ErrNotRegularFile)
}

func TestTarball_Write_LicensesPathIsAFile(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	in.LicensesDir = in.LicensePath
	tarball := npmtarball.New(mockBinaries)

	// Act
	err := tarball.Write(io.Discard, in)

	// Assert
	require.ErrorIs(t, err, npmtarball.ErrNotDirectory)
}

func TestTarball_Write_LicensesFolderSkipsDotfiles(t *testing.T) {
	// Arrange
	mockBinaries := &npmtarballmocks.MockReleaseBinaries{}
	defer mockBinaries.AssertExpectations(t)

	in := writeInputs(t, "v1.2.3")
	require.NoError(t, os.WriteFile(filepath.Join(in.LicensesDir, ".DS_Store"), []byte("finder"), fixtureFilePermissions))
	require.NoError(t, os.MkdirAll(filepath.Join(in.LicensesDir, ".git"), fixtureDirPermissions))
	require.NoError(t, os.WriteFile(filepath.Join(in.LicensesDir, ".git", "config"), []byte("git"), fixtureFilePermissions))
	tarball := npmtarball.New(mockBinaries)
	var buf bytes.Buffer

	// Act
	err := tarball.Write(&buf, in)

	// Assert
	require.NoError(t, err)
	entries := readEntries(t, buf.Bytes())
	assert.NotContains(t, entries, "package/licenses/.DS_Store")
	assert.NotContains(t, entries, "package/licenses/.git/config")
	assert.Contains(t, entries, "package/licenses/example_com_alpha-1a2b3c4d/LICENSE")
}

func releaseBinaries() []string {
	return []string{
		"matlab-mcp-server-linux-x64",
		"matlab-mcp-server-macos-arm64",
		"matlab-mcp-server-macos-x64",
		"matlab-mcp-server-windows-x64.exe",
	}
}

func writeInputs(t *testing.T, version string) npmtarball.Inputs {
	t.Helper()

	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	require.NoError(t, os.MkdirAll(binDir, fixtureDirPermissions))
	for _, name := range releaseBinaries() {
		require.NoError(t, os.WriteFile(filepath.Join(binDir, name), []byte("binary "+name), fixtureFilePermissions))
	}
	readme := filepath.Join(dir, "README.md")
	require.NoError(t, os.WriteFile(readme, []byte("# README\n"), fixtureFilePermissions))
	license := filepath.Join(dir, "LICENSE.md")
	require.NoError(t, os.WriteFile(license, []byte("LICENSE\n"), fixtureFilePermissions))
	licenses := filepath.Join(dir, "licenses")
	for path, content := range map[string]string{
		"example_com_alpha-1a2b3c4d/LICENSE":        "alpha license",
		"example_com_alpha-1a2b3c4d/component.json": "{}",
		"example_com_beta-5e6f7a8b/LICENSE.txt":     "beta license",
	} {
		full := filepath.Join(licenses, filepath.FromSlash(path))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), fixtureDirPermissions))
		require.NoError(t, os.WriteFile(full, []byte(content), fixtureFilePermissions))
	}

	return npmtarball.Inputs{
		Version:     version,
		BinDir:      binDir,
		Binaries:    releaseBinaries(),
		ReadmePath:  readme,
		LicensePath: license,
		LicensesDir: licenses,
	}
}

func readEntries(t *testing.T, tarball []byte) map[string]entry {
	t.Helper()

	gz, err := gzip.NewReader(bytes.NewReader(tarball))
	require.NoError(t, err)
	defer gz.Close() //nolint:errcheck // read-only stream; a close error loses nothing

	entries := make(map[string]entry)
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		content, err := io.ReadAll(tr)
		require.NoError(t, err)
		entries[h.Name] = entry{
			header:  h,
			content: content,
		}
	}
	return entries
}

func packageJSON(t *testing.T, entries map[string]entry) map[string]any {
	t.Helper()

	var pkg map[string]any
	require.NoError(t, json.Unmarshal(entries["package/package.json"].content, &pkg))
	return pkg
}
