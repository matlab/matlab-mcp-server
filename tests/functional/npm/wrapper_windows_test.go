// Copyright 2026 The MathWorks, Inc.

//go:build windows

package npm_test

import (
	"io/fs"
	"os"
	"os/exec"
)

func (s *NPMWrapperBehaviorTestSuite) TestExit_CorruptBinaryReportsFailedStart() {
	// Arrange
	hiddenPath := s.mock.BinaryPath + ".hidden"
	s.Require().NoError(os.Rename(s.mock.BinaryPath, hiddenPath))
	defer func() { s.Require().NoError(os.Rename(hiddenPath, s.mock.BinaryPath)) }()

	corruptPermissions := fs.FileMode(0o600)
	s.Require().NoError(os.WriteFile(s.mock.BinaryPath, []byte("not an executable"), corruptPermissions))

	// Act
	output, err := s.wrapperCommand(nil).CombinedOutput()

	// Assert
	var exitErr *exec.ExitError
	s.Require().ErrorAs(err, &exitErr, "wrapper should fail with a corrupt binary, got %v", err)
	s.Equal(1, exitErr.ExitCode())
	s.Contains(string(output), "matlab-mcp-server: failed to start")
}
