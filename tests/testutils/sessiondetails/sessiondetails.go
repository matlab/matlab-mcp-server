// Copyright 2026 The MathWorks, Inc.

package sessiondetails

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"runtime"
	"strconv"
)

func MarshalJSON(port string, certificatePath, apiKey string, pid int) (string, error) {
	return MarshalJSONWithFields(port, certificatePath, apiKey, pid, nil)
}

func MarshalJSONWithFields(port string, certificatePath, apiKey string, pid int, fields map[string]any) (string, error) {
	portValue, err := strconv.Atoi(port)
	if err != nil {
		return "", fmt.Errorf("invalid port %q: %w", port, err)
	}

	details := map[string]any{
		"port":        portValue,
		"certificate": certificatePath,
		"apiKey":      apiKey,
		"pid":         pid,
	}
	maps.Copy(details, fields)
	data, err := json.Marshal(details)
	if err != nil {
		return "", fmt.Errorf("failed to marshal session details: %w", err)
	}
	return string(data), nil
}

func ResolveAppDataDir(homeDir string) string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(homeDir, "AppData", "Roaming", "MathWorks", "MATLAB MCP Server")
	case "darwin":
		return filepath.Join(homeDir, "Library", "Application Support", "MathWorks", "MATLAB MCP Server")
	default:
		return filepath.Join(homeDir, ".MathWorks", "MATLABMCPServer")
	}
}

func ResolveSandboxDir(homeDir string) string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(homeDir, "AppData", "Roaming", "MathWorks", "MATLAB Sandbox")
	case "darwin":
		return filepath.Join(homeDir, "Library", "Application Support", "MathWorks", "MATLAB Sandbox")
	default:
		return filepath.Join(homeDir, ".MathWorks", "MATLABSandbox")
	}
}

func ResolveSessionDir(homeDir string) string {
	return filepath.Join(ResolveAppDataDir(homeDir), "v1")
}

func ResolveSandboxSessionDir(homeDir string) string {
	return filepath.Join(ResolveSandboxDir(homeDir), "v1")
}

func ResolveSessionDetailsPath(homeDir string) string {
	return filepath.Join(ResolveSessionDir(homeDir), "sessionDetails.json")
}
