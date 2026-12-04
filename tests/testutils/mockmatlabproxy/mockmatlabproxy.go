// Copyright 2026 The MathWorks, Inc.

package mockmatlabproxy

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

type Request struct {
	Path   string
	Status int
}

type Server struct {
	httpServer  *httptest.Server
	basePath    string
	routePrefix string
	authToken   string

	mu       sync.Mutex
	backend  *httputil.ReverseProxy
	requests []Request
}

func New(t *testing.T, basePath, authToken string) *Server {
	t.Helper()

	server := &Server{
		basePath:    basePath,
		routePrefix: strings.TrimSuffix(basePath, "/"),
		authToken:   authToken,
	}
	server.httpServer = httptest.NewTLSServer(http.HandlerFunc(server.serve))
	t.Cleanup(server.Stop)

	return server
}

func (s *Server) SetBackend(t *testing.T, backend connectionclient.ConnectionDetails) {
	t.Helper()

	trustedBackend := x509.NewCertPool()
	if !trustedBackend.AppendCertsFromPEM(backend.CertificatePEM) {
		t.Fatalf("backend certificate is not a valid PEM certificate")
	}

	target := &url.URL{Scheme: "https", Host: net.JoinHostPort(backend.Host, backend.Port)}
	reverseProxy := &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.Header.Set("mwapikey", backend.APIKey)
		},
		Transport: &http.Transport{
			TLSClientConfig:   &tls.Config{RootCAs: trustedBackend, MinVersion: tls.VersionTLS12},
			DisableKeepAlives: true,
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			w.WriteHeader(http.StatusServiceUnavailable)
		},
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.backend = reverseProxy
}

func (s *Server) ClearBackend() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.backend = nil
}

func (s *Server) ConnectionDetails() connectionclient.ConnectionDetails {
	host, port, _ := net.SplitHostPort(s.httpServer.Listener.Addr().String())

	return connectionclient.ConnectionDetails{
		Host:     host,
		Port:     port,
		BasePath: s.basePath,
		APIKey:   s.authToken,
		CertificatePEM: pem.EncodeToMemory(&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: s.httpServer.Certificate().Raw,
		}),
		ConnectionType: entities.ConnectionTypeMATLABProxy,
	}
}

func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

func (s *Server) Stop() {
	s.httpServer.Close()
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	s.handle(recorder, r)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, Request{Path: r.URL.Path, Status: recorder.status})
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, s.routePrefix+"/") {
		http.NotFound(w, r)
		return
	}
	if r.Header.Get("mwi-auth-token") != s.authToken {
		// Real matlab-proxy returns 403, not the 401 of the EC mocks (matlab-proxy token_auth.py authenticate_access_decorator).
		http.Error(w, "Unauthorized access to matlab-proxy.", http.StatusForbidden)
		return
	}

	backend := s.currentBackend()
	if backend == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	backend.ServeHTTP(w, r)
}

func (s *Server) currentBackend() *httputil.ReverseProxy {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.backend
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
