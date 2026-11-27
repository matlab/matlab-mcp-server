// Copyright 2026 The MathWorks, Inc.

package appdatadir

import (
	"fmt"
	"path/filepath"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/application/config"
	"github.com/matlab/matlab-mcp-server/internal/messages"
)

const (
	appDataDirNameLinux   = "MATLABMCPServer"
	appDataDirNameDarwin  = "MATLAB MCP Server"
	appDataDirNameWindows = "MATLAB MCP Server"

	sandboxDirNameLinux   = "MATLABSandbox"
	sandboxDirNameDarwin  = "MATLAB Sandbox"
	sandboxDirNameWindows = "MATLAB Sandbox"
)

type OSLayer interface {
	UserHomeDir() (string, error)
	Getenv(key string) string
	GOOS() string
}

type ConfigFactory interface {
	Config() (config.Config, messages.Error)
}

type Getter struct {
	osLayer       OSLayer
	configFactory ConfigFactory
}

func New(osLayer OSLayer, configFactory ConfigFactory) *Getter {
	return &Getter{
		osLayer:       osLayer,
		configFactory: configFactory,
	}
}

func (g *Getter) AppDataDir() (string, error) {
	return g.resolveDir(appDataDirNameLinux, appDataDirNameDarwin, appDataDirNameWindows)
}

func (g *Getter) SessionDataDir(version int) (string, error) {
	appDataDir, err := g.AppDataDir()
	if err != nil {
		return "", err
	}
	return sessionFolder(appDataDir, version), nil
}

// SandboxDataDir returns the sandbox session folder for the given version. The
// MW_MCP_SERVER_MATLAB_SANDBOX_SESSION_DIRECTORY override names that folder and is returned
// as given, so the version does not apply to it.
func (g *Getter) SandboxDataDir(version int) (string, error) {
	cfg, messagesErr := g.configFactory.Config()
	if messagesErr != nil {
		return "", messagesErr
	}

	if override := cfg.MATLABSandboxSessionDirectory(); override != "" {
		if !filepath.IsAbs(override) {
			return "", fmt.Errorf("sandbox session directory must be an absolute path: %s", override)
		}
		return override, nil
	}

	sandboxDir, err := g.resolveDir(sandboxDirNameLinux, sandboxDirNameDarwin, sandboxDirNameWindows)
	if err != nil {
		return "", err
	}
	return sessionFolder(sandboxDir, version), nil
}

func sessionFolder(base string, version int) string {
	return filepath.Join(base, fmt.Sprintf("v%d", version))
}

func (g *Getter) resolveDir(linuxName, darwinName, windowsName string) (string, error) {
	goos := g.osLayer.GOOS()

	switch goos {
	case "linux":
		home, err := g.osLayer.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		return filepath.Join(home, ".MathWorks", linuxName), nil
	case "darwin":
		home, err := g.osLayer.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		return filepath.Join(home, "Library", "Application Support", "MathWorks", darwinName), nil
	case "windows":
		appData := g.osLayer.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA environment variable is not set")
		}
		return filepath.Join(appData, "MathWorks", windowsName), nil
	default:
		return "", fmt.Errorf("unsupported operating system: %s", goos)
	}
}
