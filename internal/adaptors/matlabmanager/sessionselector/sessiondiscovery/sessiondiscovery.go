// Copyright 2026 The MathWorks, Inc.

package sessiondiscovery

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/embeddedconnector"
	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
)

var ErrInvalidSessionDetails = errors.New("invalid session details")

// ErrUnsupportedVersion is returned for a session file whose schema version this server
// does not understand. Such files are skipped with a warning.
var ErrUnsupportedVersion = errors.New("unsupported session file version")

// ErrInsecureSessionFile is returned when a session file, its folder, its certificate or the
// certificate's folder has permissions that let someone other than the current user read the
// credentials or substitute them. The wrapping error names the path and the problem.
var ErrInsecureSessionFile = errors.New("insecure session permissions")

// supportedSessionFileVersion is the session file version this server reads. Session folders
// are named after it.
const supportedSessionFileVersion = 1

// isAllowedHost reports whether host is one of the loopback names in MATLAB's self-signed
// certificate. "::1" is not in the certificate, so it is not allowed.
func isAllowedHost(host string) bool {
	switch host {
	case "localhost", "127.0.0.1":
		return true
	default:
		return false
	}
}

type AppDataDirGetter interface {
	SessionDataDir(version int) (string, error)
}

// SandboxDataDirGetter returns the sandbox session folder for a version. An override is the
// session folder itself.
type SandboxDataDirGetter interface {
	SandboxDataDir(version int) (string, error)
}

type OSLayer interface {
	ReadFile(filePath string) ([]byte, error)
	Stat(filePath string) (osfacade.FileInfo, error)
}

type FilepathLayer interface {
	Glob(pattern string) ([]string, error)
}

type PermissionsChecker interface {
	IsUserOnly(path string, isDir bool) (bool, error)
	IsNotWritableByOthers(path string, isDir bool) (bool, error)
	IsOwnedByTrustedUser(path string) (bool, error)
}

// sessionFileVersion holds only the version, so it can be read before the rest of the file is
// validated. The version is a pointer so that an absent field can be told apart from 0.
type sessionFileVersion struct {
	Version *int `json:"version"`
}

type sessionDetailsJSON struct {
	Port        json.Number `json:"port"`
	Certificate string      `json:"certificate"`
	APIKey      string      `json:"apiKey"`
	PID         json.Number `json:"pid"`

	InstanceID   string             `json:"instanceID"`
	ModifiedTime time.Time          `json:"modifiedTime"`
	SessionType  string             `json:"sessionType"`
	Host         string             `json:"host"`
	BasePath     string             `json:"basePath"`
	DirMappings  []directoryMapping `json:"directoryMappings"`
	NetworkAllow []string           `json:"networkAllowList"`
	FilePath     string             `json:"filePath"`

	ConnectionType string `json:"connectionType"`
}

type directoryMapping struct {
	HostPath    string `json:"hostPath"`
	SandboxPath string `json:"sandboxPath"`
	Mode        string `json:"mode"`
}

type SessionDiscoverer struct {
	appDataDirGetter     AppDataDirGetter
	sandboxDataDirGetter SandboxDataDirGetter
	osLayer              OSLayer
	filepathLayer        FilepathLayer
	watcherFactory       FileWatcherFactory
	permissionsChecker   PermissionsChecker
}

func New(appDataDirGetter AppDataDirGetter, sandboxDataDirGetter SandboxDataDirGetter, osLayer OSLayer, filepathLayer FilepathLayer, watcherFactory FileWatcherFactory, permissionsChecker PermissionsChecker) *SessionDiscoverer {
	return &SessionDiscoverer{
		appDataDirGetter:     appDataDirGetter,
		sandboxDataDirGetter: sandboxDataDirGetter,
		osLayer:              osLayer,
		filepathLayer:        filepathLayer,
		watcherFactory:       watcherFactory,
		permissionsChecker:   permissionsChecker,
	}
}

func (d *SessionDiscoverer) FromSessionDetails(logger entities.Logger, sessionDetails []byte) (DiscoveredSession, error) {
	sd, err := d.parseSessionDetails(logger, sessionDetails)
	if err != nil {
		return DiscoveredSession{}, err
	}
	if sd.ModifiedTime.IsZero() {
		sd.ModifiedTime = time.Now().UTC()
	}
	return DiscoveredSession{
		Details: sd,
		Watcher: d.createWatcher(logger, sd),
	}, nil
}

func (d *SessionDiscoverer) parseSessionDetails(logger entities.Logger, sessionDetails []byte) (SessionDetails, error) {
	var zeroValue SessionDetails

	// The version is checked before anything else, so a file this server does not understand
	// is rejected without validating its other fields or reading its certificate. Files
	// without a version are version 1. Versions this server does not understand are skipped.
	var versionOnly sessionFileVersion
	if err := json.Unmarshal(sessionDetails, &versionOnly); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field == "version" {
			logger.Debug("Invalid session file version")
			return zeroValue, invalidField("version")
		}
		return zeroValue, err
	}
	version := supportedSessionFileVersion
	if versionOnly.Version != nil && *versionOnly.Version != 0 {
		version = *versionOnly.Version
	}
	if version != supportedSessionFileVersion {
		logger.With("version", version).Debug("Unsupported session file version")
		return zeroValue, ErrUnsupportedVersion
	}

	var details sessionDetailsJSON
	if err := json.Unmarshal(sessionDetails, &details); err != nil {
		return zeroValue, err
	}

	port := details.Port.String()
	portAsInt, err := strconv.Atoi(port)
	if err != nil {
		logger.Debug("Failed to parse port as int")
		return zeroValue, invalidField("port")
	}

	if portAsInt < 1 || portAsInt > 65535 {
		logger.Debug("Port is out of range")
		return zeroValue, invalidField("port")
	}

	if details.APIKey == "" {
		logger.Debug("Invalid empty API Key")
		return zeroValue, invalidField("apiKey")
	}

	// Host defaults to "localhost" and must be a loopback name that MATLAB's certificate
	// covers. The certificate checks do not pin the connection to one MATLAB, so a remote
	// host could receive the API key and the code. This runs before the certificate is read.
	host := details.Host
	if host == "" {
		host = "localhost"
	}
	if !isAllowedHost(host) {
		logger.Debug("Host is not a loopback address")
		return zeroValue, invalidField("host")
	}

	// Certificate is required: all connections use HTTPS. The JSON value is a file path.
	if details.Certificate == "" {
		logger.Debug("Missing certificate path")
		return zeroValue, invalidField("certificate")
	}
	// The certificate is the trust anchor for the connection that carries the API key. Reading
	// it discloses nothing, so the check is that no one else can substitute it: neither the
	// file nor its folder may be writable by anyone else, and both must be owned by a trusted
	// user, since an owner can change permissions at any time. This runs before the read.
	certificateFileOK, err := d.permissionsChecker.IsNotWritableByOthers(details.Certificate, false)
	if err != nil {
		return zeroValue, err
	}
	if !certificateFileOK {
		return zeroValue, fmt.Errorf("%w: certificate %s is writable by other users", ErrInsecureSessionFile, details.Certificate)
	}
	certificateFolder := filepath.Dir(details.Certificate)
	certificateFolderOK, err := d.permissionsChecker.IsNotWritableByOthers(certificateFolder, true)
	if err != nil {
		return zeroValue, err
	}
	if !certificateFolderOK {
		return zeroValue, fmt.Errorf("%w: certificate folder %s is writable by other users", ErrInsecureSessionFile, certificateFolder)
	}
	certificateFileOwned, err := d.permissionsChecker.IsOwnedByTrustedUser(details.Certificate)
	if err != nil {
		return zeroValue, err
	}
	if !certificateFileOwned {
		return zeroValue, fmt.Errorf("%w: certificate %s is not owned by a trusted user", ErrInsecureSessionFile, details.Certificate)
	}
	certificateFolderOwned, err := d.permissionsChecker.IsOwnedByTrustedUser(certificateFolder)
	if err != nil {
		return zeroValue, err
	}
	if !certificateFolderOwned {
		return zeroValue, fmt.Errorf("%w: certificate folder %s is not owned by a trusted user", ErrInsecureSessionFile, certificateFolder)
	}

	certificatePEM, err := d.osLayer.ReadFile(details.Certificate)
	if err != nil {
		return zeroValue, err
	}
	if len(certificatePEM) == 0 {
		logger.Debug("Invalid empty certificate PEM")
		return zeroValue, invalidField("certificate")
	}

	instanceID := details.InstanceID
	if instanceID == "" {
		pidStr := details.PID.String()
		if pidStr != "" && pidStr != "0" {
			instanceID = pidStr
		}
	}

	if instanceID == "" {
		logger.Debug("No instanceID or valid pid to identify session")
		return zeroValue, invalidField("instanceID")
	}

	sessionType := entities.SessionType(details.SessionType)
	if sessionType == "" {
		sessionType = entities.SessionTypeUnrestricted
	}
	if sessionType != entities.SessionTypeUnrestricted && sessionType != entities.SessionTypeSandbox {
		logger.Debug("Invalid sessionType")
		return zeroValue, invalidField("sessionType")
	}

	connectionType := entities.ConnectionType(details.ConnectionType)
	if connectionType == "" {
		connectionType = entities.ConnectionTypeEmbeddedConnector
	}
	// Only the embedded connector is supported. matlab-proxy is rejected until it is
	// explicitly supported.
	if connectionType != entities.ConnectionTypeEmbeddedConnector {
		logger.Debug("Unsupported connectionType")
		return zeroValue, invalidField("connectionType")
	}

	parsed, err := url.Parse(details.BasePath)
	if err != nil {
		logger.Debug("Failed to parse base path")
		return zeroValue, invalidField("basePath")
	}
	if parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		logger.Debug("Base path must be a path only")
		return zeroValue, invalidField("basePath")
	}
	if hasRelativeSegment(parsed.Path) {
		logger.Debug("Base path must not contain relative segments")
		return zeroValue, invalidField("basePath")
	}

	conn := embeddedconnector.ConnectionDetails{
		Host:           host,
		Port:           port,
		BasePath:       details.BasePath,
		APIKey:         details.APIKey,
		CertificatePEM: certificatePEM,
		ConnectionType: connectionType,
	}

	fp := entities.ComputeSessionFingerprint(sessionType, connectionType, host, port, details.BasePath, instanceID)

	var dirMappings []entities.DirectoryMapping
	for _, dm := range details.DirMappings {
		dirMappings = append(dirMappings, entities.DirectoryMapping{
			HostPath:    dm.HostPath,
			SandboxPath: dm.SandboxPath,
			Mode:        dm.Mode,
		})
	}

	sd := SessionDetails{
		ConnectionDetails: conn,
		SessionMetadata: entities.SessionMetadata{
			SessionType:       sessionType,
			InstanceID:        instanceID,
			Fingerprint:       fp,
			ModifiedTime:      details.ModifiedTime,
			Version:           version,
			DirectoryMappings: dirMappings,
			NetworkAllowList:  details.NetworkAllow,
		},
	}
	sd.filePath = details.FilePath

	return sd, nil
}

func invalidField(field string) error {
	return fmt.Errorf("%w: %s", ErrInvalidSessionDetails, field)
}

func hasRelativeSegment(path string) bool {
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return true
		}
	}
	return false
}

func (d *SessionDiscoverer) DiscoverSessions(logger entities.Logger) []DiscoveredSession {
	var results []DiscoveredSession

	appDataSessionDir, err := d.appDataDirGetter.SessionDataDir(supportedSessionFileVersion)
	if err != nil {
		logger.WithError(err).Debug("Failed to determine app data directory for session discovery")
	} else {
		results = append(results, d.discoverSessionsInDir(logger, appDataSessionDir)...)
	}

	// The sandbox location is optional, so discovery continues without it, but the error is
	// logged as a warning because it usually means a misconfiguration such as an invalid
	// override.
	sandboxSessionDir, err := d.sandboxDataDirGetter.SandboxDataDir(supportedSessionFileVersion)
	if err != nil {
		logger.WithError(err).Warn("Skipping sandbox session location")
	} else {
		results = append(results, d.discoverSessionsInDir(logger, sandboxSessionDir)...)
	}

	return results
}

// checkSessionPathSecure checks that a session file or folder is user-only and owned by a trusted
// user. An owner can change permissions at any time, so a user-only path with an untrusted owner
// is not secure. It returns nil when the path is secure, an error wrapping ErrInsecureSessionFile
// that names the path and the reason when it is not, or the checker's error when the check could
// not run.
func (d *SessionDiscoverer) checkSessionPathSecure(path string, isDir bool) error {
	kind := "file"
	if isDir {
		kind = "folder"
	}

	userOnly, err := d.permissionsChecker.IsUserOnly(path, isDir)
	if err != nil {
		return err
	}
	if !userOnly {
		return fmt.Errorf("%w: %s %s is accessible by other users", ErrInsecureSessionFile, kind, path)
	}

	owned, err := d.permissionsChecker.IsOwnedByTrustedUser(path)
	if err != nil {
		return err
	}
	if !owned {
		return fmt.Errorf("%w: %s %s is not owned by a trusted user", ErrInsecureSessionFile, kind, path)
	}

	return nil
}

func (d *SessionDiscoverer) createWatcher(logger entities.Logger, details SessionDetails) SessionWatcher {
	if details.filePath == "" {
		return noOpSessionWatcher{}
	}
	watcherLogger := logger.With("source", "sessionWatcher").With("filePath", details.filePath)
	rediscover := func() (SessionDetails, error) {
		// The folder can be loosened after attach, so it is checked on every re-read as well
		// as at discovery.
		folder := filepath.Dir(details.filePath)
		if err := d.checkSessionPathSecure(folder, true); err != nil {
			if errors.Is(err, ErrInsecureSessionFile) {
				watcherLogger.WithError(err).Warn("Ignoring session file change in an insecure folder")
			} else {
				watcherLogger.WithError(err).Warn("Ignoring session file change: could not check its folder")
			}
			return SessionDetails{}, err
		}

		sd, err := d.parseSessionDetailsFromFile(watcherLogger, details.filePath)
		if err != nil {
			watcherLogger.WithError(err).Warn("Ignoring session file change that could not be read")
		}
		return sd, err
	}
	return newSessionWatcher(d.watcherFactory, details, rediscover)
}

func (d *SessionDiscoverer) discoverSessionsInDir(logger entities.Logger, dirPath string) []DiscoveredSession {
	if err := d.checkSessionPathSecure(dirPath, true); err != nil {
		if errors.Is(err, ErrInsecureSessionFile) {
			logger.With("dirPath", dirPath).WithError(err).Warn("Skipping session folder")
		} else {
			logger.WithError(err).Debug("Failed to check session folder permissions")
		}
		return nil
	}

	pattern := filepath.Join(dirPath, "*.json")
	files, err := d.filepathLayer.Glob(pattern)
	if err != nil {
		logger.WithError(err).Debug("Failed to glob session files")
		return nil
	}

	var results []DiscoveredSession
	for _, filePath := range files {
		sd, err := d.parseSessionDetailsFromFile(logger, filePath)
		if err != nil {
			logger.With("filePath", filePath).WithError(err).Warn("Skipping invalid session file")
			continue
		}

		results = append(results, DiscoveredSession{
			Details: sd,
			Watcher: d.createWatcher(logger, sd),
		})
	}

	return results
}

func (d *SessionDiscoverer) parseSessionDetailsFromFile(logger entities.Logger, filePath string) (SessionDetails, error) {
	// Check permissions before reading so that an insecure file's contents are never
	// parsed. This also runs on watcher re-reads, so a file that loosens its permissions
	// is rejected on the next change.
	//
	// The check and the read are separate calls, so a file swapped between them is not
	// detected (TOCTOU). Exploiting that needs write access to the session folder, which
	// the folder check already restricts to the owner, so the residual risk is accepted.
	if err := d.checkSessionPathSecure(filePath, false); err != nil {
		return SessionDetails{}, err
	}

	data, err := d.osLayer.ReadFile(filePath)
	if err != nil {
		return SessionDetails{}, err
	}

	sd, err := d.parseSessionDetails(logger, data)
	if err != nil {
		return SessionDetails{}, err
	}

	sd.filePath = filePath

	if sd.ModifiedTime.IsZero() {
		info, err := d.osLayer.Stat(filePath)
		if err != nil {
			return SessionDetails{}, fmt.Errorf("failed to stat session file for modification time: %w", err)
		}
		sd.ModifiedTime = info.ModTime().UTC()
	}

	return sd, nil
}
