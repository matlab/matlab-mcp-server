// Copyright 2025-2026 The MathWorks, Inc.

package pathextractor_test

import (
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/usecases/utils/pathextractor"
	"github.com/stretchr/testify/assert"
)

func TestExtractor_ExtractPathComponents(t *testing.T) {
	// Inputs are LITERAL path strings (not built with path/filepath or os) so the
	// test is independent of the GOOS of the host running it. hostIsWindows selects
	// the MATLAB host's separator rules, not the test host's.
	tests := []struct {
		name          string
		path          string
		hostIsWindows bool
		wantDir       string
		wantName      string
	}{
		// Unix (hostIsWindows == false): only '/' is a separator.
		{
			name:          "Unix nested path",
			path:          "/a/b/test.m",
			hostIsWindows: false,
			wantDir:       "/a/b",
			wantName:      "test",
		},
		{
			name:          "Unix root file preserves root separator",
			path:          "/test.m",
			hostIsWindows: false,
			wantDir:       "/",
			wantName:      "test",
		},
		{
			name:          "Unix file without extension",
			path:          "/a/b/script",
			hostIsWindows: false,
			wantDir:       "/a/b",
			wantName:      "script",
		},
		{
			name:          "Unix multiple dots strips only final extension",
			path:          "/a/b/my.test.m",
			hostIsWindows: false,
			wantDir:       "/a/b",
			wantName:      "my.test",
		},
		{
			name:          "Unix no separator yields empty dir",
			path:          "test.m",
			hostIsWindows: false,
			wantDir:       "",
			wantName:      "test",
		},
		{
			name:          "Unix treats backslash as a normal filename char",
			path:          `/a/b\c.m`,
			hostIsWindows: false,
			wantDir:       "/a",
			wantName:      `b\c`,
		},

		// Windows (hostIsWindows == true): both '\' and '/' are separators.
		{
			name:          "Windows drive path",
			path:          `C:\a\test.m`,
			hostIsWindows: true,
			wantDir:       `C:\a`,
			wantName:      "test",
		},
		{
			name:          "Windows drive root preserves drive separator",
			path:          `C:\test.m`,
			hostIsWindows: true,
			wantDir:       `C:\`,
			wantName:      "test",
		},
		{
			name:          "Windows forward-slash drive root",
			path:          "C:/test.m",
			hostIsWindows: true,
			wantDir:       "C:/",
			wantName:      "test",
		},
		{
			name:          "Windows UNC path",
			path:          `\\server\share\test.m`,
			hostIsWindows: true,
			wantDir:       `\\server\share`,
			wantName:      "test",
		},
		{
			name:          "Windows mixed separators",
			path:          `C:\a/b\test.m`,
			hostIsWindows: true,
			wantDir:       `C:\a/b`,
			wantName:      "test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			dir, name := pathextractor.ExtractPathComponents(tt.path, tt.hostIsWindows)

			// Assert
			assert.Equal(t, tt.wantDir, dir)
			assert.Equal(t, tt.wantName, name)
		})
	}
}
