// Copyright 2026 The MathWorks, Inc.

//go:build windows

package sessiondetails_test

import (
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/filepermissions"
	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
	"github.com/matlab/matlab-mcp-server/tests/testutils/sessiondetails"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestPublish_WindowsProtectedPermissions(t *testing.T) {
	// Arrange
	homeDir := t.TempDir()
	checker := filepermissions.New(osfacade.New())

	// Act: publishing again also exercises replacement of an existing session file.
	for range 2 {
		_, err := sessiondetails.Publish(homeDir, `{"port":8080}`)
		require.NoError(t, err)

		// Assert
		tests := []struct {
			name  string
			path  string
			isDir bool
		}{
			{name: "session folder", path: filepath.Dir(sessiondetails.ResolveSessionDetailsPath(homeDir)), isDir: true},
			{name: "session file", path: sessiondetails.ResolveSessionDetailsPath(homeDir)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				userOnly, err := checker.IsUserOnly(tt.path, tt.isDir)
				require.NoError(t, err)
				assert.True(t, userOnly)

				sd, err := windows.GetNamedSecurityInfo(tt.path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
				require.NoError(t, err)
				control, _, err := sd.Control()
				require.NoError(t, err)
				assert.NotZero(t, control&windows.SE_DACL_PROTECTED)
			})
		}
	}
}
