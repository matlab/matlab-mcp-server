// Copyright 2026 The MathWorks, Inc.

//go:build windows

package npm_test

import (
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/matlab/matlab-mcp-server/tests/testutils/mcpserver"
)

func (s *NPMPackageContentsTestSuite) TestInstall_PowerShellLauncherRunsBinary() {
	// Arrange
	ctx := s.T().Context()
	prefix := s.T().TempDir()
	direct := mcpserver.Run(s.T(), s.pkg.BinaryPath(), []string{"--version"}, nil)
	s.installPackage(prefix)

	launcher := filepath.Join(prefix, "node_modules", ".bin", "matlab-mcp-server.ps1")

	// Act
	output, err := exec.CommandContext(ctx, "powershell.exe", //nolint:gosec // Trusted test path
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-File", launcher, "--version",
	).Output()

	// Assert
	s.Require().NoError(err)
	s.Equal(strings.TrimSpace(direct), strings.TrimSpace(string(output)))
}
