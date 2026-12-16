// Copyright 2026 The MathWorks, Inc.

package npmtarball

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed assets
var assets embed.FS

const (
	tarballRoot          = "package/"
	fileMode             = 0o644
	executableFileMode   = 0o755
	windowsBinarySuffix  = ".exe"
	nonReleaseMarkers    = "+-"
	moduleVersionPrefix  = "v"
	packageJSONEntryName = "package.json"
	wrapperEntryName     = "index.js"
	readmeEntryName      = "README.md"
	licenseEntryName     = "LICENSE.md"
	licensesEntryDir     = "licenses/"
	binaryEntryDir       = "bin/"
)

var (
	ErrNotModuleVersion  = errors.New("binaries do not report a module version, so npm cannot publish them; rebuild them from a git checkout")
	ErrNotReleaseVersion = errors.New("binaries were not built from a clean release tag; use binaries built from the tag with no local changes")
	ErrNotRegularFile    = errors.New("not a regular file")
	ErrNoFilesToShip     = errors.New("folder holds no files to ship")
	ErrNotDirectory      = errors.New("not a folder")
)

// npm pack gives every entry this fixed time, so the tarball does not depend on
// when or where it was built.
func entryModTime() time.Time {
	return time.Date(1985, time.October, 26, 8, 15, 0, 0, time.UTC)
}

type ReleaseBinaries interface {
	Version(binDir string) (string, error)
	Names() []string
}

type Tarball struct {
	binaries ReleaseBinaries
}

func New(
	binaries ReleaseBinaries,
) *Tarball {
	return &Tarball{
		binaries: binaries,
	}
}

type Inputs struct {
	Version     string
	Release     bool
	BinDir      string
	Binaries    []string
	ReadmePath  string
	LicensePath string
	LicensesDir string
}

func (t *Tarball) Write(w io.Writer, in Inputs) error {
	packageVersion, err := toPackageVersion(in.Version, in.Release)
	if err != nil {
		return err
	}

	packageJSON, err := renderPackageJSON(packageVersion)
	if err != nil {
		return err
	}

	wrapper, err := fs.ReadFile(assets, "assets/"+wrapperEntryName)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", wrapperEntryName, err)
	}

	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)

	if err := writeEntry(tw, packageJSONEntryName, fileMode, packageJSON); err != nil {
		return err
	}
	if err := writeEntry(tw, wrapperEntryName, executableFileMode, wrapper); err != nil {
		return err
	}
	if err := copyEntry(tw, readmeEntryName, fileMode, in.ReadmePath); err != nil {
		return err
	}
	if err := copyEntry(tw, licenseEntryName, fileMode, in.LicensePath); err != nil {
		return err
	}
	if err := copyDirectory(tw, licensesEntryDir, in.LicensesDir); err != nil {
		return err
	}
	for _, name := range in.Binaries {
		mode := int64(executableFileMode)
		if strings.HasSuffix(name, windowsBinarySuffix) {
			mode = fileMode
		}
		if err := copyEntry(tw, binaryEntryDir+name, mode, filepath.Join(in.BinDir, name)); err != nil {
			return err
		}
	}

	if err := tw.Close(); err != nil {
		return fmt.Errorf("failed to finish the tar archive: %w", err)
	}
	if err := gz.Close(); err != nil {
		return fmt.Errorf("failed to finish the gzip stream: %w", err)
	}
	return nil
}

// Go module versions carry a "v" prefix that npm silently drops, and
// development builds report "(devel)" or "(unknown)", which npm cannot publish.
// npm also drops build metadata such as "+dirty" when it publishes, so a release
// with it would publish under a version that does not match its binaries.
func toPackageVersion(version string, release bool) (string, error) {
	packageVersion, ok := strings.CutPrefix(version, moduleVersionPrefix)
	if !ok || packageVersion == "" || packageVersion[0] < '0' || packageVersion[0] > '9' {
		return "", fmt.Errorf("%w: %q", ErrNotModuleVersion, version)
	}
	if release && strings.ContainsAny(packageVersion, nonReleaseMarkers) {
		return "", fmt.Errorf("%w: %q", ErrNotReleaseVersion, version)
	}
	return packageVersion, nil
}

func renderPackageJSON(version string) ([]byte, error) {
	templateContent, err := fs.ReadFile(assets, "assets/"+packageJSONEntryName)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s template: %w", packageJSONEntryName, err)
	}

	var pkg map[string]any
	if err := json.Unmarshal(templateContent, &pkg); err != nil {
		return nil, fmt.Errorf("failed to parse %s template: %w", packageJSONEntryName, err)
	}
	pkg["version"] = version

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(pkg); err != nil {
		return nil, fmt.Errorf("failed to marshal %s: %w", packageJSONEntryName, err)
	}
	return buf.Bytes(), nil
}

func writeEntry(tw *tar.Writer, name string, mode int64, content []byte) error {
	if err := tw.WriteHeader(header(name, mode, int64(len(content)))); err != nil {
		return fmt.Errorf("failed to write %s header: %w", name, err)
	}
	if _, err := tw.Write(content); err != nil {
		return fmt.Errorf("failed to write %s: %w", name, err)
	}
	return nil
}

func copyEntry(tw *tar.Writer, name string, mode int64, sourcePath string) error {
	f, err := os.Open(sourcePath) //nolint:gosec // path comes from the build's own flags
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", name, err)
	}
	defer f.Close() //nolint:errcheck // read-only file; a close error loses nothing

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", name, err)
	}

	if err := tw.WriteHeader(header(name, mode, info.Size())); err != nil {
		return fmt.Errorf("failed to write %s header: %w", name, err)
	}
	if _, err := io.Copy(tw, f); err != nil {
		return fmt.Errorf("failed to write %s: %w", name, err)
	}
	return nil
}

// The binaries bundle third-party modules whose licenses require their notices to
// ship with every binary copy, so an empty or unreadable folder fails the build.
func copyDirectory(tw *tar.Writer, entryDir string, sourceDir string) error {
	info, err := os.Stat(sourceDir)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", entryDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrNotDirectory, sourceDir)
	}

	copied := 0
	err = fs.WalkDir(os.DirFS(sourceDir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("failed to read %s%s: %w", entryDir, path, err)
		}
		if path != "." && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%w: %s%s", ErrNotRegularFile, entryDir, path)
		}
		copied++
		return copyEntry(tw, entryDir+path, fileMode, filepath.Join(sourceDir, filepath.FromSlash(path)))
	})
	if err != nil {
		return err
	}
	if copied == 0 {
		return fmt.Errorf("%w: %s as %s", ErrNoFilesToShip, sourceDir, entryDir)
	}
	return nil
}

func header(name string, mode int64, size int64) *tar.Header {
	return &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     tarballRoot + name,
		Mode:     mode,
		Size:     size,
		ModTime:  entryModTime(),
		Format:   tar.FormatUSTAR,
	}
}
