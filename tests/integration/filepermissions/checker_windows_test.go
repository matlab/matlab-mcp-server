// Copyright 2026 The MathWorks, Inc.

//go:build windows

package filepermissions_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/matlab/matlab-mcp-server/tests/integration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChecker_IsUserOnly_FileWithInheritedDACL_IsRejected(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "sessionDetails.json")
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0o600))

	target := integration.NewEmptyApplication().PermissionsChecker

	// Act
	userOnly, err := target.IsUserOnly(path, false)

	// Assert
	require.NoError(t, err)
	assert.False(t, userOnly)
}
