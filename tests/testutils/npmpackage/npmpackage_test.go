// Copyright 2026 The MathWorks, Inc.

package npmpackage_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/tests/testutils/npmpackage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type tarEntry struct {
	name     string
	mode     int64
	content  string
	typeflag byte
}

func TestExtract_HappyPath(t *testing.T) {
	// Arrange
	destDir := t.TempDir()
	tarball := buildTarball(t, []tarEntry{
		{name: "package/package.json", mode: 0o644, content: `{"version":"1.2.3"}`},
		{name: "package/bin/matlab-mcp-server-linux-x64", mode: 0o755, content: "binary"},
	})

	// Act
	pkg, err := npmpackage.ExtractForTest(tarball, destDir)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, map[string]fs.FileMode{
		"package.json":                    0o644,
		"bin/matlab-mcp-server-linux-x64": 0o755,
	}, pkg.TarballModes())

	content, err := os.ReadFile(filepath.Join(destDir, "bin", "matlab-mcp-server-linux-x64")) //nolint:gosec // Test file path from t.TempDir()
	require.NoError(t, err)
	assert.Equal(t, "binary", string(content))
}

func TestExtract_RejectsPathTraversal(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/../escape.txt", mode: 0o644, content: "x"},
	})

	// Act
	_, err := npmpackage.ExtractForTest(tarball, t.TempDir())

	// Assert
	require.ErrorIs(t, err, npmpackage.ErrIllegalPath)
}

func TestExtract_RejectsEntryOutsidePackageRoot(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "other/index.js", mode: 0o644, content: "x"},
	})

	// Act
	_, err := npmpackage.ExtractForTest(tarball, t.TempDir())

	// Assert
	require.ErrorIs(t, err, npmpackage.ErrEntryOutsideRoot)
}

func TestExtract_RejectsNonRegularEntry(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/link", mode: 0o777, typeflag: tar.TypeSymlink},
	})

	// Act
	_, err := npmpackage.ExtractForTest(tarball, t.TempDir())

	// Assert
	require.ErrorIs(t, err, npmpackage.ErrUnexpectedEntryType)
}

func TestExtract_RejectsNonGzipInput(t *testing.T) {
	// Arrange
	notGzip := bytes.NewReader([]byte("not a tarball"))

	// Act
	_, err := npmpackage.ExtractForTest(notGzip, t.TempDir())

	// Assert
	require.ErrorIs(t, err, gzip.ErrHeader)
}

func TestPackage_Version_HappyPath(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/package.json", mode: 0o644, content: `{"version":"1.2.3"}`},
	})
	pkg, err := npmpackage.ExtractForTest(tarball, t.TempDir())
	require.NoError(t, err)

	// Act
	version, err := pkg.Version()

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "1.2.3", version)
}

func TestPackage_Version_VersionNotString(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/package.json", mode: 0o644, content: `{"version":123}`},
	})
	pkg, err := npmpackage.ExtractForTest(tarball, t.TempDir())
	require.NoError(t, err)

	// Act
	_, err = pkg.Version()

	// Assert
	require.ErrorIs(t, err, npmpackage.ErrVersionNotString)
}

func TestPackage_Version_MissingFile(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/index.js", mode: 0o755, content: "x"},
	})
	pkg, err := npmpackage.ExtractForTest(tarball, t.TempDir())
	require.NoError(t, err)

	// Act
	_, err = pkg.Version()

	// Assert
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestPackage_Manifest_HappyPath(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/package.json", mode: 0o644, content: `{"bin":{"tool":"./index.js"},"files":["index.js","bin/"]}`},
	})
	pkg, err := npmpackage.ExtractForTest(tarball, t.TempDir())
	require.NoError(t, err)

	// Act
	manifest, err := pkg.Manifest()

	// Assert
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"tool": "./index.js"}, manifest.Bin)
	assert.Equal(t, []string{"index.js", "bin/"}, manifest.Files)
}

func TestPackage_Manifest_InvalidJSON(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/package.json", mode: 0o644, content: `{"bin":`},
	})
	pkg, err := npmpackage.ExtractForTest(tarball, t.TempDir())
	require.NoError(t, err)

	// Act
	_, err = pkg.Manifest()

	// Assert
	var syntaxErr *json.SyntaxError
	require.ErrorAs(t, err, &syntaxErr)
}

func TestPackage_Manifest_MissingFile(t *testing.T) {
	// Arrange
	tarball := buildTarball(t, []tarEntry{
		{name: "package/index.js", mode: 0o755, content: "x"},
	})
	pkg, err := npmpackage.ExtractForTest(tarball, t.TempDir())
	require.NoError(t, err)

	// Act
	_, err = pkg.Manifest()

	// Assert
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func buildTarball(t *testing.T, entries []tarEntry) *bytes.Reader {
	t.Helper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	for _, e := range entries {
		typeflag := e.typeflag
		if typeflag == 0 {
			typeflag = tar.TypeReg
		}
		header := &tar.Header{
			Name:     e.name,
			Mode:     e.mode,
			Size:     int64(len(e.content)),
			Typeflag: typeflag,
		}
		if typeflag != tar.TypeReg {
			header.Size = 0
		}
		require.NoError(t, tw.WriteHeader(header))
		if typeflag == tar.TypeReg {
			_, err := tw.Write([]byte(e.content))
			require.NoError(t, err)
		}
	}

	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return bytes.NewReader(buf.Bytes())
}
