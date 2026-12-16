// Copyright 2026 The MathWorks, Inc.

package npmtarball

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	outputDirPermissions = 0o755
	tarballPermissions   = 0o644

	binDirFlag   = "bin-dir"
	readmeFlag   = "readme"
	licenseFlag  = "license"
	licensesFlag = "licenses"
	outFlag      = "out"
)

var (
	ErrInvalidFlags = errors.New("invalid flags")
	ErrMissingFlag  = errors.New("flag is required")
)

func (t *Tarball) Run(stdout, stderr io.Writer, args []string) error {
	fs := flag.NewFlagSet("npm-gen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	binDir := fs.String(binDirFlag, "", "folder that holds the four release binaries")
	readme := fs.String(readmeFlag, "", "README.md to include in the package")
	license := fs.String(licenseFlag, "", "LICENSE.md to include in the package")
	licenses := fs.String(licensesFlag, "", "folder of third-party licenses to include in the package")
	out := fs.String(outFlag, "", "path of the tarball to write")
	release := fs.Bool("release", false, "reject a version that is not a clean release tag")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFlags, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected argument %q", ErrInvalidFlags, fs.Arg(0))
	}
	for _, name := range []string{binDirFlag, readmeFlag, licenseFlag, licensesFlag, outFlag} {
		if fs.Lookup(name).Value.String() == "" {
			return fmt.Errorf("%w: --%s", ErrMissingFlag, name)
		}
	}

	if err := os.Remove(*out); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove the previous tarball %s: %w", *out, err)
	}

	version, err := t.binaries.Version(*binDir)
	if err != nil {
		return err
	}

	if err := t.writeAtomically(*out, Inputs{
		Version:     version,
		Release:     *release,
		BinDir:      *binDir,
		Binaries:    t.binaries.Names(),
		ReadmePath:  *readme,
		LicensePath: *license,
		LicensesDir: *licenses,
	}); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Wrote %s (version %s)\n", *out, version) //nolint:errcheck // stdout write; nothing actionable on failure
	return nil
}

// A failed run must not leave a partial tarball where a later step expects a complete one.
func (t *Tarball) writeAtomically(out string, in Inputs) error {
	dir := filepath.Dir(out)
	if err := os.MkdirAll(dir, outputDirPermissions); err != nil {
		return fmt.Errorf("failed to create %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".npm-gen-*.tgz")
	if err != nil {
		return fmt.Errorf("failed to create a temporary file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) //nolint:errcheck // after the rename there is nothing to remove

	if err := t.Write(tmp, in); err != nil {
		tmp.Close() //nolint:errcheck,gosec // the write error is the one to report
		return err
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close %s: %w", tmpPath, err)
	}
	if err := os.Chmod(tmpPath, tarballPermissions); err != nil {
		return fmt.Errorf("failed to set permissions on %s: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, out); err != nil {
		return fmt.Errorf("failed to move the tarball to %s: %w", out, err)
	}
	return nil
}
