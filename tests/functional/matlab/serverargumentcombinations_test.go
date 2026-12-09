// Copyright 2026 The MathWorks, Inc.

package functional_test

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/tests/testutils/mcpclient"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmatlab"
	"github.com/matlab/matlab-mcp-server/tests/testutils/pathcontrol"
	"github.com/stretchr/testify/suite"
)

const (
	mockConnectionDetails          = "<connection details of the mock MATLAB>"
	warningLevel                   = "WARN"
	ignoredArgumentPrefix          = "Ignored --"
	ignoredArgumentReasonSeparator = ": "
)

type serverArgument struct {
	name  string
	value string
}

type serverArgumentCombinationCase struct {
	name                     string
	flags                    []serverArgument
	environment              []serverArgument
	expectedIgnoredArguments []serverArgument
}

type serverLogEntry struct {
	Level   string `json:"level"`
	Message string `json:"msg"`
}

func serverArgumentCombinationCases() []serverArgumentCombinationCase {
	notInstalledMATLABRoot := filepath.Join("MATLAB", "R2025b")
	unusedWorkingFolder := filepath.Join("work", "unused")

	return []serverArgumentCombinationCase{
		{
			name: "Existing_LaunchArguments_IgnoresRootAndFolder",
			flags: []serverArgument{
				{
					name:  "matlab-session-mode",
					value: "existing",
				},
				{
					name:  "matlab-root",
					value: notInstalledMATLABRoot,
				},
				{
					name:  "initial-working-folder",
					value: unusedWorkingFolder,
				},
				{
					name:  "matlab-display-mode",
					value: "nodesktop",
				},
			},
			expectedIgnoredArguments: []serverArgument{
				{
					name:  "matlab-root",
					value: notInstalledMATLABRoot,
				},
				{
					name:  "initial-working-folder",
					value: unusedWorkingFolder,
				},
			},
		},
		{
			name: "New_ConnectionDetailsFlag_IgnoresSessionMode",
			flags: []serverArgument{
				{
					name:  "matlab-session-mode",
					value: "new",
				},
				{
					name:  "matlab-session-connection-details",
					value: mockConnectionDetails,
				},
			},
			expectedIgnoredArguments: []serverArgument{
				{
					name:  "matlab-session-mode",
					value: "new",
				},
			},
		},
		{
			name: "New_ConnectionDetailsVariable_IgnoresSessionMode",
			flags: []serverArgument{
				{
					name:  "matlab-session-mode",
					value: "new",
				},
			},
			environment: []serverArgument{
				{
					name:  "MW_MCP_SERVER_MATLAB_SESSION_CONNECTION_DETAILS",
					value: mockConnectionDetails,
				},
			},
			expectedIgnoredArguments: []serverArgument{
				{
					name:  "matlab-session-mode",
					value: "new",
				},
			},
		},
	}
}

type ServerArgumentCombinationsTestSuite struct {
	ExistingMATLABSessionTestSuite
}

func TestServerArgumentCombinationsTestSuite(t *testing.T) {
	suite.Run(t, new(ServerArgumentCombinationsTestSuite))
}

func (s *ServerArgumentCombinationsTestSuite) SetupSubTest() {
	s.SetupTest()
}

func (s *ServerArgumentCombinationsTestSuite) TestCombination_AttachesAndLogsIgnoredArguments() {
	for _, tc := range serverArgumentCombinationCases() {
		s.Run(tc.name, func() {
			// Arrange
			ctx := s.T().Context()
			code := "disp('" + tc.name + "')"

			usesMockConnectionDetails := slices.ContainsFunc(slices.Concat(tc.flags, tc.environment), func(argument serverArgument) bool {
				return argument.value == mockConnectionDetails
			})
			var mockSession *mockmatlab.Session
			if usesMockConnectionDetails {
				mockSession = s.startMockMATLAB()
			} else {
				mockSession = s.startDiscoverableMockMATLAB()
			}

			detailsJSON, err := mockSession.ToSessionDetailsJSON()
			s.Require().NoError(err, "should serialize session details")

			args := make([]string, 0, len(tc.flags))
			for _, flag := range tc.flags {
				args = append(args, "--"+flag.name+"="+withMockConnectionDetails(flag.value, detailsJSON))
			}

			env := s.defaultEnv
			for _, variable := range tc.environment {
				env = pathcontrol.UpdateEnvEntry(env, variable.name, withMockConnectionDetails(variable.value, detailsJSON))
			}

			// Act
			session, err := s.CreateSessionWithEnv(env, args...)
			s.Require().NoError(err, "the server should start")
			defer s.CleanupSession(session, true)

			output, err := session.EvaluateCode(ctx, code, s.T().TempDir())

			// Assert
			s.Require().NoError(err)
			s.Contains(output, code)
			s.assertMockReceivedEval(mockSession, code)
			s.ElementsMatch(tc.expectedIgnoredArguments, s.ignoredArgumentsInServerLog(session))
		})
	}
}

func withMockConnectionDetails(value string, detailsJSON string) string {
	if value == mockConnectionDetails {
		return detailsJSON
	}
	return value
}

func (s *ServerArgumentCombinationsTestSuite) ignoredArgumentsInServerLog(session *mcpclient.LoggedSession) []serverArgument {
	s.T().Helper()
	serverLogs, err := session.ReadServerLogs()
	s.Require().NoError(err, "should read server logs")

	var ignoredArguments []serverArgument
	for line := range strings.SplitSeq(serverLogs, "\n") {
		var entry serverLogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if entry.Level != warningLevel {
			continue
		}

		ignoredArgument, isIgnoredArgument := strings.CutPrefix(entry.Message, ignoredArgumentPrefix)
		if !isIgnoredArgument {
			continue
		}

		nameAndValue, _, hasReason := strings.Cut(ignoredArgument, ignoredArgumentReasonSeparator)
		s.Require().True(hasReason, "ignored argument line should give a reason: %q", entry.Message)

		name, value, hasValue := strings.Cut(nameAndValue, "=")
		s.Require().True(hasValue, "ignored argument line should give the value: %q", entry.Message)

		ignoredArguments = append(ignoredArguments, serverArgument{
			name:  name,
			value: value,
		})
	}

	return ignoredArguments
}
