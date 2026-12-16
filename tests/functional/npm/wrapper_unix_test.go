// Copyright 2026 The MathWorks, Inc.

//go:build !windows

package npm_test

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmcpbinary"
)

func (s *NPMWrapperBehaviorTestSuite) TestSignal_ForwardedToBinaryAndReRaised() {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		s.Run(sig.String(), func() {
			// Arrange
			s.Require().NoError(s.mock.Reset())

			cmd := s.wrapperCommand(map[string]string{mockmcpbinary.WaitForSignalEnvVar: "1"})
			// A group of its own lets cleanup kill the wrapper and the blocked mock together.
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			s.Require().NoError(cmd.Start())

			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			defer func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }()

			s.Require().Eventually(func() bool {
				count, err := s.mock.InvocationCount()
				return err == nil && count == 1
			}, 10*time.Second, 20*time.Millisecond, "binary did not start")

			// Act
			s.Require().NoError(cmd.Process.Signal(sig))

			// Assert
			var err error
			select {
			case err = <-done:
			case <-time.After(10 * time.Second):
				s.FailNow("wrapper did not exit after the signal")
			}

			var exitErr *exec.ExitError
			s.Require().ErrorAs(err, &exitErr, "wrapper should end by signal, got %v", err)
			status, ok := exitErr.Sys().(syscall.WaitStatus)
			s.Require().True(ok)
			s.True(status.Signaled(), "wrapper should end by signal, not with exit code %d", status.ExitStatus())
			s.Equal(sig, status.Signal())

			invocation, err := s.mock.LastInvocation()
			s.Require().NoError(err)
			s.Equal(sig.String(), invocation.Signal, "binary should receive the forwarded signal")
		})
	}
}

func (s *NPMWrapperBehaviorTestSuite) TestSignal_QuitForwardedToBinary() {
	// Arrange
	cmd := s.wrapperCommand(map[string]string{mockmcpbinary.WaitForSignalEnvVar: "1"})
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	s.Require().NoError(cmd.Start())

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }()

	s.Require().Eventually(func() bool {
		count, err := s.mock.InvocationCount()
		return err == nil && count == 1
	}, 10*time.Second, 20*time.Millisecond, "binary did not start")

	// Act
	s.Require().NoError(cmd.Process.Signal(syscall.SIGQUIT))

	// Assert
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		s.FailNow("wrapper did not exit after the signal")
	}

	invocation, err := s.mock.LastInvocation()
	s.Require().NoError(err)
	s.Equal(syscall.SIGQUIT.String(), invocation.Signal, "binary should receive the forwarded signal")
}

func (s *NPMWrapperBehaviorTestSuite) TestSignal_NodeHandledSignalReportedAsShellExitCode() {
	for _, sig := range []syscall.Signal{syscall.SIGPIPE, syscall.SIGUSR1} {
		s.Run(sig.String(), func() {
			// Arrange
			hiddenPath := s.mock.BinaryPath + ".hidden"
			s.Require().NoError(os.Rename(s.mock.BinaryPath, hiddenPath))
			defer func() { s.Require().NoError(os.Rename(hiddenPath, s.mock.BinaryPath)) }()

			stub := fmt.Sprintf("#!/bin/sh\nkill -%d $$\n", int(sig))
			stubPermissions := fs.FileMode(0o700)
			s.Require().NoError(os.WriteFile(s.mock.BinaryPath, []byte(stub), stubPermissions))

			// Act
			err := s.wrapperCommand(nil).Run()

			// Assert
			var exitErr *exec.ExitError
			s.Require().ErrorAs(err, &exitErr, "wrapper should fail when the binary dies, got %v", err)
			status, ok := exitErr.Sys().(syscall.WaitStatus)
			s.Require().True(ok)
			s.False(status.Signaled(), "wrapper should exit with a code, not by %s", status.Signal())
			s.Equal(128+int(sig), status.ExitStatus())
		})
	}
}

func (s *NPMWrapperBehaviorTestSuite) TestExit_NonExecutableBinaryReportsPermissionHint() {
	// Arrange
	info, err := os.Stat(s.mock.BinaryPath)
	s.Require().NoError(err)
	s.Require().NoError(os.Chmod(s.mock.BinaryPath, 0o600))
	defer func() { s.Require().NoError(os.Chmod(s.mock.BinaryPath, info.Mode().Perm())) }()

	// Act
	output, err := s.wrapperCommand(nil).CombinedOutput()

	// Assert
	var exitErr *exec.ExitError
	s.Require().ErrorAs(err, &exitErr, "wrapper should fail with a binary it cannot run, got %v", err)
	s.Equal(1, exitErr.ExitCode())
	s.Contains(string(output), "matlab-mcp-server: failed to start: spawn "+s.mock.BinaryPath+" EACCES")
	s.Contains(string(output), "You do not have permission to run it.")
	s.NotContains(string(output), "reinstalling")
}
