// Copyright 2026 The MathWorks, Inc.

//go:build windows

package mockmatlab_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/filepermissions"
	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmatlab"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestSession_WaitForReady_SecuresWindowsCertificate(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	certPath := filepath.Join(dir, "cert.pem")
	require.NoError(t, os.WriteFile(certPath, []byte("test certificate"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "connector.securePort"), []byte("31515"), 0o600))
	checker := filepermissions.New(osfacade.New())
	tests := []struct {
		name  string
		path  string
		isDir bool
	}{
		{name: "certificate folder", path: dir, isDir: true},
		{name: "certificate file", path: certPath},
	}
	for _, tt := range tests {
		grantUsersWriteAccess(t, tt.path)
		secure, err := checker.IsNotWritableByOthers(tt.path, tt.isDir)
		require.NoError(t, err)
		require.False(t, secure, "fixture must initially grant write access to Users")
	}
	session := &mockmatlab.Session{SessionDir: dir, APIKey: "test-key"}

	// Act
	details, err := session.WaitForReady(t.Context())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "31515", details.Port)
	assert.Equal(t, []byte("test certificate"), details.CertificatePEM)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			secure, err := checker.IsNotWritableByOthers(tt.path, tt.isDir)
			require.NoError(t, err)
			assert.True(t, secure)
			owned, err := checker.IsOwnedByTrustedUser(tt.path)
			require.NoError(t, err)
			assert.True(t, owned)

			sd, err := windows.GetNamedSecurityInfo(tt.path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
			require.NoError(t, err)
			control, _, err := sd.Control()
			require.NoError(t, err)
			assert.NotZero(t, control&windows.SE_DACL_PROTECTED)
		})
	}
}

func TestSession_WaitForReady_PreservesInheritedConnectionFiles(t *testing.T) {
	// Arrange: the mock process creates these files with inherited DACLs.
	dir := t.TempDir()
	certPath := filepath.Join(dir, "cert.pem")
	portPath := filepath.Join(dir, "connector.securePort")
	eventPath := filepath.Join(dir, "events.json")
	require.NoError(t, os.WriteFile(certPath, []byte("test certificate"), 0o600))
	require.NoError(t, os.WriteFile(portPath, []byte("31515"), 0o600))
	require.NoError(t, os.WriteFile(eventPath, []byte("{}"), 0o600))
	sd, err := windows.GetNamedSecurityInfo(certPath, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	require.NoError(t, err)
	control, _, err := sd.Control()
	require.NoError(t, err)
	require.Zero(t, control&windows.SE_DACL_PROTECTED)
	session := &mockmatlab.Session{SessionDir: dir, APIKey: "test-key"}

	// Act
	_, err = session.WaitForReady(t.Context())

	// Assert
	require.NoError(t, err)
	for _, path := range []string{certPath, portPath, eventPath} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path) //nolint:gosec // Path is a mock connection file created under t.TempDir above.
			require.NoError(t, err)
			assert.NotEmpty(t, data)
		})
	}
}

func grantUsersWriteAccess(t *testing.T, path string) {
	t.Helper()

	users, err := windows.CreateWellKnownSid(windows.WinBuiltinUsersSid)
	require.NoError(t, err)
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	require.NoError(t, err)
	dacl, _, err := sd.DACL()
	require.NoError(t, err)
	require.NotNil(t, dacl)
	entry := windows.EXPLICIT_ACCESS{
		AccessPermissions: windows.GENERIC_WRITE,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_UNKNOWN,
			TrusteeValue: windows.TrusteeValueFromSID(users),
		},
	}
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{entry}, dacl)
	require.NoError(t, err)
	require.NoError(t, windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		acl,
		nil,
	))
}
