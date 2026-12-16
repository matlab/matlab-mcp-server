// Copyright 2026 The MathWorks, Inc.

package npmpackage

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/tests/testconfig"
	"github.com/stretchr/testify/require"
)

// npm pack places every file under this top-level directory.
const tarballRoot = "package/"

const extractedDirPermissions fs.FileMode = 0o750

var (
	ErrVersionNotString    = errors.New("package.json version is not a string")
	ErrEntryOutsideRoot    = errors.New("tarball entry is outside " + tarballRoot)
	ErrIllegalPath         = errors.New("illegal file path in tarball")
	ErrUnexpectedEntryType = errors.New("unexpected entry type in tarball")
)

type Package struct {
	tarballPath string
	dir         string
	modes       map[string]fs.FileMode
}

func Open(t *testing.T) *Package {
	t.Helper()

	tarballPath := os.Getenv("NPM_ARTIFACT_PATH")
	require.NotEmpty(t, tarballPath, "NPM_ARTIFACT_PATH must be set")

	f, err := os.Open(tarballPath) //nolint:gosec // Path from trusted env var
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck // read-only file; a close error loses nothing

	pkg, err := extract(f, filepath.Join(t.TempDir(), "package"))
	require.NoError(t, err)
	pkg.tarballPath = tarballPath

	return pkg
}

func (p *Package) TarballPath() string {
	return p.tarballPath
}

func (p *Package) Dir() string {
	return p.dir
}

func (p *Package) BinDir() string {
	return filepath.Join(p.dir, "bin")
}

func (p *Package) BinaryPath() string {
	return filepath.Join(p.BinDir(), "matlab-mcp-server-"+testconfig.OSName+"-"+testconfig.Architecture+testconfig.ExecutableExtension)
}

func (p *Package) TarballModes() map[string]fs.FileMode {
	return p.modes
}

func (p *Package) Version() (string, error) {
	var pkg map[string]any
	if err := p.readManifest(&pkg); err != nil {
		return "", err
	}

	version, ok := pkg["version"].(string)
	if !ok {
		return "", ErrVersionNotString
	}
	return version, nil
}

type Manifest struct {
	Bin   map[string]string `json:"bin"`
	Files []string          `json:"files"`
}

func (p *Package) Manifest() (Manifest, error) {
	var manifest Manifest
	if err := p.readManifest(&manifest); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func (p *Package) readManifest(v any) error {
	content, err := os.ReadFile(filepath.Join(p.dir, "package.json"))
	if err != nil {
		return fmt.Errorf("reading package.json: %w", err)
	}
	if err := json.Unmarshal(content, v); err != nil {
		return fmt.Errorf("parsing package.json: %w", err)
	}
	return nil
}

func (p *Package) WrapperCommand(ctx context.Context, args ...string) *exec.Cmd {
	cmdArgs := append([]string{filepath.Join(p.dir, "index.js")}, args...)
	return exec.CommandContext(ctx, "node", cmdArgs...) //nolint:gosec // Trusted test path
}

func extract(r io.Reader, destDir string) (*Package, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("reading gzip stream: %w", err)
	}
	defer gz.Close() //nolint:errcheck // read-only stream; a close error loses nothing

	cleanDestDir := filepath.Clean(destDir)
	modes := make(map[string]fs.FileMode)

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading tarball: %w", err)
		}

		name, ok := strings.CutPrefix(header.Name, tarballRoot)
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrEntryOutsideRoot, header.Name)
		}
		// filepath.IsLocal rejects absolute paths, ".." traversal, and reserved names, keeping
		// targetPath within destDir. CodeQL recognises this as a sanitizer.
		if !filepath.IsLocal(name) {
			return nil, fmt.Errorf("%w: %s", ErrIllegalPath, header.Name)
		}
		if header.Typeflag != tar.TypeReg {
			return nil, fmt.Errorf("%w %q: %s", ErrUnexpectedEntryType, header.Typeflag, header.Name)
		}

		mode := fs.FileMode(header.Mode).Perm() //nolint:gosec // tar header modes are permission bits
		modes[name] = mode

		targetPath := filepath.Join(cleanDestDir, name) //nolint:gosec // name validated by filepath.IsLocal above
		if err := os.MkdirAll(filepath.Dir(targetPath), extractedDirPermissions); err != nil {
			return nil, fmt.Errorf("creating parent for %s: %w", name, err)
		}
		if err := writeFile(tr, targetPath, mode); err != nil {
			return nil, fmt.Errorf("extracting %s: %w", name, err)
		}
	}

	return &Package{dir: cleanDestDir, modes: modes}, nil
}

func writeFile(r io.Reader, path string, mode fs.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode) //nolint:gosec // path validated by caller
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close() //nolint:errcheck,gosec // the copy error is the one to report
		return err
	}
	return f.Close()
}
