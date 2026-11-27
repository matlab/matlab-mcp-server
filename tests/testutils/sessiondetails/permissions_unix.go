// Copyright 2026 The MathWorks, Inc.

//go:build !windows

package sessiondetails

import (
	"fmt"
	"os"
)

func ensureFileSecure(path string) error {
	return os.Chmod(path, 0o600)
}

func ensureFolderSecure(path string) error {
	return os.Chmod(path, 0o700) //nolint:gosec // A session or certificate folder requires user-only mode 0700.
}

func AssertFileSecure(path string) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("failed to stat session details file: %w", err)
	}

	if fileInfo.Mode().Perm() != 0o600 {
		return fmt.Errorf("expected permissions 0600, got %04o", fileInfo.Mode().Perm())
	}

	return nil
}

func ExposeToOtherUsers(path string) error {
	return os.Chmod(path, 0o644) //nolint:gosec // Tests need a session file that other users can read.
}
