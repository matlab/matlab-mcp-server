// Copyright 2025-2026 The MathWorks, Inc.

package runmatlabfile

import (
	"context"
	"fmt"
	"regexp"

	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/usecases/utils/pathextractor"
)

// matlabIdentifierPattern matches a valid MATLAB file name: it must start with a
// letter and contain only letters, digits, and underscores.
var matlabIdentifierPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

type Args struct {
	ScriptPath    string
	CaptureOutput bool
}

type PathValidator interface {
	ValidateMATLABCodeFileWithHostOS(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, hostIsWindows bool, filePath string) (string, error)
	HostIsWindows(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient) (bool, error)
}

type Usecase struct {
	pathValidator PathValidator
}

func New(
	pathValidator PathValidator,
) *Usecase {
	return &Usecase{
		pathValidator: pathValidator,
	}
}

func (u *Usecase) Execute(ctx context.Context, sessionLogger entities.Logger, client entities.MATLABSessionClient, request Args) (entities.EvalResponse, error) {
	sessionLogger.Debug("Entering RunMATLABFile Usecase")
	defer sessionLogger.Debug("Exiting RunMATLABFile Usecase")

	hostIsWindows, err := u.pathValidator.HostIsWindows(ctx, sessionLogger, client)
	if err != nil {
		return entities.EvalResponse{}, fmt.Errorf("path validation failed: %w", err)
	}

	validatedPath, err := u.pathValidator.ValidateMATLABCodeFileWithHostOS(ctx, sessionLogger, client, hostIsWindows, request.ScriptPath)
	if err != nil {
		return entities.EvalResponse{}, fmt.Errorf("path validation failed: %w", err)
	}

	scriptDir, scriptName := pathextractor.ExtractPathComponents(validatedPath, hostIsWindows)

	if !matlabIdentifierPattern.MatchString(scriptName) {
		return entities.EvalResponse{}, fmt.Errorf("invalid MATLAB file name in \"%s\": a MATLAB script file name must start with a letter and contain only letters, digits, and underscores", request.ScriptPath)
	}

	_, err = client.FEval(ctx, sessionLogger, entities.FEvalRequest{
		Function:   "cd",
		Arguments:  []string{scriptDir},
		NumOutputs: 0,
	})
	if err != nil {
		return entities.EvalResponse{}, err
	}

	runCodeRequest := entities.EvalRequest{
		Code: scriptName,
	}

	if request.CaptureOutput {
		return client.EvalWithCapture(ctx, sessionLogger, runCodeRequest)
	}
	return client.Eval(ctx, sessionLogger, runCodeRequest)
}
