// Copyright 2026 The MathWorks, Inc.

// Package filepermissions checks that session files and folders are accessible only by
// the current user.
package filepermissions

import "github.com/matlab/matlab-mcp-server/internal/facades/osfacade"

type OSLayer interface {
	Stat(filePath string) (osfacade.FileInfo, error)
}

type Checker struct {
	osLayer OSLayer
}

func New(osLayer OSLayer) *Checker {
	return &Checker{osLayer: osLayer}
}

// IsUserOnly reports whether path is accessible only by the current user. On Unix a
// file must have mode 0400 or 0600 and a folder mode 0700. On Windows the DACL must be protected
// and grant access only to the current user, SYSTEM and Administrators.
func (c *Checker) IsUserOnly(path string, isDir bool) (bool, error) {
	return isUserOnly(c.osLayer, path, isDir)
}

// IsNotWritableByOthers reports whether no user or group other than the current user (and
// SYSTEM and Administrators on Windows) can write to path. It is used for the certificate
// and its folder, where the concern is substitution rather than disclosure.
func (c *Checker) IsNotWritableByOthers(path string, isDir bool) (bool, error) {
	return isNotWritableByOthers(c.osLayer, path, isDir)
}

// IsOwnedByTrustedUser reports whether path is owned by a trusted principal: the current user,
// and on Windows also SYSTEM and Administrators, or on Unix also root. An owner can change a file's
// permissions at any time, so an untrusted owner could weaken the rules above after they were
// checked. Trusted principals already have full access under those rules, so they are safe owners.
func (c *Checker) IsOwnedByTrustedUser(path string) (bool, error) {
	return isOwnedByTrustedUser(c.osLayer, path)
}
