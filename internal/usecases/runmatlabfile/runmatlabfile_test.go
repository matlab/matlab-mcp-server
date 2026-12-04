// Copyright 2025-2026 The MathWorks, Inc.

package runmatlabfile_test

import (
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	"github.com/matlab/matlab-mcp-server/internal/usecases/runmatlabfile"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	mocks "github.com/matlab/matlab-mcp-server/mocks/usecases/runmatlabfile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_HappyPath(t *testing.T) {
	// Arrange
	mockPathValidator := &mocks.MockPathValidator{}
	defer mockPathValidator.AssertExpectations(t)

	// Act
	usecase := runmatlabfile.New(mockPathValidator)

	// Assert
	assert.NotNil(t, usecase, "Usecase should not be nil")
}

type hostCase struct {
	hostIsWindows  bool
	scriptDir      string
	scriptPath     string
	scriptFileName string
}

func unixHost(extension string) hostCase {
	return hostCase{
		hostIsWindows:  false,
		scriptDir:      "/some/path/to",
		scriptPath:     "/some/path/to/file" + extension,
		scriptFileName: "file",
	}
}

func windowsHost(extension string) hostCase {
	return hostCase{
		hostIsWindows:  true,
		scriptDir:      `C:\some\path\to`,
		scriptPath:     `C:\some\path\to\file` + extension,
		scriptFileName: "file",
	}
}

func TestUsecase_Execute_HappyPath(t *testing.T) {
	tests := []struct {
		name string
		host hostCase
	}{
		{name: "MATLAB source file on Unix", host: unixHost(".m")},
		{name: "P-code file on Unix", host: unixHost(".p")},
		{name: "MATLAB source file on Windows", host: windowsHost(".m")},
		{name: "P-code file on Windows", host: windowsHost(".p")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockLogger := testutils.NewInspectableLogger()

			mockPathValidator := &mocks.MockPathValidator{}
			defer mockPathValidator.AssertExpectations(t)

			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			ctx := t.Context()

			usecaseRequest := runmatlabfile.Args{ScriptPath: tt.host.scriptPath}

			expectedCdRequest := entities.FEvalRequest{
				Function:   "cd",
				Arguments:  []string{tt.host.scriptDir},
				NumOutputs: 0,
			}

			expectedEvalRequest := entities.EvalRequest{
				Code: tt.host.scriptFileName,
			}

			expectedResponse := entities.EvalResponse{
				ConsoleOutput: "Hello, World!",
				Images:        nil,
			}

			mockPathValidator.EXPECT().
				HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
				Return(tt.host.hostIsWindows, nil).
				Once()

			mockPathValidator.EXPECT().
				ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, tt.host.hostIsWindows, tt.host.scriptPath).
				Return(tt.host.scriptPath, nil).
				Once()

			mockClient.EXPECT().
				FEval(ctx, mockLogger.AsMockArg(), expectedCdRequest).
				Return(entities.FEvalResponse{}, nil).
				Once()

			mockClient.EXPECT().
				Eval(ctx, mockLogger.AsMockArg(), expectedEvalRequest).
				Return(expectedResponse, nil).
				Once()

			usecase := runmatlabfile.New(mockPathValidator)

			// Act
			response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

			// Assert
			require.NoError(t, err, "Execute should not return an error")
			assert.Equal(t, expectedResponse, response, "Response should match expected value")
		})
	}
}

func TestUsecase_Execute_SingleQuoteInPath_PassesPathUnchanged(t *testing.T) {
	tests := []struct {
		name string
		host hostCase
	}{
		{
			name: "Unix MATLAB host",
			host: hostCase{
				hostIsWindows:  false,
				scriptDir:      "/Users/O'Brien/scripts",
				scriptPath:     "/Users/O'Brien/scripts/test.m",
				scriptFileName: "test",
			},
		},
		{
			name: "Windows MATLAB host",
			host: hostCase{
				hostIsWindows:  true,
				scriptDir:      `C:\Users\O'Brien\scripts`,
				scriptPath:     `C:\Users\O'Brien\scripts\test.m`,
				scriptFileName: "test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockLogger := testutils.NewInspectableLogger()

			mockPathValidator := &mocks.MockPathValidator{}
			defer mockPathValidator.AssertExpectations(t)

			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			ctx := t.Context()

			usecaseRequest := runmatlabfile.Args{ScriptPath: tt.host.scriptPath}

			expectedCdRequest := entities.FEvalRequest{
				Function:   "cd",
				Arguments:  []string{tt.host.scriptDir},
				NumOutputs: 0,
			}

			expectedEvalRequest := entities.EvalRequest{
				Code: tt.host.scriptFileName,
			}

			expectedResponse := entities.EvalResponse{
				ConsoleOutput: "Hello, World!",
				Images:        nil,
			}

			mockPathValidator.EXPECT().
				HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
				Return(tt.host.hostIsWindows, nil).
				Once()

			mockPathValidator.EXPECT().
				ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, tt.host.hostIsWindows, tt.host.scriptPath).
				Return(tt.host.scriptPath, nil).
				Once()

			mockClient.EXPECT().
				FEval(ctx, mockLogger.AsMockArg(), expectedCdRequest).
				Return(entities.FEvalResponse{}, nil).
				Once()

			mockClient.EXPECT().
				Eval(ctx, mockLogger.AsMockArg(), expectedEvalRequest).
				Return(expectedResponse, nil).
				Once()

			usecase := runmatlabfile.New(mockPathValidator)

			// Act
			response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

			// Assert
			require.NoError(t, err, "Execute should not return an error")
			assert.Equal(t, expectedResponse, response, "Response should match expected value")
		})
	}
}

func TestUsecase_Execute_InvalidMATLABFileName(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
	}{
		{
			name:     "Name with spaces",
			fileName: "my script",
		},
		{
			name:     "Name starting with a digit",
			fileName: "1script",
		},
		{
			name:     "Name with a hyphen",
			fileName: "my-script",
		},
		{
			name:     "Name with a dot",
			fileName: "my.script",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockLogger := testutils.NewInspectableLogger()

			mockPathValidator := &mocks.MockPathValidator{}
			defer mockPathValidator.AssertExpectations(t)

			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			ctx := t.Context()
			scriptPath := "/some/path/to/" + tt.fileName + ".m"

			usecaseRequest := runmatlabfile.Args{ScriptPath: scriptPath}

			mockPathValidator.EXPECT().
				HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
				Return(false, nil).
				Once()

			mockPathValidator.EXPECT().
				ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, false, scriptPath).
				Return(scriptPath, nil).
				Once()

			usecase := runmatlabfile.New(mockPathValidator)

			// Act
			response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

			// Assert
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid MATLAB file name")
			assert.Empty(t, response, "Response should be empty")
		})
	}
}

func TestUsecase_Execute_ValidateMATLABCodeFileError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockPathValidator := &mocks.MockPathValidator{}
	defer mockPathValidator.AssertExpectations(t)

	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	ctx := t.Context()
	scriptPath := "/some/path/to/file.m"
	expectedError := assert.AnError

	usecaseRequest := runmatlabfile.Args{ScriptPath: scriptPath}

	mockPathValidator.EXPECT().
		HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
		Return(false, nil).
		Once()

	mockPathValidator.EXPECT().
		ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, false, scriptPath).
		Return("", expectedError).
		Once()

	usecase := runmatlabfile.New(mockPathValidator)

	// Act
	response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, response, "Response should be empty")
}

func TestUsecase_Execute_CdFEvalError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockPathValidator := &mocks.MockPathValidator{}
	defer mockPathValidator.AssertExpectations(t)

	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	ctx := t.Context()
	scriptPath := "/some/path/to/file.m"
	expectedError := assert.AnError

	usecaseRequest := runmatlabfile.Args{ScriptPath: scriptPath}

	expectedCdRequest := entities.FEvalRequest{
		Function:   "cd",
		Arguments:  []string{"/some/path/to"},
		NumOutputs: 0,
	}

	mockPathValidator.EXPECT().
		HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
		Return(false, nil).
		Once()

	mockPathValidator.EXPECT().
		ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, false, scriptPath).
		Return(scriptPath, nil).
		Once()

	mockClient.EXPECT().
		FEval(ctx, mockLogger.AsMockArg(), expectedCdRequest).
		Return(entities.FEvalResponse{}, expectedError).
		Once()

	usecase := runmatlabfile.New(mockPathValidator)

	// Act
	response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, response, "Response should be empty")
}

func TestUsecase_Execute_RunMATLABFileEvalError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockPathValidator := &mocks.MockPathValidator{}
	defer mockPathValidator.AssertExpectations(t)

	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	ctx := t.Context()
	scriptPath := "/some/path/to/file.m"
	expectedError := assert.AnError

	usecaseRequest := runmatlabfile.Args{ScriptPath: scriptPath}

	expectedCdRequest := entities.FEvalRequest{
		Function:   "cd",
		Arguments:  []string{"/some/path/to"},
		NumOutputs: 0,
	}

	expectedEvalRequest := entities.EvalRequest{
		Code: "file",
	}

	mockPathValidator.EXPECT().
		HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
		Return(false, nil).
		Once()

	mockPathValidator.EXPECT().
		ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, false, scriptPath).
		Return(scriptPath, nil).
		Once()

	mockClient.EXPECT().
		FEval(ctx, mockLogger.AsMockArg(), expectedCdRequest).
		Return(entities.FEvalResponse{}, nil).
		Once()

	mockClient.EXPECT().
		Eval(ctx, mockLogger.AsMockArg(), expectedEvalRequest).
		Return(entities.EvalResponse{}, expectedError).
		Once()

	usecase := runmatlabfile.New(mockPathValidator)

	// Act
	response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, response, "Response should be empty")
}

func TestUsecase_Execute_CaptureOutput_HappyPath(t *testing.T) {
	tests := []struct {
		name string
		host hostCase
	}{
		{name: "Unix MATLAB host", host: unixHost(".m")},
		{name: "Windows MATLAB host", host: windowsHost(".m")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockLogger := testutils.NewInspectableLogger()

			mockPathValidator := &mocks.MockPathValidator{}
			defer mockPathValidator.AssertExpectations(t)

			mockClient := &entitiesmocks.MockMATLABSessionClient{}
			defer mockClient.AssertExpectations(t)

			ctx := t.Context()

			usecaseRequest := runmatlabfile.Args{
				ScriptPath:    tt.host.scriptPath,
				CaptureOutput: true,
			}

			expectedCdRequest := entities.FEvalRequest{
				Function:   "cd",
				Arguments:  []string{tt.host.scriptDir},
				NumOutputs: 0,
			}

			expectedEvalRequest := entities.EvalRequest{
				Code: tt.host.scriptFileName,
			}

			expectedResponse := entities.EvalResponse{
				ConsoleOutput: "Hello, World!",
				Images:        nil,
			}

			mockPathValidator.EXPECT().
				HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
				Return(tt.host.hostIsWindows, nil).
				Once()

			mockPathValidator.EXPECT().
				ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, tt.host.hostIsWindows, tt.host.scriptPath).
				Return(tt.host.scriptPath, nil).
				Once()

			mockClient.EXPECT().
				FEval(ctx, mockLogger.AsMockArg(), expectedCdRequest).
				Return(entities.FEvalResponse{}, nil).
				Once()

			mockClient.EXPECT().
				EvalWithCapture(ctx, mockLogger.AsMockArg(), expectedEvalRequest).
				Return(expectedResponse, nil).
				Once()

			usecase := runmatlabfile.New(mockPathValidator)

			// Act
			response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

			// Assert
			require.NoError(t, err, "Execute should not return an error")
			assert.Equal(t, expectedResponse, response, "Response should match expected value")
		})
	}
}

func TestUsecase_Execute_CaptureOutput_EvalWithCaptureError(t *testing.T) {
	// Arrange
	mockLogger := testutils.NewInspectableLogger()

	mockPathValidator := &mocks.MockPathValidator{}
	defer mockPathValidator.AssertExpectations(t)

	mockClient := &entitiesmocks.MockMATLABSessionClient{}
	defer mockClient.AssertExpectations(t)

	ctx := t.Context()
	scriptPath := "/some/path/to/file.m"
	expectedError := assert.AnError

	usecaseRequest := runmatlabfile.Args{
		ScriptPath:    scriptPath,
		CaptureOutput: true,
	}

	expectedCdRequest := entities.FEvalRequest{
		Function:   "cd",
		Arguments:  []string{"/some/path/to"},
		NumOutputs: 0,
	}

	expectedEvalRequest := entities.EvalRequest{
		Code: "file",
	}

	mockPathValidator.EXPECT().
		HostIsWindows(ctx, mockLogger.AsMockArg(), mockClient).
		Return(false, nil).
		Once()

	mockPathValidator.EXPECT().
		ValidateMATLABCodeFileWithHostOS(ctx, mockLogger.AsMockArg(), mockClient, false, scriptPath).
		Return(scriptPath, nil).
		Once()

	mockClient.EXPECT().
		FEval(ctx, mockLogger.AsMockArg(), expectedCdRequest).
		Return(entities.FEvalResponse{}, nil).
		Once()

	mockClient.EXPECT().
		EvalWithCapture(ctx, mockLogger.AsMockArg(), expectedEvalRequest).
		Return(entities.EvalResponse{}, expectedError).
		Once()

	usecase := runmatlabfile.New(mockPathValidator)

	// Act
	response, err := usecase.Execute(ctx, mockLogger, mockClient, usecaseRequest)

	// Assert
	require.ErrorIs(t, err, expectedError)
	assert.Empty(t, response, "Response should be empty")
}
