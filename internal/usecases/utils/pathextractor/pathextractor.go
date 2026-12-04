// Copyright 2025-2026 The MathWorks, Inc.

package pathextractor

import "strings"

// Must not use path/filepath: it is compiled for the MCP host's GOOS, not the MATLAB host's.
func ExtractPathComponents(absolutePath string, hostIsWindows bool) (dir string, filenameWithoutExt string) {
	separators := "/"
	if hostIsWindows {
		separators = `/\`
	}

	sep := strings.LastIndexAny(absolutePath, separators)
	if sep < 0 {
		return "", trimExtension(absolutePath)
	}

	base := absolutePath[sep+1:]
	dir = absolutePath[:sep]

	if dir == "" || (hostIsWindows && isDriveOnly(dir)) {
		dir = absolutePath[:sep+1]
	}

	return dir, trimExtension(base)
}

func trimExtension(base string) string {
	dot := strings.LastIndexByte(base, '.')
	if dot < 0 {
		return base
	}
	return base[:dot]
}

func isDriveOnly(s string) bool {
	return len(s) == 2 && isDriveLetter(s[0]) && s[1] == ':'
}

func isDriveLetter(c byte) bool {
	return ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z')
}
