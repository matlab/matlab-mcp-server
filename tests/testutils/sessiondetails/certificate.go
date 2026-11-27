// Copyright 2026 The MathWorks, Inc.

package sessiondetails

import (
	"fmt"
	"path/filepath"
)

// EnsureFolderSecure gives a folder user-only permissions that its children inherit: mode 0700
// on Unix, and a protected DACL for the current user, SYSTEM and Administrators on Windows.
// A test home under the system temp folder needs this, as a user profile has it by default.
func EnsureFolderSecure(path string) error {
	if err := ensureFolderSecure(path); err != nil {
		return fmt.Errorf("failed to secure folder: %w", err)
	}
	return nil
}

// EnsureCertificateSecure secures a mock certificate and its folder before publishing session details.
func EnsureCertificateSecure(path string) error {
	if err := ensureFolderSecure(filepath.Dir(path)); err != nil {
		return fmt.Errorf("failed to secure certificate folder: %w", err)
	}
	if err := ensureFileSecure(path); err != nil {
		return fmt.Errorf("failed to secure certificate file: %w", err)
	}
	return nil
}
