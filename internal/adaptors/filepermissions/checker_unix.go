// Copyright 2026 The MathWorks, Inc.

//go:build !windows

package filepermissions

import (
	"os"
	"syscall"
)

func isUserOnly(osLayer OSLayer, path string, isDir bool) (bool, error) {
	info, err := osLayer.Stat(path)
	if err != nil {
		return false, err
	}

	if info.IsDir() != isDir {
		return false, nil
	}

	perm := info.Mode().Perm()
	if isDir {
		return perm == 0o700, nil
	}

	return perm == 0o400 || perm == 0o600, nil
}

func isNotWritableByOthers(osLayer OSLayer, path string, isDir bool) (bool, error) {
	info, err := osLayer.Stat(path)
	if err != nil {
		return false, err
	}

	if info.IsDir() != isDir {
		return false, nil
	}

	// No group or other write bit: only the owner can change the file or folder.
	return info.Mode().Perm()&0o022 == 0, nil
}

// isOwnedByTrustedUser accepts an owner that is the current user or root. Root is the Unix
// equivalent of Administrators on Windows: it can already read and write any file.
func isOwnedByTrustedUser(osLayer OSLayer, path string) (bool, error) {
	info, err := osLayer.Stat(path)
	if err != nil {
		return false, err
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false, nil
	}
	return stat.Uid == 0 || int(stat.Uid) == os.Getuid(), nil
}
