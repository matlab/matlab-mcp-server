// Copyright 2025-2026 The MathWorks, Inc.

package entities

import (
	"context"
	"fmt"
	"hash/fnv"
	"time"
)

type MATLABSessionClient interface {
	Eval(ctx context.Context, sessionLogger Logger, request EvalRequest) (EvalResponse, error)
	EvalWithCapture(ctx context.Context, logger Logger, input EvalRequest) (EvalResponse, error)
	FEval(ctx context.Context, sessionLogger Logger, request FEvalRequest) (FEvalResponse, error)
	Ping(ctx context.Context, sessionLogger Logger) PingResponse
}

type MATLABManager interface {
	ListEnvironments(ctx context.Context, sessionLogger Logger) []EnvironmentInfo
	StartMATLABSession(ctx context.Context, sessionLogger Logger, startRequest SessionStartRequest) (SessionID, error)
	StopMATLABSession(ctx context.Context, sessionLogger Logger, sessionID SessionID) error
	GetMATLABSessionClient(ctx context.Context, sessionLogger Logger, sessionID SessionID) (MATLABSessionClient, error)
}

type EnvironmentInfo struct {
	MATLABRoot string
	Version    string
}

type SessionID int

type SessionType string

const (
	SessionTypeUnrestricted SessionType = "unrestricted"
	SessionTypeSandbox      SessionType = "sandbox"
)

type ConnectionType string

const (
	ConnectionTypeEmbeddedConnector ConnectionType = "embedded-connector"
	ConnectionTypeMATLABProxy       ConnectionType = "matlab-proxy"
)

// Stable identity: the FNV-64a hash of SessionType, ConnectionType, Host, Port, BasePath and
// InstanceID. It is internal and never sent to MCP clients.
type SessionFingerprint uint64

func ComputeSessionFingerprint(sessionType SessionType, connectionType ConnectionType, host, port, basePath, instanceID string) SessionFingerprint {
	h := fnv.New64a()
	// Writing to an fnv hash never returns an error (guaranteed by the hash.Hash
	// contract), so the byte count and error are safe to discard.
	_, _ = fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00%s\x00%s", sessionType, connectionType, host, port, basePath, instanceID)
	return SessionFingerprint(h.Sum64())
}

type SessionMetadata struct {
	SessionType SessionType        // SessionTypeUnrestricted or SessionTypeSandbox
	InstanceID  string             // raw instance ID string (from JSON file or env var)
	Fingerprint SessionFingerprint // FNV-64a hash of SessionType+ConnectionType+Host+Port+BasePath+InstanceID

	ModifiedTime time.Time // when the session was last updated
	Version      int       // schema version number (default 1)

	// Sandbox constraints (only meaningful when SessionType is SessionTypeSandbox)
	DirectoryMappings []DirectoryMapping // filesystem access mappings
	NetworkAllowList  []string           // allowed network destination domains
}

type DirectoryMapping struct {
	HostPath    string // path on the host filesystem
	SandboxPath string // corresponding path inside the sandbox
	Mode        string // access mode: "ro" (read-only) or "rw" (read-write)
}

// SessionStartRequest is an interface to disambiguate which type of MATLAB session to start.
type SessionStartRequest interface {
	interfacelock()
}

type LocalSessionDetails struct {
	MATLABRoot             string
	IsStartingDirectorySet bool
	StartingDirectory      string
	ShowMATLABDesktop      bool
}

func (l LocalSessionDetails) interfacelock() {}

type AttachToExistingSession struct{}

func (a AttachToExistingSession) interfacelock() {}

type EvalRequest struct {
	Code string
}

type EvalResponse struct {
	ConsoleOutput string
	Images        [][]byte
	PromptType    int
}

type FEvalRequest struct {
	Function   string
	Arguments  []string
	NumOutputs int
}

type FEvalResponse struct {
	Outputs []any
}

type PingResponse struct {
	IsAlive bool
}
