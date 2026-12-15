// Copyright 2026 The MathWorks, Inc.

package userpathartefacts_test

import (
	"context"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabservices/services/localmatlabsession/directory/matlabfiles"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/userpathartefacts"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var packageCallPattern = regexp.MustCompile(`matlab_mcp\.(\w+)\s*\(`)

const expectedSessionUUID = "0b9f2c3e-1111-2222-3333-444455556666"

func hasDeadline(ctx context.Context) bool {
	_, hasDeadline := ctx.Deadline()
	return hasDeadline && ctx.Err() == nil
}

type fevalFunc = func(context.Context, entities.Logger, entities.FEvalRequest) (entities.FEvalResponse, error)

// respondTo records each request and answers it as MATLAB would on the given platform. The call
// whose function name starts with failAt returns an error once, and cancels the context first
// when cancel is set.
func respondTo(isWindows bool, requests *[]entities.FEvalRequest, failAt string, cancel context.CancelFunc) fevalFunc {
	failed := false
	return func(_ context.Context, _ entities.Logger, req entities.FEvalRequest) (entities.FEvalResponse, error) {
		*requests = append(*requests, req)
		if !failed && failAt != "" && strings.HasPrefix(req.Function, failAt) {
			failed = true
			if cancel != nil {
				cancel()
			}
			return entities.FEvalResponse{}, assert.AnError
		}
		return fakeMATLABReply(isWindows, req), nil
	}
}

func fakeMATLABReply(isWindows bool, req entities.FEvalRequest) entities.FEvalResponse {
	switch {
	case req.Function == "userpath" && isWindows:
		return entities.FEvalResponse{Outputs: []any{`C:\Users\x;C:\otheruser`}}
	case req.Function == "userpath":
		return entities.FEvalResponse{Outputs: []any{"/matlab/userpath:/matlab/otheruser"}}
	case req.Function == "ispc":
		return entities.FEvalResponse{Outputs: []any{isWindows}}
	case req.Function == "isfolder", req.Function == "mkdir":
		return entities.FEvalResponse{Outputs: []any{true}}
	case strings.HasPrefix(req.Function, "installMCPFunctions_"):
		return entities.FEvalResponse{Outputs: []any{req.Arguments[0]}}
	default:
		return entities.FEvalResponse{}
	}
}

// callNames reduces the requests to their step names, with the per-attach names replaced.
func callNames(requests []entities.FEvalRequest) []string {
	names := make([]string, 0, len(requests))
	for _, req := range requests {
		switch {
		case strings.HasPrefix(req.Function, "installMCPFunctions_"):
			names = append(names, "installer")
		case strings.HasPrefix(req.Function, "attachLifetime_"):
			names = append(names, "lifetime")
		default:
			names = append(names, req.Function)
		}
	}
	return names
}

// streamedPackageFiles maps each +matlab_mcp file name in the installer request to its contents.
func streamedPackageFiles(install entities.FEvalRequest) map[string][]byte {
	streamed := make(map[string][]byte)
	pairs := install.Arguments[1:]
	for k := 0; k+1 < len(pairs); k += 2 {
		fileName, isPackageFile := strings.CutPrefix(pairs[k], "+matlab_mcp/")
		if isPackageFile {
			streamed[fileName] = []byte(pairs[k+1])
		}
	}
	return streamed
}

func TestInstall_HappyPath(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()

	var requests []entities.FEvalRequest
	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondTo(false, &requests, "", nil)).
		Times(7)

	// Act
	folder, err := installer.Install(expectedCtx, mockLogger, mockClient)

	// Assert
	require.NoError(t, err)
	assert.Regexp(t, `^/matlab/userpath/matlab-mcp-[0-9a-f-]{36}$`, folder)
	assert.Equal(t, []string{
		"userpath", "ispc", "mkdir", "writelines", "addpath", "installer", "lifetime",
	}, callNames(requests))

	underscored := strings.ReplaceAll(strings.TrimPrefix(path.Base(folder), "matlab-mcp-"), "-", "_")
	installerName := "installMCPFunctions_" + underscored
	lifetimeName := "attachLifetime_" + underscored

	writeInstaller := requests[3]
	assert.Equal(t, folder+"/"+installerName+".m", writeInstaller.Arguments[1])
	assert.Contains(t, writeInstaller.Arguments[0], "function folder = "+installerName+"(")
	assert.NotContains(t, writeInstaller.Arguments[0], "INSTALLER_FUNCTION")

	assert.Equal(t, "addpath", requests[4].Function)
	assert.Equal(t, []string{folder}, requests[4].Arguments)

	expectedStreamed := matlabfiles.New().GetAll()

	install := requests[5]
	assert.Equal(t, installerName, install.Function)
	require.Len(t, install.Arguments, 1+2*len(expectedStreamed)+2)
	assert.Equal(t, folder, install.Arguments[0])
	assert.Equal(t, expectedStreamed, streamedPackageFiles(install))

	lifetimePair := install.Arguments[len(install.Arguments)-2:]
	assert.Equal(t, lifetimeName+".m", lifetimePair[0])
	assert.True(t, strings.HasPrefix(lifetimePair[1], "function "+lifetimeName+"("))
	assert.NotContains(t, lifetimePair[1], "LIFETIME_FUNCTION")

	acquire := requests[6]
	assert.Equal(t, lifetimeName, acquire.Function)
	assert.Equal(t, []string{"acquire", folder, "dir"}, acquire.Arguments)
}

func TestInstall_WindowsBuildsPathsWithBackslashes(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()

	var requests []entities.FEvalRequest
	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondTo(true, &requests, "", nil)).
		Times(7)

	// Act
	folder, err := installer.Install(expectedCtx, mockLogger, mockClient)

	// Assert
	require.NoError(t, err)
	assert.Regexp(t, `^C:\\Users\\x\\matlab-mcp-[0-9a-f-]{36}$`, folder)
	assert.True(t, strings.HasPrefix(requests[3].Arguments[1], folder+`\installMCPFunctions_`), "installer path must use the Windows separator")
}

func TestInstall_UsesFreshUUIDPerCall(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()

	var requests []entities.FEvalRequest
	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondTo(false, &requests, "", nil)).
		Times(14)

	// Act
	folder1, err1 := installer.Install(expectedCtx, mockLogger, mockClient)
	folder2, err2 := installer.Install(expectedCtx, mockLogger, mockClient)

	// Assert
	require.NoError(t, err1)
	require.NoError(t, err2)
	assert.NotEqual(t, folder1, folder2)
}

// respondWithOutput records each request and answers it as fakeMATLABReply does, except that a
// call whose function name starts with function returns output instead.
func respondWithOutput(requests *[]entities.FEvalRequest, function string, output any) fevalFunc {
	return func(_ context.Context, _ entities.Logger, req entities.FEvalRequest) (entities.FEvalResponse, error) {
		*requests = append(*requests, req)
		if strings.HasPrefix(req.Function, function) {
			return entities.FEvalResponse{Outputs: []any{output}}, nil
		}
		return fakeMATLABReply(false, req), nil
	}
}

func TestInstall_EmptyUserpath(t *testing.T) {
	tests := []struct {
		name     string
		userpath string
	}{
		{name: "empty", userpath: ""},
		{name: "empty first entry", userpath: ":/matlab/otheruser"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			installer := userpathartefacts.New()
			mockLogger := testutils.NewInspectableLogger()
			expectedCtx := t.Context()

			// Only userpath and ispc run: no folder exists yet, so there is nothing to clean up.
			var requests []entities.FEvalRequest
			mockClient.EXPECT().
				FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
				RunAndReturn(respondWithOutput(&requests, "userpath", tt.userpath)).
				Times(2)

			// Act
			folder, err := installer.Install(expectedCtx, mockLogger, mockClient)

			// Assert
			require.ErrorIs(t, err, userpathartefacts.ErrUserpathEmpty)
			assert.Empty(t, folder)
			assert.Equal(t, []string{"userpath", "ispc"}, callNames(requests))
		})
	}
}

func TestInstall_MkdirReturnsFalse(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()

	var requests []entities.FEvalRequest
	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondWithOutput(&requests, "mkdir", false)).
		Times(3)

	mockClient.EXPECT().
		FEval(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondTo(false, &requests, "", nil)).
		Times(4)

	// Act
	folder, err := installer.Install(expectedCtx, mockLogger, mockClient)

	// Assert
	require.ErrorIs(t, err, userpathartefacts.ErrFolderNotCreated)
	assert.Empty(t, folder)
	assert.Equal(t, []string{"userpath", "ispc", "mkdir", "lifetime", "rmpath", "rmdir", "isfolder"}, callNames(requests))
}

func TestInstall_UnexpectedFolderReply(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()

	var requests []entities.FEvalRequest
	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondWithOutput(&requests, "installMCPFunctions_", "/matlab/userpath/some-other-folder")).
		Times(6)

	mockClient.EXPECT().
		FEval(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondTo(false, &requests, "", nil)).
		Times(4)

	// Act
	folder, err := installer.Install(expectedCtx, mockLogger, mockClient)

	// Assert
	require.ErrorIs(t, err, userpathartefacts.ErrUnexpectedFolder)
	assert.Empty(t, folder)
	assert.Equal(t, []string{
		"userpath", "ispc", "mkdir", "writelines", "addpath", "installer",
		"lifetime", "rmpath", "rmdir", "isfolder",
	}, callNames(requests))
}

func TestInstall_Failures(t *testing.T) {
	installSteps := []string{
		"userpath", "ispc", "mkdir", "writelines", "addpath", "installer", "lifetime",
	}
	cleanup := []string{"lifetime", "rmpath", "rmdir", "isfolder"}

	tests := []struct {
		name            string
		failAt          string
		expectedSteps   []string
		expectedCleanup []string
	}{
		{
			name:          "userpath fails before any folder exists",
			failAt:        "userpath",
			expectedSteps: installSteps[:1],
		},
		{
			name:            "mkdir fails",
			failAt:          "mkdir",
			expectedSteps:   installSteps[:3],
			expectedCleanup: cleanup,
		},
		{
			name:            "writing the installer fails",
			failAt:          "writelines",
			expectedSteps:   installSteps[:4],
			expectedCleanup: cleanup,
		},
		{
			name:            "addpath fails",
			failAt:          "addpath",
			expectedSteps:   installSteps[:5],
			expectedCleanup: cleanup,
		},
		{
			name:            "the installer fails",
			failAt:          "installMCPFunctions_",
			expectedSteps:   installSteps[:6],
			expectedCleanup: cleanup,
		},
		{
			name:            "acquire fails",
			failAt:          "attachLifetime_",
			expectedSteps:   installSteps[:7],
			expectedCleanup: cleanup,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			installer := userpathartefacts.New()
			mockLogger := testutils.NewInspectableLogger()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			var requests []entities.FEvalRequest
			mockClient.EXPECT().
				FEval(ctx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
				RunAndReturn(respondTo(false, &requests, tt.failAt, cancel)).
				Times(len(tt.expectedSteps))

			if len(tt.expectedCleanup) > 0 {
				mockClient.EXPECT().
					FEval(mock.MatchedBy(hasDeadline), mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
					RunAndReturn(respondTo(false, &requests, "", nil)).
					Times(len(tt.expectedCleanup))
			}

			// Act
			_, err := installer.Install(ctx, mockLogger, mockClient)

			// Assert
			require.ErrorIs(t, err, assert.AnError)
			assert.Equal(t, append(append([]string{}, tt.expectedSteps...), tt.expectedCleanup...), callNames(requests))
			if len(tt.expectedCleanup) > 0 {
				expectedFolder := requests[2].Arguments[0] // the folder passed to mkdir
				expectedLifetimeName := "attachLifetime_" + strings.ReplaceAll(strings.TrimPrefix(path.Base(expectedFolder), "matlab-mcp-"), "-", "_")
				expectedCleanupRequests := []entities.FEvalRequest{
					{Function: expectedLifetimeName, Arguments: []string{"release", expectedFolder}},
					{Function: "rmpath", Arguments: []string{expectedFolder}},
					{Function: "rmdir", Arguments: []string{expectedFolder, "s"}},
					{Function: "isfolder", Arguments: []string{expectedFolder}, NumOutputs: 1},
				}
				assert.Equal(t, expectedCleanupRequests, requests[len(tt.expectedSteps):])

				_, hasWarning := mockLogger.WarnLogs()["Failed to remove the mcpEval folder of a failed install; it may remain until MATLAB exits"]
				assert.True(t, hasWarning, "a cleanup that leaves the folder must be logged")
			}
		})
	}
}

func TestRelease_HappyPath(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()
	folder := "/matlab/userpath/matlab-mcp-" + expectedSessionUUID
	expectedRequest := entities.FEvalRequest{
		Function:  "attachLifetime_0b9f2c3e_1111_2222_3333_444455556666",
		Arguments: []string{"release", folder},
	}

	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), expectedRequest).
		Return(entities.FEvalResponse{}, nil).
		Once()

	// Act
	err := installer.Release(expectedCtx, mockLogger, mockClient, folder)

	// Assert
	require.NoError(t, err)
}

func TestRelease_NotAnMCPEvalFolder(t *testing.T) {
	tests := []struct {
		name   string
		folder string
	}{
		{name: "no prefix", folder: "/matlab/userpath/not-a-folder"},
		{name: "prefix without a UUID", folder: "/matlab/userpath/matlab-mcp-not-a-uuid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			installer := userpathartefacts.New()
			mockLogger := testutils.NewInspectableLogger()

			// Act
			err := installer.Release(t.Context(), mockLogger, mockClient, tt.folder)

			// Assert
			require.ErrorIs(t, err, userpathartefacts.ErrNotMCPEvalFolder)
		})
	}
}

func TestRelease_FEvalError(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()
	folder := "/matlab/userpath/matlab-mcp-" + expectedSessionUUID

	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		Return(entities.FEvalResponse{}, assert.AnError).
		Once()

	// Act
	err := installer.Release(expectedCtx, mockLogger, mockClient, folder)

	// Assert
	require.ErrorIs(t, err, assert.AnError)
}

func TestArtefactsExist(t *testing.T) {
	expectedRequest := entities.FEvalRequest{
		Function:   "which",
		Arguments:  []string{"matlab_mcp.mcpEval"},
		NumOutputs: 1,
	}

	tests := []struct {
		name     string
		response entities.FEvalResponse
		evalErr  error
		expected bool
		wantErr  bool
	}{
		{name: "exists", response: entities.FEvalResponse{Outputs: []any{"/matlab/userpath/matlab-mcp-x/+matlab_mcp/mcpEval.m"}}, expected: true},
		{name: "missing", response: entities.FEvalResponse{Outputs: []any{""}}, expected: false},
		{name: "eval error", evalErr: assert.AnError, wantErr: true},
		{name: "unexpected output type", response: entities.FEvalResponse{Outputs: []any{1.0}}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			installer := userpathartefacts.New()
			mockLogger := testutils.NewInspectableLogger()
			expectedCtx := t.Context()

			mockClient.EXPECT().
				FEval(expectedCtx, mockLogger.AsMockArg(), expectedRequest).
				Return(tt.response, tt.evalErr).
				Once()

			// Act
			exists, err := installer.ArtefactsExist(expectedCtx, mockLogger, mockClient)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, exists)
		})
	}
}

func TestInstall_StreamsEveryPackageFunctionThatStreamedFilesCall(t *testing.T) {
	// Arrange
	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	installer := userpathartefacts.New()
	mockLogger := testutils.NewInspectableLogger()
	expectedCtx := t.Context()

	var requests []entities.FEvalRequest
	mockClient.EXPECT().
		FEval(expectedCtx, mockLogger.AsMockArg(), mock.AnythingOfType("entities.FEvalRequest")).
		RunAndReturn(respondTo(false, &requests, "", nil)).
		Times(7)

	// Act
	_, err := installer.Install(expectedCtx, mockLogger, mockClient)

	// Assert
	require.NoError(t, err)
	install := requests[5]
	require.True(t, strings.HasPrefix(install.Function, "installMCPFunctions_"))

	streamed := streamedPackageFiles(install)
	require.Contains(t, streamed, "mcpEval.m")
	for caller, contents := range streamed {
		for _, match := range packageCallPattern.FindAllStringSubmatch(string(contents), -1) {
			assert.Contains(t, streamed, match[1]+".m", "%s calls matlab_mcp.%s, which the install does not stream", caller, match[1])
		}
	}
}
