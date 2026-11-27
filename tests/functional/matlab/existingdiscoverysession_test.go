// Copyright 2026 The MathWorks, Inc.

package functional_test

import (
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmatlab"
	"github.com/matlab/matlab-mcp-server/tests/testutils/sessiondetails"
	"github.com/stretchr/testify/suite"
)

type ExistingDiscoverySessionTestSuite struct {
	ExistingMATLABSessionTestSuite
}

func TestExistingDiscoverySessionTestSuite(t *testing.T) {
	suite.Run(t, new(ExistingDiscoverySessionTestSuite))
}

func (s *ExistingDiscoverySessionTestSuite) TestSingleSession_ConnectsSuccessfully() {
	ctx := s.T().Context()

	mockSession := s.startDiscoverableMockMATLAB()

	session := s.createSession("--matlab-session-discovery-timeout=10s")
	defer s.CleanupSession(session, true)

	output, err := session.EvaluateCode(ctx, "disp('discovered')", s.T().TempDir())
	s.Require().NoError(err)
	s.Contains(output, "disp('discovered')")

	s.assertMockReceivedEval(mockSession, "disp('discovered')")
}

func (s *ExistingDiscoverySessionTestSuite) TestSessionDies_RediscoversNewSession() {
	ctx := s.T().Context()

	mockSessionA := s.startDiscoverableMockMATLAB()

	session := s.createSession("--matlab-session-discovery-timeout=15s")
	defer s.CleanupSession(session, false)

	output, err := session.EvaluateCode(ctx, "disp('session A')", s.T().TempDir())
	s.Require().NoError(err)
	s.Contains(output, "disp('session A')")

	s.assertMockReceivedEval(mockSessionA, "disp('session A')")

	s.Require().NoError(mockSessionA.Stop())

	mockSessionB := s.startDiscoverableMockMATLAB()

	output, err = session.EvaluateCode(ctx, "disp('session B')", s.T().TempDir())
	s.Require().NoError(err)
	s.Contains(output, "disp('session B')")

	s.assertMockReceivedEval(mockSessionB, "disp('session B')")
}

func (s *ExistingDiscoverySessionTestSuite) TestNoSessionBeforeTimeout_ReturnsError() {
	ctx := s.T().Context()

	session := s.createSession("--matlab-session-discovery-timeout=2s")
	defer s.CleanupSession(session, false)

	startTime := time.Now()
	_, err := session.EvaluateCode(ctx, "disp('should fail')", s.T().TempDir())
	s.assertTimeoutBoundedFailure(startTime, 2*time.Second, err)
}

func (s *ExistingDiscoverySessionTestSuite) TestLateSession_ConnectsSuccessfully() {
	ctx := s.T().Context()

	session := s.createSession("--matlab-session-discovery-timeout=10s")
	defer s.CleanupSession(session, true)

	type evalResult struct {
		output string
		err    error
	}
	resultCh := make(chan evalResult, 1)
	go func() {
		output, err := session.EvaluateCode(ctx, "disp('late discover')", s.T().TempDir())
		resultCh <- evalResult{output, err}
	}()

	s.waitForServerLog(session, "Discovering existing MATLAB sessions to attach to", 5*time.Second)

	mockSession := s.startDiscoverableMockMATLAB()

	select {
	case result := <-resultCh:
		s.Require().NoError(result.err)
		s.Contains(result.output, "disp('late discover')")
	case <-time.After(10 * time.Second):
		s.FailNow("evaluation did not complete after session details became discoverable")
	}

	s.assertMockReceivedEval(mockSession, "disp('late discover')")
}

func (s *ExistingDiscoverySessionTestSuite) TestSessionDiesWithoutReplacement_ReturnsError() {
	ctx := s.T().Context()

	mockSession := s.startDiscoverableMockMATLAB()

	session := s.createSession("--matlab-session-discovery-timeout=3s")
	defer s.CleanupSession(session, false)

	output, err := session.EvaluateCode(ctx, "disp('session A')", s.T().TempDir())
	s.Require().NoError(err)
	s.Contains(output, "disp('session A')")

	s.assertMockReceivedEval(mockSession, "disp('session A')")

	s.Require().NoError(mockSession.Stop())
	s.Require().NoError(sessiondetails.Remove(s.testHome))

	startTime := time.Now()
	_, err = session.EvaluateCode(ctx, "disp('session should be gone')", s.T().TempDir())
	s.assertTimeoutBoundedFailure(startTime, 3*time.Second, err)
}

const (
	olderModifiedTime = "2026-07-08T14:00:00Z"
	newerModifiedTime = "2026-07-08T15:00:00Z"
)

func (s *ExistingDiscoverySessionTestSuite) TestNewestSessionAcrossAppDataAndSandboxFolders_IsAttached() {
	ctx := s.T().Context()

	appDataSession := s.startMockMATLAB()
	s.shareMockMATLABIn(appDataSession, sessiondetails.ResolveSessionDir(s.testHome), "appdata.json", map[string]any{"modifiedTime": olderModifiedTime})
	sandboxSession := s.startMockMATLAB()
	s.shareMockMATLABIn(sandboxSession, sessiondetails.ResolveSandboxSessionDir(s.testHome), "sandbox.json", map[string]any{"modifiedTime": newerModifiedTime})

	session := s.createSession("--matlab-session-discovery-timeout=10s")
	defer s.CleanupSession(session, true)

	_, err := session.EvaluateCode(ctx, "disp('newest')", s.T().TempDir())
	s.Require().NoError(err)

	s.assertMockReceivedEval(sandboxSession, "disp('newest')")
	s.assertMockReceivedNoRequests(appDataSession)
}

func (s *ExistingDiscoverySessionTestSuite) TestNewerInsecureSessionFile_IsSkipped() {
	ctx := s.T().Context()

	secureSession := s.startMockMATLAB()
	s.shareMockMATLABIn(secureSession, sessiondetails.ResolveSessionDir(s.testHome), "secure.json", map[string]any{"modifiedTime": olderModifiedTime})
	insecureSession := s.startMockMATLAB()
	insecurePath := s.shareMockMATLABIn(insecureSession, sessiondetails.ResolveSessionDir(s.testHome), "insecure.json", map[string]any{"modifiedTime": newerModifiedTime})
	s.Require().NoError(sessiondetails.ExposeToOtherUsers(insecurePath))

	session := s.createSession("--matlab-session-discovery-timeout=10s")
	defer s.CleanupSession(session, true)

	_, err := session.EvaluateCode(ctx, "disp('secure')", s.T().TempDir())
	s.Require().NoError(err)

	s.assertMockReceivedEval(secureSession, "disp('secure')")
	s.assertMockReceivedNoRequests(insecureSession)
}

func (s *ExistingDiscoverySessionTestSuite) TestNewerNonLoopbackSessionFile_IsSkipped() {
	ctx := s.T().Context()

	mockSession := s.startMockMATLAB()
	sessionDir := sessiondetails.ResolveSessionDir(s.testHome)
	s.shareMockMATLABIn(mockSession, sessionDir, "loopback.json", map[string]any{"modifiedTime": olderModifiedTime, "instanceID": "loopback"})
	s.shareMockMATLABIn(mockSession, sessionDir, "remote.json", map[string]any{"modifiedTime": newerModifiedTime, "instanceID": "remote", "host": "remote.invalid"})

	session := s.createSession("--matlab-session-discovery-timeout=10s")
	defer s.CleanupSession(session, true)

	_, err := session.EvaluateCode(ctx, "disp('loopback')", s.T().TempDir())
	s.Require().NoError(err)

	s.assertMockReceivedEval(mockSession, "disp('loopback')")
	s.waitForServerLog(session, "invalid session details: host", 5*time.Second)
}

// --- Session Helpers ---

func (s *ExistingDiscoverySessionTestSuite) startDiscoverableMockMATLAB() *mockmatlab.Session {
	s.T().Helper()
	matlabSession := s.startMockMATLAB()
	_, err := matlabSession.ShareMATLABSession(s.testHome)
	s.Require().NoError(err, "should share MATLAB session for discovery")
	return matlabSession
}

func (s *ExistingDiscoverySessionTestSuite) shareMockMATLABIn(matlabSession *mockmatlab.Session, sessionDir, fileName string, fields map[string]any) string {
	s.T().Helper()
	path, err := matlabSession.ShareMATLABSessionIn(sessionDir, fileName, fields)
	s.Require().NoError(err, "should share MATLAB session for discovery")
	return path
}
