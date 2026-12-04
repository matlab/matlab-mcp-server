// Copyright 2025-2026 The MathWorks, Inc.

package pathvalidator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlab/pathvalidator"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	entitiesmocks "github.com/matlab/matlab-mcp-server/mocks/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The validator never consults the MCP host's filesystem; it interrogates the
// MATLAB host over FEval (ispc to learn the host OS, then isfile/isfolder).
// These tests therefore drive everything through MockMATLABSessionClient with LITERAL
// path strings — never filepath.Abs/Join — so path rules are exercised against
// the queried MATLAB OS rather than the Linux test host.

func ispcRequest() entities.FEvalRequest {
	return entities.FEvalRequest{Function: "ispc", Arguments: []string{}, NumOutputs: 1}
}

func isfileRequest(path string) entities.FEvalRequest {
	return entities.FEvalRequest{Function: "isfile", Arguments: []string{path}, NumOutputs: 1}
}

func isfolderRequest(path string) entities.FEvalRequest {
	return entities.FEvalRequest{Function: "isfolder", Arguments: []string{path}, NumOutputs: 1}
}

func boolResponse(value bool) entities.FEvalResponse {
	return entities.FEvalResponse{Outputs: []any{value}}
}

// expectHostOS sets up the mandatory first ispc round-trip, reporting the MATLAB
// host as Windows (true) or Unix (false).
func expectHostOS(
	session *entitiesmocks.MockMATLABSessionClient,
	logger *testutils.InspectableLogger,
	ctx context.Context,
	hostIsWindows bool,
) {
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), ispcRequest()).
		Return(boolResponse(hostIsWindows), nil).
		Once()
}

func TestNew_HappyPath(t *testing.T) {
	// Act
	validator := pathvalidator.New()

	// Assert
	assert.NotNil(t, validator, "New() should return a non-nil Validator")
}

func TestValidator_ValidateMATLABSourceFile_HappyPath(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	const testPath = "/x/test.m"

	expectHostOS(session, logger, ctx, false)
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
		Return(boolResponse(true), nil).
		Once()

	// Act
	result, err := validator.ValidateMATLABSourceFile(ctx, logger, session, testPath)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, testPath, result)
}

func TestValidator_ValidateMATLABSourceFile_RejectsPCode(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	// .p is a code file, not a source file: rejected before any isfile query.
	expectHostOS(session, logger, ctx, false)

	// Act
	_, err := validator.ValidateMATLABSourceFile(ctx, logger, session, "/x/test.p")

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrUnsupportedFileExtension)
}

func TestValidator_ValidateMATLABCodeFile_HappyPath(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
	}{
		{name: "MATLAB source file", filePath: "/x/test.m"},
		{name: "P-code file", filePath: "/x/test.p"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := testutils.NewInspectableLogger()
			session := entitiesmocks.NewMockMATLABSessionClient(t)
			validator := pathvalidator.New()
			ctx := t.Context()

			expectHostOS(session, logger, ctx, false)
			session.EXPECT().
				FEval(ctx, logger.AsMockArg(), isfileRequest(tt.filePath)).
				Return(boolResponse(true), nil).
				Once()

			// Act
			result, err := validator.ValidateMATLABCodeFile(ctx, logger, session, tt.filePath)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tt.filePath, result)
		})
	}
}

func TestValidator_ValidateMATLABCodeFile_InvalidPath(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
	}{
		{name: "Relative path", filePath: "relative/folder/test.m"},
		{name: "Empty path", filePath: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := testutils.NewInspectableLogger()
			session := entitiesmocks.NewMockMATLABSessionClient(t)
			validator := pathvalidator.New()
			ctx := t.Context()

			// ispc is always queried first; the absoluteness check fails in Go
			// afterwards, so no isfile/isfolder round-trip happens.
			expectHostOS(session, logger, ctx, false)

			// Act
			_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, tt.filePath)

			// Assert
			require.ErrorIs(t, err, pathvalidator.ErrInvalidAbsolutePath)
		})
	}
}

func TestValidator_ValidateMATLABCodeFile_NotMATLABFile(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
	}{
		{name: "Non-MATLAB file", filePath: "/x/file.txt"},
		{name: "File without extension", filePath: "/x/noextension"},
		{name: "Live Script file", filePath: "/x/script.mlx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := testutils.NewInspectableLogger()
			session := entitiesmocks.NewMockMATLABSessionClient(t)
			validator := pathvalidator.New()
			ctx := t.Context()

			// Extension rejected in Go after ispc; no isfile query.
			expectHostOS(session, logger, ctx, false)

			// Act
			_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, tt.filePath)

			// Assert
			require.ErrorIs(t, err, pathvalidator.ErrUnsupportedFileExtension)
		})
	}
}

func TestValidator_ValidateMATLABCodeFile_ExtensionCaseSensitivity(t *testing.T) {
	t.Run("Unix host rejects uppercase extensions", func(t *testing.T) {
		tests := []struct {
			name     string
			filePath string
		}{
			{name: "Capital M", filePath: "/x/script.M"},
			{name: "Capital P", filePath: "/x/script.P"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				// Arrange
				logger := testutils.NewInspectableLogger()
				session := entitiesmocks.NewMockMATLABSessionClient(t)
				validator := pathvalidator.New()
				ctx := t.Context()

				// Unix filesystems are case-sensitive: .M / .P are not .m / .p.
				expectHostOS(session, logger, ctx, false)

				// Act
				_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, tt.filePath)

				// Assert
				require.ErrorIs(t, err, pathvalidator.ErrUnsupportedFileExtension)
			})
		}
	})

	t.Run("Windows host accepts uppercase extension", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		const testPath = `C:\x\script.M`

		// Windows filesystems are case-insensitive, so .M matches .m.
		expectHostOS(session, logger, ctx, true)
		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
			Return(boolResponse(true), nil).
			Once()

		// Act
		result, err := validator.ValidateMATLABCodeFile(ctx, logger, session, testPath)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, testPath, result)
	})
}

func TestValidator_ValidateMATLABCodeFile_ExtensionIsolation(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	// A dot in a parent directory must not be read as the file's extension: the
	// last component "c" has none, so this is rejected before any isfile query.
	expectHostOS(session, logger, ctx, false)

	// Act
	_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, "/a.b/c")

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrUnsupportedFileExtension)
}

func TestValidator_ValidateMATLABCodeFile_PathIsAFolder(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	// .m extension passes the Go gate; MATLAB reports it is a folder, not a file.
	const testPath = "/x/folder.m"

	expectHostOS(session, logger, ctx, false)
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
		Return(boolResponse(false), nil).
		Once()
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfolderRequest(testPath)).
		Return(boolResponse(true), nil).
		Once()

	// Act
	_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, testPath)

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrPathNotFile)
}

func TestValidator_ValidateMATLABCodeFile_ResourceNotFound(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	const testPath = "/x/test.m"

	// Neither a file nor a folder exists at the path.
	expectHostOS(session, logger, ctx, false)
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
		Return(boolResponse(false), nil).
		Once()
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfolderRequest(testPath)).
		Return(boolResponse(false), nil).
		Once()

	// Act
	_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, testPath)

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrResourceNotFound)
}

func TestValidator_ValidateMATLABCodeFile_QueryFailure(t *testing.T) {
	queryErr := errors.New("session unreachable")

	t.Run("ispc query fails", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), ispcRequest()).
			Return(entities.FEvalResponse{}, queryErr).
			Once()

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, "/x/test.m")

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrMATLABQueryFailed)
	})

	t.Run("isfile query fails", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		const testPath = "/x/test.m"

		expectHostOS(session, logger, ctx, false)
		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
			Return(entities.FEvalResponse{}, queryErr).
			Once()

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, testPath)

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrMATLABQueryFailed)
	})
}

func TestValidator_ValidateMATLABCodeFile_QueryAnswerFailures(t *testing.T) {
	t.Run("no output is reported as MATLAB not answering", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), ispcRequest()).
			Return(entities.FEvalResponse{}, nil).
			Once()

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, "/x/test.m")

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrMATLABNoAnswer)
	})

	t.Run("cancelled context is not reported as MATLAB not answering", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), ispcRequest()).
			Return(entities.FEvalResponse{}, context.Canceled).
			Once()

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, "/x/test.m")

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrPathCheckCancelled)
		assert.NotErrorIs(t, err, pathvalidator.ErrMATLABNoAnswer)
	})

	t.Run("non-logical answer is a query failure", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), ispcRequest()).
			Return(entities.FEvalResponse{Outputs: []any{"true"}}, nil).
			Once()

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, "/x/test.m")

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrMATLABQueryFailed)
	})
}

func TestValidator_ValidateMATLABCodeFile_NamesMATLABHostPlatform(t *testing.T) {
	t.Run("not absolute on Unix host", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		expectHostOS(session, logger, ctx, false)

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, "relative/test.m")

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrInvalidAbsolutePath)
		assert.Contains(t, err.Error(), "on the MATLAB host (Unix)")
	})

	t.Run("not absolute on Windows host", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		expectHostOS(session, logger, ctx, true)

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, `C:foo\test.m`)

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrInvalidAbsolutePath)
		assert.Contains(t, err.Error(), "on the MATLAB host (Windows)")
		assert.Contains(t, err.Error(), `"C:foo\test.m"`, "path should be shown as the user supplied it")
	})

	t.Run("resource not found on Unix host", func(t *testing.T) {
		// Arrange
		logger := testutils.NewInspectableLogger()
		session := entitiesmocks.NewMockMATLABSessionClient(t)
		validator := pathvalidator.New()
		ctx := t.Context()

		const testPath = "/x/missing.m"

		expectHostOS(session, logger, ctx, false)
		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
			Return(boolResponse(false), nil).
			Once()
		session.EXPECT().
			FEval(ctx, logger.AsMockArg(), isfolderRequest(testPath)).
			Return(boolResponse(false), nil).
			Once()

		// Act
		_, err := validator.ValidateMATLABCodeFile(ctx, logger, session, testPath)

		// Assert
		require.ErrorIs(t, err, pathvalidator.ErrResourceNotFound)
		assert.Contains(t, err.Error(), "resource not found on MATLAB host (Unix)")
	})
}

func TestValidator_ValidateMATLABCodeFile_WindowsAbsoluteness(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		accepted bool
	}{
		{name: "Drive-absolute backslash", filePath: `C:\work\test.m`, accepted: true},
		{name: "Drive-absolute forward slash", filePath: `C:/work/test.m`, accepted: true},
		{name: "UNC path", filePath: `\\server\share\test.m`, accepted: true},
		{name: "Drive-relative", filePath: `C:test.m`, accepted: false},
		{name: "Rooted driveless", filePath: `\test.m`, accepted: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := testutils.NewInspectableLogger()
			session := entitiesmocks.NewMockMATLABSessionClient(t)
			validator := pathvalidator.New()
			ctx := t.Context()

			expectHostOS(session, logger, ctx, true)
			if tt.accepted {
				session.EXPECT().
					FEval(ctx, logger.AsMockArg(), isfileRequest(tt.filePath)).
					Return(boolResponse(true), nil).
					Once()
			}

			// Act
			result, err := validator.ValidateMATLABCodeFile(ctx, logger, session, tt.filePath)

			// Assert
			if tt.accepted {
				require.NoError(t, err)
				assert.Equal(t, tt.filePath, result)
			} else {
				require.ErrorIs(t, err, pathvalidator.ErrInvalidAbsolutePath)
			}
		})
	}
}

func TestValidator_ValidateMATLABCodeFileWithHostOS_SkipsHostOSQuery(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	const testPath = `C:\work\test.m`

	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
		Return(boolResponse(true), nil).
		Once()

	// Act
	result, err := validator.ValidateMATLABCodeFileWithHostOS(ctx, logger, session, true, testPath)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, testPath, result)
}

func TestValidator_ValidateFolderPath_HappyPath(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	const testPath = "/home/user"

	expectHostOS(session, logger, ctx, false)
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfolderRequest(testPath)).
		Return(boolResponse(true), nil).
		Once()

	// Act
	result, err := validator.ValidateFolderPath(ctx, logger, session, testPath)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, testPath, result)
}

func TestValidator_ValidateFolderPath_FailsForRelativePath(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	// ispc is queried first; absoluteness fails in Go, so no isfolder round-trip.
	expectHostOS(session, logger, ctx, false)

	// Act
	_, err := validator.ValidateFolderPath(ctx, logger, session, "relative/folder")

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrInvalidAbsolutePath)
}

func TestValidator_ValidateFolderPath_PathIsAFile(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	const testPath = "/home/user/test.m"

	// Not a folder, but MATLAB reports a file exists there.
	expectHostOS(session, logger, ctx, false)
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfolderRequest(testPath)).
		Return(boolResponse(false), nil).
		Once()
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
		Return(boolResponse(true), nil).
		Once()

	// Act
	_, err := validator.ValidateFolderPath(ctx, logger, session, testPath)

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrPathNotFolder)
}

func TestValidator_ValidateFolderPath_ResourceNotFound(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()
	session := entitiesmocks.NewMockMATLABSessionClient(t)
	validator := pathvalidator.New()
	ctx := t.Context()

	const testPath = "/home/user/missing"

	// Neither a folder nor a file exists at the path.
	expectHostOS(session, logger, ctx, false)
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfolderRequest(testPath)).
		Return(boolResponse(false), nil).
		Once()
	session.EXPECT().
		FEval(ctx, logger.AsMockArg(), isfileRequest(testPath)).
		Return(boolResponse(false), nil).
		Once()

	// Act
	_, err := validator.ValidateFolderPath(ctx, logger, session, testPath)

	// Assert
	require.ErrorIs(t, err, pathvalidator.ErrResourceNotFound)
}
