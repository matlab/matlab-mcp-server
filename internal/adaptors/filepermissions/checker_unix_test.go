// Copyright 2026 The MathWorks, Inc.

//go:build !windows

package filepermissions_test

import (
	"os"
	"syscall"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/filepermissions"
	permissionmocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/filepermissions"
	osfacademocks "github.com/matlab/matlab-mcp-server/mocks/facades/osfacade"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChecker_IsUserOnly_Unix(t *testing.T) {
	tests := []struct {
		name     string
		isDir    bool
		mode     uint32
		expected bool
	}{
		{name: "file 0600 is accepted", mode: 0o600, expected: true},
		{name: "file 0400 is accepted", mode: 0o400, expected: true},
		{name: "file 0500 is rejected", mode: 0o500},
		{name: "file 0644 is rejected", mode: 0o644},
		{name: "file 0640 is rejected", mode: 0o640},
		{name: "folder 0700 is accepted", isDir: true, mode: 0o700, expected: true},
		{name: "folder 0755 is rejected", isDir: true, mode: 0o755},
		{name: "folder 0750 is rejected", isDir: true, mode: 0o750},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			const path = "entry"
			osLayer := permissionmocks.NewMockOSLayer(t)
			info := osfacademocks.NewMockFileInfo(t)
			mode := osfacademocks.NewMockFileMode(t)

			osLayer.EXPECT().
				Stat(path).
				Return(info, nil).
				Once()

			info.EXPECT().
				IsDir().
				Return(tt.isDir).
				Once()

			info.EXPECT().
				Mode().
				Return(mode).
				Once()

			mode.EXPECT().
				Perm().
				Return(tt.mode).
				Once()

			checker := filepermissions.New(osLayer)

			// Act
			ok, err := checker.IsUserOnly(path, tt.isDir)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tt.expected, ok)
		})
	}
}

func TestChecker_KindMismatchIsRejected(t *testing.T) {
	tests := []struct {
		name  string
		check func(*filepermissions.Checker, string, bool) (bool, error)
	}{
		{name: "user-only", check: (*filepermissions.Checker).IsUserOnly},
		{name: "not writable by others", check: (*filepermissions.Checker).IsNotWritableByOthers},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, isDir := range []bool{false, true} {
				name := "folder as file"
				if isDir {
					name = "file as folder"
				}
				t.Run(name, func(t *testing.T) {
					// Arrange
					const path = "entry"
					osLayer := permissionmocks.NewMockOSLayer(t)
					info := osfacademocks.NewMockFileInfo(t)

					osLayer.EXPECT().
						Stat(path).
						Return(info, nil).
						Once()

					info.EXPECT().
						IsDir().
						Return(!isDir).
						Once()

					checker := filepermissions.New(osLayer)

					// Act
					ok, err := tt.check(checker, path, isDir)

					// Assert
					require.NoError(t, err)
					assert.False(t, ok)
				})
			}
		})
	}
}

func TestChecker_StatErrorReturnsError(t *testing.T) {
	tests := []struct {
		name  string
		check func(*filepermissions.Checker, string) (bool, error)
	}{
		{name: "user-only", check: func(c *filepermissions.Checker, path string) (bool, error) {
			return c.IsUserOnly(path, false)
		}},
		{name: "not writable by others", check: func(c *filepermissions.Checker, path string) (bool, error) {
			return c.IsNotWritableByOthers(path, false)
		}},
		{name: "owned by current user", check: (*filepermissions.Checker).IsOwnedByTrustedUser},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			const path = "missing.json"
			osLayer := permissionmocks.NewMockOSLayer(t)

			osLayer.EXPECT().
				Stat(path).
				Return(nil, os.ErrNotExist).
				Once()

			checker := filepermissions.New(osLayer)

			// Act
			ok, err := tt.check(checker, path)

			// Assert
			require.ErrorIs(t, err, os.ErrNotExist)
			assert.False(t, ok)
		})
	}
}

func TestChecker_IsNotWritableByOthers_Unix(t *testing.T) {
	tests := []struct {
		name     string
		isDir    bool
		mode     uint32
		expected bool
	}{
		{name: "file 0644 is accepted: others can read but not write", mode: 0o644, expected: true},
		{name: "file 0600 is accepted", mode: 0o600, expected: true},
		{name: "file 0664 is rejected: group can write", mode: 0o664},
		{name: "file 0646 is rejected: others can write", mode: 0o646},
		{name: "folder 0755 is accepted", isDir: true, mode: 0o755, expected: true},
		{name: "folder 0775 is rejected: group can write", isDir: true, mode: 0o775},
		{name: "folder 0757 is rejected: others can write", isDir: true, mode: 0o757},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			const path = "entry"
			osLayer := permissionmocks.NewMockOSLayer(t)
			info := osfacademocks.NewMockFileInfo(t)
			mode := osfacademocks.NewMockFileMode(t)

			osLayer.EXPECT().
				Stat(path).
				Return(info, nil).
				Once()

			info.EXPECT().
				IsDir().
				Return(tt.isDir).
				Once()

			info.EXPECT().
				Mode().
				Return(mode).
				Once()

			mode.EXPECT().
				Perm().
				Return(tt.mode).
				Once()

			checker := filepermissions.New(osLayer)

			// Act
			ok, err := checker.IsNotWritableByOthers(path, tt.isDir)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tt.expected, ok)
		})
	}
}

func TestChecker_IsOwnedByTrustedUser_Unix(t *testing.T) {
	uid := uint32(os.Getuid()) //nolint:gosec // a uid fits in uint32
	tests := []struct {
		name     string
		metadata any
		expected bool
	}{
		{name: "file owned by the current user is accepted", metadata: &syscall.Stat_t{Uid: uid}, expected: true},
		{name: "file owned by root is accepted", metadata: &syscall.Stat_t{Uid: 0}, expected: true},
		{name: "file owned by another user is rejected", metadata: &syscall.Stat_t{Uid: uid + 1}},
		{name: "missing ownership metadata is rejected"},
		{name: "unexpected ownership metadata is rejected", metadata: struct{}{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			const path = "cert.pem"
			osLayer := permissionmocks.NewMockOSLayer(t)
			info := osfacademocks.NewMockFileInfo(t)

			osLayer.EXPECT().
				Stat(path).
				Return(info, nil).
				Once()

			info.EXPECT().
				Sys().
				Return(tt.metadata).
				Once()

			checker := filepermissions.New(osLayer)

			// Act
			owned, err := checker.IsOwnedByTrustedUser(path)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tt.expected, owned)
		})
	}
}
