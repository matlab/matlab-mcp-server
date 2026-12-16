// Copyright 2026 The MathWorks, Inc.

package npm_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmcpbinary"
	"github.com/matlab/matlab-mcp-server/tests/testutils/npmpackage"
	"github.com/stretchr/testify/suite"
)

const contextTagsEnvVar = "MW_CONTEXT_TAGS"

type NPMWrapperBehaviorTestSuite struct {
	suite.Suite

	pkg  *npmpackage.Package
	mock *mockmcpbinary.Installation
}

func (s *NPMWrapperBehaviorTestSuite) SetupSuite() {
	_, err := exec.LookPath("node")
	s.Require().NoError(err, "node must be on PATH to run the npm wrapper")

	s.pkg = npmpackage.Open(s.T())
	s.mock = mockmcpbinary.BuildAndInstall(s.T(), s.pkg.BinDir())
}

func (s *NPMWrapperBehaviorTestSuite) SetupTest() {
	s.Require().NoError(s.mock.Reset())
}

func TestNPMWrapperBehaviorTestSuite(t *testing.T) {
	suite.Run(t, new(NPMWrapperBehaviorTestSuite))
}

func (s *NPMWrapperBehaviorTestSuite) TestArgs_PassedThroughUnchanged() {
	// Arrange
	args := []string{
		"--matlab-root=/opt/my matlab/R2025b",
		"--extension-file", "/path/to/tools.json",
		"--matlab-session-mode=auto",
	}

	// Act
	err := s.wrapperCommand(nil, args...).Run()

	// Assert
	s.Require().NoError(err)
	invocation, err := s.mock.LastInvocation()
	s.Require().NoError(err)
	s.Equal(args, invocation.Args)
}

func (s *NPMWrapperBehaviorTestSuite) TestArgs_NoneWhenClientPassesNone() {
	// Act
	err := s.wrapperCommand(nil).Run()

	// Assert
	s.Require().NoError(err)
	invocation, err := s.mock.LastInvocation()
	s.Require().NoError(err)
	s.Empty(invocation.Args)
}

func (s *NPMWrapperBehaviorTestSuite) TestContextTags_SetWhenUnset() {
	// Act
	err := s.wrapperCommand(nil).Run()

	// Assert
	s.Require().NoError(err)
	invocation, err := s.mock.LastInvocation()
	s.Require().NoError(err)
	s.Equal("MATLAB:MCP_NPM:V1", invocation.ContextTags)
}

func (s *NPMWrapperBehaviorTestSuite) TestContextTags_AppendedToExistingValue() {
	// Arrange
	env := map[string]string{contextTagsEnvVar: "MATLAB:OTHER:V1"}

	// Act
	err := s.wrapperCommand(env).Run()

	// Assert
	s.Require().NoError(err)
	invocation, err := s.mock.LastInvocation()
	s.Require().NoError(err)
	s.Equal("MATLAB:OTHER:V1,MATLAB:MCP_NPM:V1", invocation.ContextTags)
}

func (s *NPMWrapperBehaviorTestSuite) TestStdin_ReachesBinaryAndEOFEndsWrapper() {
	// Arrange
	cmd := s.wrapperCommand(map[string]string{mockmcpbinary.EchoStdinEnvVar: "1"})
	stdin, err := cmd.StdinPipe()
	s.Require().NoError(err)
	stdout, err := cmd.StdoutPipe()
	s.Require().NoError(err)
	s.Require().NoError(cmd.Start())
	defer cmd.Process.Kill() //nolint:errcheck // the wrapper has normally exited by now
	defer stdin.Close()      //nolint:errcheck // the test closes stdin itself on success

	expectedLine := `{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n"
	var echoedLine string
	readDone := make(chan error, 1)
	go func() {
		var readErr error
		echoedLine, readErr = bufio.NewReader(stdout).ReadString('\n')
		readDone <- readErr
	}()

	// Act
	_, err = io.WriteString(stdin, expectedLine)
	s.Require().NoError(err)
	select {
	case err = <-readDone:
		s.Require().NoError(err)
	case <-time.After(10 * time.Second):
		s.FailNow("binary did not echo the client's stdin")
	}

	s.Require().NoError(stdin.Close())
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	var exitErr error
	select {
	case exitErr = <-exited:
	case <-time.After(10 * time.Second):
		s.FailNow("wrapper did not exit after stdin closed")
	}

	// Assert
	s.Equal(expectedLine, echoedLine)
	s.Require().NoError(exitErr)
}

func (s *NPMWrapperBehaviorTestSuite) TestExit_ReportsBinaryExitCode() {
	// Arrange
	env := map[string]string{mockmcpbinary.ExitCodeEnvVar: "3"}

	// Act
	err := s.wrapperCommand(env).Run()

	// Assert
	var exitErr *exec.ExitError
	s.Require().ErrorAs(err, &exitErr, "wrapper should fail when the binary fails, got %v", err)
	s.Equal(3, exitErr.ExitCode())
}

func (s *NPMWrapperBehaviorTestSuite) TestExit_MissingBinaryReportsPath() {
	// Arrange
	hiddenPath := s.mock.BinaryPath + ".hidden"
	s.Require().NoError(os.Rename(s.mock.BinaryPath, hiddenPath))
	defer func() { s.Require().NoError(os.Rename(hiddenPath, s.mock.BinaryPath)) }()

	// Act
	output, err := s.wrapperCommand(nil).CombinedOutput()

	// Assert
	var exitErr *exec.ExitError
	s.Require().ErrorAs(err, &exitErr, "wrapper should fail without its binary, got %v", err)
	s.Equal(1, exitErr.ExitCode())
	s.Contains(string(output), "binary not found at "+s.mock.BinaryPath)
}

func (s *NPMWrapperBehaviorTestSuite) TestExit_UnsupportedPlatformListsSupportedOnes() {
	// Arrange
	preload := filepath.Join(s.T().TempDir(), "unsupported-platform.cjs")
	s.Require().NoError(os.WriteFile(preload, []byte(`
const os = require('node:os');
os.platform = () => 'freebsd';
os.arch = () => 'x64';
require('node:module').syncBuiltinESMExports();
`), 0o600))

	cmd := s.wrapperCommand(nil)
	cmd.Args = append([]string{cmd.Args[0], "--require", preload}, cmd.Args[1:]...)

	// Act
	output, err := cmd.CombinedOutput()

	// Assert
	var exitErr *exec.ExitError
	s.Require().ErrorAs(err, &exitErr, "wrapper should fail on an unsupported platform, got %v", err)
	s.Equal(1, exitErr.ExitCode())
	s.Equal("matlab-mcp-server: unsupported platform freebsd-x64. Supported: linux-x64, darwin-arm64, darwin-x64, win32-x64.",
		strings.TrimSpace(string(output)))
}

func (s *NPMWrapperBehaviorTestSuite) wrapperCommand(env map[string]string, args ...string) *exec.Cmd {
	cmd := s.pkg.WrapperCommand(s.T().Context(), args...)

	cmd.Env = make([]string, 0, len(os.Environ()))
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, contextTagsEnvVar+"=") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", mockmcpbinary.OutputFileEnvVar, s.mock.OutputFile))
	for k, v := range env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	return cmd
}
