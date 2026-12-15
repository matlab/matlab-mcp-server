// Copyright 2026 The MathWorks, Inc.

package userpathartefacts

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabservices/services/localmatlabsession/directory/matlabfiles"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

//go:embed assets/installMCPFunctions.m
var installerTemplate string

//go:embed assets/attach_lifetime.m
var lifetimeTemplate string

const folderPrefix = "matlab-mcp-"

const discardTimeout = 10 * time.Second

const discardWarning = "Failed to remove the mcpEval folder of a failed install; it may remain until MATLAB exits"

var ErrUserpathEmpty = errors.New("MATLAB userpath is empty")

var ErrFolderNotCreated = errors.New("failed to create mcpEval folder in MATLAB userpath")

var ErrUnexpectedFolder = errors.New("unexpected folder reported by MATLAB userpath install")

var ErrNotMCPEvalFolder = errors.New("not an mcpEval userpath folder")

type Installer struct{}

func New() *Installer {
	return &Installer{}
}

func (i *Installer) Install(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient) (_ string, err error) {
	sessionUUID := uuid.NewString()
	logger = logger.With("session_uuid", sessionUUID)
	underscored := strings.ReplaceAll(sessionUUID, "-", "_")
	installerName := "installMCPFunctions_" + underscored
	lifetimeName := "attachLifetime_" + underscored

	logger.Debug("Streaming mcpEval into MATLAB userpath")

	up, err := stringOutput(ctx, logger, client, "userpath")
	if err != nil {
		return "", err
	}
	isWindows, err := boolOutput(ctx, logger, client, "ispc")
	if err != nil {
		return "", err
	}
	pathSep, fileSep := ":", "/"
	if isWindows {
		pathSep, fileSep = ";", `\`
	}
	first := strings.SplitN(up, pathSep, 2)[0]
	if first == "" {
		return "", ErrUserpathEmpty
	}

	folder := first + fileSep + folderPrefix + sessionUUID
	defer func() {
		if err != nil {
			i.discard(ctx, logger, client, lifetimeName, folder)
		}
	}()

	created, err := boolOutput(ctx, logger, client, "mkdir", folder)
	if err != nil {
		return "", err
	}
	if !created {
		return "", fmt.Errorf("%w: %s", ErrFolderNotCreated, folder)
	}

	installerPath := folder + fileSep + installerName + ".m"
	installer := strings.ReplaceAll(installerTemplate, "INSTALLER_FUNCTION", installerName)
	// writelines requires R2022a. Only for use with attached sessions.
	if _, err = callFEval(ctx, logger, client, "writelines", 0, strings.TrimSuffix(installer, "\n"), installerPath, "WriteMode", "overwrite"); err != nil {
		return "", err
	}

	if _, err = callFEval(ctx, logger, client, "addpath", 0, folder); err != nil {
		return "", err
	}

	lifetime := strings.ReplaceAll(lifetimeTemplate, "LIFETIME_FUNCTION", lifetimeName)
	attachFiles := matlabfiles.New().GetAll()
	installArgs := []string{folder}
	for _, fileName := range slices.Sorted(maps.Keys(attachFiles)) {
		installArgs = append(installArgs, "+matlab_mcp/"+fileName, string(attachFiles[fileName]))
	}
	installArgs = append(installArgs, lifetimeName+".m", lifetime)

	reply, err := stringOutput(ctx, logger, client, installerName, installArgs...)
	if err != nil {
		return "", fmt.Errorf("failed to install mcpEval into MATLAB userpath: %w", err)
	}
	if reply != folder {
		return "", fmt.Errorf("%w: %q", ErrUnexpectedFolder, reply)
	}

	if _, err = callFEval(ctx, logger, client, lifetimeName, 0, "acquire", folder, "dir"); err != nil {
		return "", err
	}

	return folder, nil
}

func (i *Installer) Release(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient, folder string) error {
	logger = logger.With("folder", folder)
	logger.Debug("Releasing mcpEval userpath folder")

	lifetimeName, err := lifetimeNameFor(folder)
	if err != nil {
		return err
	}
	if _, err := callFEval(ctx, logger, client, lifetimeName, 0, "release", folder); err != nil {
		return fmt.Errorf("failed to release mcpEval userpath folder %s: %w", folder, err)
	}

	return nil
}

func (i *Installer) ArtefactsExist(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient) (bool, error) {
	path, err := stringOutput(ctx, logger, client, "which", "matlab_mcp.mcpEval")
	if err != nil {
		return false, fmt.Errorf("failed to check for an existing mcpEval: %w", err)
	}

	return path != "", nil
}

// discard removes folder after a failed install. Every step runs and its error is ignored,
// because each can fail for a reason that does not matter here (for example, release fails
// when acquire never ran). The context is detached from the attach's cancellation so the
// cleanup still runs, but bounded so it cannot hang the attach.
func (i *Installer) discard(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient, lifetimeName, folder string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), discardTimeout)
	defer cancel()

	_, _ = callFEval(ctx, logger, client, lifetimeName, 0, "release", folder)
	_, _ = callFEval(ctx, logger, client, "rmpath", 0, folder)
	_, _ = callFEval(ctx, logger, client, "rmdir", 0, folder, "s")

	exists, err := boolOutput(ctx, logger, client, "isfolder", folder)
	if err != nil {
		logger.WithError(err).Warn(discardWarning)
		return
	}
	if exists {
		logger.Warn(discardWarning)
	}
}

// lifetimeNameFor returns the name of the lifetime function that Install created for folder.
// Install derives both names from the same UUID, so the folder name identifies the function.
func lifetimeNameFor(folder string) (string, error) {
	index := strings.LastIndex(folder, folderPrefix)
	if index < 0 {
		return "", fmt.Errorf("%w: %s", ErrNotMCPEvalFolder, folder)
	}
	sessionUUID := folder[index+len(folderPrefix):]
	if _, err := uuid.Parse(sessionUUID); err != nil {
		return "", fmt.Errorf("%w: %s", ErrNotMCPEvalFolder, folder)
	}

	return "attachLifetime_" + strings.ReplaceAll(sessionUUID, "-", "_"), nil
}

func callFEval(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient, function string, numOutputs int, args ...string) ([]any, error) {
	response, err := client.FEval(ctx, logger, entities.FEvalRequest{
		Function:   function,
		Arguments:  args,
		NumOutputs: numOutputs,
	})
	if err != nil {
		return nil, fmt.Errorf("MATLAB %s failed: %w", function, err)
	}

	return response.Outputs, nil
}

func stringOutput(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient, function string, args ...string) (string, error) {
	outputs, err := callFEval(ctx, logger, client, function, 1, args...)
	if err != nil {
		return "", err
	}
	if len(outputs) == 0 {
		return "", fmt.Errorf("MATLAB %s returned no output", function)
	}
	value, ok := outputs[0].(string)
	if !ok {
		return "", fmt.Errorf("MATLAB %s returned %T, expected a string", function, outputs[0])
	}

	return value, nil
}

func boolOutput(ctx context.Context, logger entities.Logger, client entities.MATLABSessionClient, function string, args ...string) (bool, error) {
	outputs, err := callFEval(ctx, logger, client, function, 1, args...)
	if err != nil {
		return false, err
	}
	if len(outputs) == 0 {
		return false, fmt.Errorf("MATLAB %s returned no output", function)
	}
	value, ok := outputs[0].(bool)
	if !ok {
		return false, fmt.Errorf("MATLAB %s returned %T, expected a bool", function, outputs[0])
	}

	return value, nil
}
