// Copyright 2026 The MathWorks, Inc.

package npm_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/tests/testutils/mcpserver"
	"github.com/matlab/matlab-mcp-server/tests/testutils/npmpackage"
	"github.com/stretchr/testify/suite"
)

const repositoryRoot = "../../.."

type NPMPackageContentsTestSuite struct {
	suite.Suite

	pkg *npmpackage.Package
}

func (s *NPMPackageContentsTestSuite) SetupSuite() {
	_, err := exec.LookPath("node")
	s.Require().NoError(err, "node must be on PATH to run the npm wrapper")

	s.pkg = npmpackage.Open(s.T())
}

func TestNPMPackageContentsTestSuite(t *testing.T) {
	suite.Run(t, new(NPMPackageContentsTestSuite))
}

func (s *NPMPackageContentsTestSuite) TestContents_HoldsExactlyTheReleaseFiles() {
	// Arrange
	expected := []string{
		"index.js",
		"package.json",
		"README.md",
		"LICENSE.md",
		"bin/matlab-mcp-server-linux-x64",
		"bin/matlab-mcp-server-macos-arm64",
		"bin/matlab-mcp-server-macos-x64",
		"bin/matlab-mcp-server-windows-x64.exe",
	}
	licenses, err := fs.Glob(os.DirFS(repositoryRoot), "licenses/*/*")
	s.Require().NoError(err)
	s.Require().NotEmpty(licenses)
	expected = append(expected, licenses...)

	// Act
	var names []string
	for name := range s.pkg.TarballModes() {
		names = append(names, name)
	}

	// Assert
	s.ElementsMatch(expected, names)
}

func (s *NPMPackageContentsTestSuite) TestContents_EveryBinTargetIsInTarball() {
	// Arrange
	modes := s.pkg.TarballModes()

	// Act
	manifest, err := s.pkg.Manifest()

	// Assert
	s.Require().NoError(err)
	s.Require().NotEmpty(manifest.Bin)
	for command, target := range manifest.Bin {
		_, ok := modes[path.Clean(target)]
		s.True(ok, "bin %q points at %s, which is not in the tarball", command, target)
	}
}

func (s *NPMPackageContentsTestSuite) TestContents_MatchFilesField() {
	// Arrange
	manifest, err := s.pkg.Manifest()
	s.Require().NoError(err)
	s.Require().NotEmpty(manifest.Files)

	// Act
	matched := map[string]bool{}
	var unlisted []string
	for name := range s.pkg.TarballModes() {
		// npm always packs package.json, so files never lists it.
		if name == "package.json" {
			continue
		}
		i := slices.IndexFunc(manifest.Files, func(pattern string) bool {
			return name == pattern || (strings.HasSuffix(pattern, "/") && strings.HasPrefix(name, pattern))
		})
		if i < 0 {
			unlisted = append(unlisted, name)
			continue
		}
		matched[manifest.Files[i]] = true
	}

	// Assert
	s.Empty(unlisted, "tarball entries that files does not list")
	for _, pattern := range manifest.Files {
		s.True(matched[pattern], "files lists %s, which matches nothing in the tarball", pattern)
	}
}

func (s *NPMPackageContentsTestSuite) TestPermissions_UnixExecutablesKeepExecuteBit() {
	// Arrange
	executables := []string{
		"index.js",
		"bin/matlab-mcp-server-linux-x64",
		"bin/matlab-mcp-server-macos-arm64",
		"bin/matlab-mcp-server-macos-x64",
	}
	expectedExecuteBits := fs.FileMode(0o111)

	// Act
	modes := s.pkg.TarballModes()

	// Assert
	for _, name := range executables {
		mode, ok := modes[name]
		s.Require().True(ok, "%s missing from tarball", name)
		s.Equal(expectedExecuteBits, mode&expectedExecuteBits, "%s should be executable for all users in the tarball", name)
	}
}

func (s *NPMPackageContentsTestSuite) TestVersion_MatchesBinary() {
	// Arrange
	binaryVersion, err := mcpserver.ParseVersion(mcpserver.Run(s.T(), s.pkg.BinaryPath(), []string{"--version"}, nil))
	s.Require().NoError(err)
	s.Require().NotEqual("(devel)", binaryVersion,
		"binary reports (devel), so it was not built correctly")

	// Act
	packageVersion, err := s.pkg.Version()

	// Assert
	s.Require().NoError(err)
	s.Equal("v"+packageVersion, binaryVersion,
		"package version should be the binary version without its v prefix")
}

func (s *NPMPackageContentsTestSuite) TestWrapper_PassesStdoutThroughFromBinary() {
	// Arrange
	ctx := s.T().Context()
	direct := mcpserver.Run(s.T(), s.pkg.BinaryPath(), []string{"--version"}, nil)

	// Act
	output, err := s.pkg.WrapperCommand(ctx, "--version").Output()

	// Assert
	s.Require().NoError(err)
	s.Equal(direct, string(output))
}

func (s *NPMPackageContentsTestSuite) TestInstall_LinkedCommandRunsBinary() {
	// Arrange
	ctx := s.T().Context()
	prefix := s.T().TempDir()
	direct := mcpserver.Run(s.T(), s.pkg.BinaryPath(), []string{"--version"}, nil)
	s.installPackage(prefix)

	linkedCommand := filepath.Join(prefix, "node_modules", ".bin", "matlab-mcp-server")
	if runtime.GOOS == "windows" {
		linkedCommand += ".cmd"
	}

	// Act
	output, err := exec.CommandContext(ctx, linkedCommand, "--version").Output() //nolint:gosec // Trusted test path

	// Assert
	s.Require().NoError(err)
	s.Equal(direct, string(output))
}

func (s *NPMPackageContentsTestSuite) TestInstall_UnderNpxMissingBinaryNamesCacheFolder() {
	// Arrange
	ctx := s.T().Context()
	// Node reports the wrapper's real path, which differs from t.TempDir() on
	// macOS (/var is a symlink) and on Windows (short 8.3 names).
	tempDir, err := filepath.EvalSymlinks(s.T().TempDir())
	s.Require().NoError(err)
	expectedNpxKey := "0123456789abcdef"
	// The outer _npx folder must not be mistaken for the npx cache.
	expectedNpxFolder := filepath.Join(tempDir, "_npx", "npm-cache", "_npx", expectedNpxKey)
	s.installPackage(expectedNpxFolder)

	installedBinary := filepath.Join(expectedNpxFolder, "node_modules", "@mathworks", "matlab-mcp-server", "bin", filepath.Base(s.pkg.BinaryPath()))
	s.Require().NoError(os.Remove(installedBinary))

	linkedCommand := filepath.Join(expectedNpxFolder, "node_modules", ".bin", "matlab-mcp-server")
	if runtime.GOOS == "windows" {
		linkedCommand += ".cmd"
	}

	// Act
	output, err := exec.CommandContext(ctx, linkedCommand, "--version").CombinedOutput() //nolint:gosec // Trusted test path

	// Assert
	var exitErr *exec.ExitError
	s.Require().ErrorAs(err, &exitErr, "wrapper should fail without its binary, got %v", err)
	s.Contains(string(output), `run "npm cache npx rm `+expectedNpxKey+`"`)
	s.Contains(string(output), "delete "+expectedNpxFolder+" yourself")
}

func (s *NPMPackageContentsTestSuite) installPackage(prefix string) {
	_, err := exec.LookPath("npm")
	s.Require().NoError(err, "npm must be on PATH to install the package")

	// The machine's npm config, such as bin-links=false, must not change the result.
	// npm refuses to load one file as both the user and the global config.
	configDir := s.T().TempDir()
	userConfig := filepath.Join(configDir, "user-npmrc")
	globalConfig := filepath.Join(configDir, "global-npmrc")
	cache := filepath.Join(configDir, "cache")
	s.Require().NoError(os.WriteFile(userConfig, nil, 0o600))
	s.Require().NoError(os.WriteFile(globalConfig, nil, 0o600))

	// --ignore-scripts matches a common corporate npm setting.
	install := exec.CommandContext(s.T().Context(), "npm", "install", //nolint:gosec // Trusted test paths
		"--offline", "--no-audit", "--no-fund", "--ignore-scripts",
		"--userconfig", userConfig, "--globalconfig", globalConfig, "--cache", cache,
		"--prefix", prefix,
		s.pkg.TarballPath(),
	)
	output, err := install.CombinedOutput()
	s.Require().NoError(err, "npm install failed: %s", output)
}

func (s *NPMPackageContentsTestSuite) TestWrapper_NamesEveryPackagedBinary() {
	// Arrange
	var expectedBinaries []string
	for name := range s.pkg.TarballModes() {
		if binary, ok := strings.CutPrefix(name, "bin/"); ok {
			expectedBinaries = append(expectedBinaries, binary)
		}
	}
	wrapper, err := os.ReadFile(filepath.Join(s.pkg.Dir(), "index.js"))
	s.Require().NoError(err)
	binaryName := regexp.MustCompile(`matlab-mcp-server-[a-z0-9]+-[a-z0-9]+(\.exe)?`)

	// Act
	named := binaryName.FindAllString(string(wrapper), -1)

	// Assert
	s.ElementsMatch(expectedBinaries, named)
}
