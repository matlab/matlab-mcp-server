// Copyright 2025-2026 The MathWorks, Inc.

package pathvalidator

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/matlab/matlab-mcp-server/internal/entities"
)

var (
	ErrUnsupportedFileExtension = errors.New("file must be a MATLAB file")
	ErrPathNotFile              = errors.New("path is not a file")
	ErrPathNotFolder            = errors.New("path is not a folder")
	ErrResourceNotFound         = errors.New("resource not found")
	ErrInvalidAbsolutePath      = errors.New("not a valid absolute path")
	ErrMATLABQueryFailed        = errors.New("could not query MATLAB to validate path")
	ErrMATLABNoAnswer           = errors.New("MATLAB did not answer the path check; it may be busy running code")
	ErrPathCheckCancelled       = errors.New("path check was cancelled")
)

type matlabFunction string

const (
	matlabIspc     matlabFunction = "ispc"
	matlabIsfile   matlabFunction = "isfile"
	matlabIsfolder matlabFunction = "isfolder"
)

const (
	extM = ".m"
	extP = ".p"
)

type PathValidator struct{}

func New() *PathValidator {
	return &PathValidator{}
}

func (v *PathValidator) ValidateMATLABSourceFile(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, filePath string) (string, error) {
	hostIsWindows, err := v.matlabHostIsWindows(ctx, logger, session)
	if err != nil {
		return "", err
	}
	return v.validateMATLABFileOnHost(ctx, logger, session, hostIsWindows, filePath, extM)
}

func (v *PathValidator) ValidateMATLABCodeFile(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, filePath string) (string, error) {
	hostIsWindows, err := v.matlabHostIsWindows(ctx, logger, session)
	if err != nil {
		return "", err
	}
	return v.ValidateMATLABCodeFileWithHostOS(ctx, logger, session, hostIsWindows, filePath)
}

func (v *PathValidator) ValidateMATLABCodeFileWithHostOS(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, hostIsWindows bool, filePath string) (string, error) {
	return v.validateMATLABFileOnHost(ctx, logger, session, hostIsWindows, filePath, extM, extP)
}

func (v *PathValidator) validateMATLABFileOnHost(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, hostIsWindows bool, filePath string, allowedExts ...string) (string, error) {
	if !isAbsOnHost(filePath, hostIsWindows) {
		return "", fmt.Errorf("\"%s\" is %w on the MATLAB host (%s)", filePath, ErrInvalidAbsolutePath, hostOSName(hostIsWindows))
	}
	if !hasAllowedExtension(filePath, hostIsWindows, allowedExts) {
		return "", fmt.Errorf("%w (%s): %s", ErrUnsupportedFileExtension, strings.Join(allowedExts, ", "), filePath)
	}

	isFile, err := v.evaluateMATLABLogicalFunction(ctx, logger, session, matlabIsfile, filePath)
	if err != nil {
		return "", err
	}
	if !isFile {
		return "", v.classifyMissingFile(ctx, logger, session, hostIsWindows, filePath)
	}

	return filePath, nil
}

func (v *PathValidator) ValidateFolderPath(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, filePath string) (string, error) {
	hostIsWindows, err := v.matlabHostIsWindows(ctx, logger, session)
	if err != nil {
		return "", err
	}

	if !isAbsOnHost(filePath, hostIsWindows) {
		return "", fmt.Errorf("\"%s\" is %w on the MATLAB host (%s)", filePath, ErrInvalidAbsolutePath, hostOSName(hostIsWindows))
	}

	isFolder, err := v.evaluateMATLABLogicalFunction(ctx, logger, session, matlabIsfolder, filePath)
	if err != nil {
		return "", err
	}
	if !isFolder {
		return "", v.classifyMissingFolder(ctx, logger, session, hostIsWindows, filePath)
	}

	return filePath, nil
}

func (v *PathValidator) classifyMissingFile(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, hostIsWindows bool, filePath string) error {
	isFolder, err := v.evaluateMATLABLogicalFunction(ctx, logger, session, matlabIsfolder, filePath)
	if err != nil {
		return err
	}
	if isFolder {
		return fmt.Errorf("%w: %s", ErrPathNotFile, filePath)
	}
	return fmt.Errorf("%w on MATLAB host (%s): %s", ErrResourceNotFound, hostOSName(hostIsWindows), filePath)
}

func (v *PathValidator) classifyMissingFolder(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, hostIsWindows bool, filePath string) error {
	isFile, err := v.evaluateMATLABLogicalFunction(ctx, logger, session, matlabIsfile, filePath)
	if err != nil {
		return err
	}
	if isFile {
		return fmt.Errorf("%w: %s", ErrPathNotFolder, filePath)
	}
	return fmt.Errorf("%w on MATLAB host (%s): %s", ErrResourceNotFound, hostOSName(hostIsWindows), filePath)
}

func hostOSName(hostIsWindows bool) string {
	if hostIsWindows {
		return "Windows"
	}
	return "Unix"
}

func (v *PathValidator) HostIsWindows(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient) (bool, error) {
	return v.matlabHostIsWindows(ctx, logger, session)
}

func (v *PathValidator) matlabHostIsWindows(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient) (bool, error) {
	return v.evaluateMATLABLogicalFunction(ctx, logger, session, matlabIspc)
}

func (v *PathValidator) evaluateMATLABLogicalFunction(ctx context.Context, logger entities.Logger, session entities.MATLABSessionClient, function matlabFunction, args ...string) (bool, error) {
	if args == nil {
		args = []string{}
	}

	response, err := session.FEval(ctx, logger, entities.FEvalRequest{
		Function:   string(function),
		Arguments:  args,
		NumOutputs: 1,
	})
	if err != nil {
		if ctx.Err() != nil {
			return false, ErrPathCheckCancelled
		}
		logger.WithError(err).Warn(fmt.Sprintf("FEval of %s failed", function))
		return false, ErrMATLABQueryFailed
	}
	if len(response.Outputs) == 0 {
		return false, ErrMATLABNoAnswer
	}

	result, ok := response.Outputs[0].(bool)
	if !ok {
		logger.Warn(fmt.Sprintf("%s returned unexpected type %T", function, response.Outputs[0]))
		return false, ErrMATLABQueryFailed
	}
	return result, nil
}

func hasAllowedExtension(filePath string, hostIsWindows bool, allowedExts []string) bool {
	ext := extOnHost(filePath, hostIsWindows)
	for _, allowed := range allowedExts {
		if hostIsWindows {
			if strings.EqualFold(ext, allowed) {
				return true
			}
		} else if ext == allowed {
			return true
		}
	}
	return false
}

func extOnHost(p string, hostIsWindows bool) string {
	base := lastComponent(p, hostIsWindows)
	dot := strings.LastIndexByte(base, '.')
	if dot < 0 {
		return ""
	}
	return base[dot:]
}

func lastComponent(p string, hostIsWindows bool) string {
	for i := len(p) - 1; i >= 0; i-- {
		if isSeparator(p[i], hostIsWindows) {
			return p[i+1:]
		}
	}
	return p
}

func isAbsOnHost(p string, hostIsWindows bool) bool {
	if p == "" {
		return false
	}
	if !hostIsWindows {
		return p[0] == '/'
	}
	return isWindowsAbs(p)
}

func isWindowsAbs(p string) bool {
	if len(p) >= 2 && isSlash(p[0]) && isSlash(p[1]) {
		return true
	}
	if len(p) >= 3 && isDriveLetter(p[0]) && p[1] == ':' && isSlash(p[2]) {
		return true
	}
	return false
}

func isSeparator(c byte, hostIsWindows bool) bool {
	return c == '/' || (hostIsWindows && c == '\\')
}

func isSlash(c byte) bool {
	return c == '/' || c == '\\'
}

func isDriveLetter(c byte) bool {
	return ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z')
}
