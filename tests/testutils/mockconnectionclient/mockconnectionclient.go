// Copyright 2026 The MathWorks, Inc.

package mockconnectionclient

import (
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/stretchr/testify/assert"
)

type Server struct {
	httpServer        *httptest.Server
	connectionDetails connectionclient.ConnectionDetails
}

// New starts a TLS server that mimics the Embedded Connector: endpoints are served at the root and
// requests must carry the mwapikey header.
func New(t *testing.T, evalHandler, stateHandler http.HandlerFunc) *Server {
	t.Helper()

	return start(t, serverConfig{
		authHeader: "mwapikey",
		apiKey:     "test-api-key",
	}, evalHandler, stateHandler)
}

func NewAtBasePath(t *testing.T, basePath string, evalHandler, stateHandler http.HandlerFunc) *Server {
	t.Helper()

	return start(t, serverConfig{
		basePath:   basePath,
		authHeader: "mwapikey",
		apiKey:     "test-api-key",
	}, evalHandler, stateHandler)
}

type serverConfig struct {
	basePath   string
	authHeader string
	apiKey     string
}

func start(t *testing.T, cfg serverConfig, evalHandler, stateHandler http.HandlerFunc) *Server {
	t.Helper()

	mux := http.NewServeMux()
	routePrefix := strings.TrimSuffix(cfg.basePath, "/")

	if evalHandler != nil {
		mux.HandleFunc(routePrefix+"/messageservice/json/secure", requireConnectorRequest(t, cfg.authHeader, cfg.apiKey, evalHandler))
	}
	if stateHandler != nil {
		mux.HandleFunc(routePrefix+"/messageservice/json/state", requireConnectorRequest(t, cfg.authHeader, cfg.apiKey, stateHandler))
	}

	server := httptest.NewTLSServer(mux)

	addressParts := strings.Split(server.Listener.Addr().String(), ":")
	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: server.Certificate().Raw,
	})

	return &Server{
		httpServer: server,
		connectionDetails: connectionclient.ConnectionDetails{
			Host:           addressParts[0],
			Port:           addressParts[1],
			BasePath:       cfg.basePath,
			APIKey:         cfg.apiKey,
			CertificatePEM: certPEM,
		},
	}
}

func (s *Server) ConnectionDetails() connectionclient.ConnectionDetails {
	return s.connectionDetails
}

func (s *Server) Stop() {
	s.httpServer.Close()
}

func requireConnectorRequest(t assert.TestingT, authHeader, apiKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		if r.Header.Get(authHeader) != apiKey {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func RespondWithJSON(t *testing.T, w http.ResponseWriter, payload any) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	assert.NoError(t, json.NewEncoder(w).Encode(payload))
}

func ReadConnectorRequest(t *testing.T, r *http.Request) connectionclient.ConnectorPayload {
	t.Helper()

	var payload connectionclient.ConnectorPayload
	body, err := io.ReadAll(r.Body)
	if !assert.NoError(t, err) {
		return payload
	}
	assert.NoError(t, json.Unmarshal(body, &payload))
	return payload
}
