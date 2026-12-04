// Copyright 2026 The MathWorks, Inc.

package sessiondiscovery

import (
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

// Pure data: identity and connection details for one session, with no watcher. Produced by
// discovery and by the watcher's re-parse.
type SessionDetails struct {
	connectionclient.ConnectionDetails
	entities.SessionMetadata

	// filePath is the path to the session file on disk. It is unexported because
	// it is an implementation detail used only by the session watcher.
	filePath string
}
