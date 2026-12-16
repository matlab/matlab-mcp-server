// Copyright 2026 The MathWorks, Inc.

package binaryversion

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime/debug"
)

var (
	ErrWrongPlatform   = errors.New("binary is built for the wrong platform")
	ErrNoModuleVersion = errors.New("binary has no module version")
	ErrVersionMismatch = errors.New("binaries report different versions")
)

type OSLayer interface {
	ReadBuildInfoFile(path string) (*debug.BuildInfo, error)
}

type binary struct {
	name   string
	goos   string
	goarch string
}

func releaseBinaries() []binary {
	return []binary{
		{name: "matlab-mcp-server-linux-x64", goos: "linux", goarch: "amd64"},
		{name: "matlab-mcp-server-macos-arm64", goos: "darwin", goarch: "arm64"},
		{name: "matlab-mcp-server-macos-x64", goos: "darwin", goarch: "amd64"},
		{name: "matlab-mcp-server-windows-x64.exe", goos: "windows", goarch: "amd64"},
	}
}

type BinaryVersion struct {
	osLayer OSLayer
}

func New(
	osLayer OSLayer,
) *BinaryVersion {
	return &BinaryVersion{
		osLayer: osLayer,
	}
}

func (b *BinaryVersion) Names() []string {
	binaries := releaseBinaries()
	names := make([]string, len(binaries))
	for i, bin := range binaries {
		names[i] = bin.name
	}
	return names
}

func (b *BinaryVersion) Version(binDir string) (string, error) {
	binaries := releaseBinaries()
	var version string

	for i, bin := range binaries {
		info, err := b.osLayer.ReadBuildInfoFile(filepath.Join(binDir, bin.name))
		if err != nil {
			return "", fmt.Errorf("failed to read build information from %s: %w", bin.name, err)
		}

		goos, goarch := setting(info, "GOOS"), setting(info, "GOARCH")
		if goos != bin.goos || goarch != bin.goarch {
			return "", fmt.Errorf("%w: %s is built for %s/%s, expected %s/%s", ErrWrongPlatform, bin.name, goos, goarch, bin.goos, bin.goarch)
		}

		if info.Main.Version == "" {
			return "", fmt.Errorf("%w: %s", ErrNoModuleVersion, bin.name)
		}

		if i == 0 {
			version = info.Main.Version
		} else if info.Main.Version != version {
			return "", fmt.Errorf("%w: %s reports %q, but %s reports %q", ErrVersionMismatch, bin.name, info.Main.Version, binaries[0].name, version)
		}
	}

	return version, nil
}

func setting(info *debug.BuildInfo, key string) string {
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}
