// Copyright 2025-2026 The MathWorks, Inc.

package client_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
	"github.com/matlab/matlab-mcp-server/tests/integration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPClientFactory_NewClientForSelfSignedTLSServer_HappyPath(t *testing.T) {
	// Arrange
	expectedStatusCode := http.StatusOK

	server := newTestHTTPSServer(t)
	defer server.Close()

	serverCert := server.Certificate()
	certPEMBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: serverCert.Raw,
	})

	factory := newClientFactory()
	client, err := factory.NewClientForSelfSignedTLSServer(certPEMBytes)
	require.NoError(t, err)

	request, err := http.NewRequest("GET", "https://"+server.Listener.Addr().String(), nil)
	require.NoError(t, err)

	// Act
	response, err := client.Do(request)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedStatusCode, response.StatusCode)
	require.NoError(t, response.Body.Close())
}

func TestHTTPClientFactory_NewClientForSelfSignedTLSServer_OtherCertificate_IsRejected(t *testing.T) {
	// Arrange
	var serverCalled atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverCalled.Store(true)
	}))
	defer server.Close()

	factory := newClientFactory()
	client, err := factory.NewClientForSelfSignedTLSServer(newOtherCertificatePEM(t))
	require.NoError(t, err)

	request, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	// Act
	_, err = client.Do(request) //nolint:bodyclose // the TLS handshake fails, so Do returns no response

	// Assert
	var certificateErr *tls.CertificateVerificationError
	require.ErrorAs(t, err, &certificateErr)
	assert.False(t, serverCalled.Load(), "server must not receive a request over an untrusted connection")
}

func TestHTTPClientFactory_NewClientForSelfSignedTLSServer_DoesNotFollowRedirect(t *testing.T) {
	// Arrange
	var plainServerCalled atomic.Bool
	plainServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		plainServerCalled.Store(true)
	}))
	defer plainServer.Close()

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plainServer.URL, http.StatusTemporaryRedirect)
	}))
	defer tlsServer.Close()

	certPEMBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: tlsServer.Certificate().Raw,
	})

	factory := newClientFactory()
	client, err := factory.NewClientForSelfSignedTLSServer(certPEMBytes)
	require.NoError(t, err)

	request, err := http.NewRequest(http.MethodPost, tlsServer.URL, strings.NewReader("body"))
	require.NoError(t, err)

	// Act
	response, err := client.Do(request)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, http.StatusTemporaryRedirect, response.StatusCode)
	require.NoError(t, response.Body.Close())
	assert.False(t, plainServerCalled.Load(), "redirect target must not receive the request")
}

func TestHTTPClientFactory_NewClientOverUDS_HappyPath(t *testing.T) {
	// Arrange
	expectedStatusCode := http.StatusOK

	server := newTestUDSServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(expectedStatusCode)
	})

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve()
	}()
	defer func() {
		server.Close(t)
		require.ErrorIs(t, <-serveErr, http.ErrServerClosed)
	}()

	factory := newClientFactory()
	client := factory.NewClientOverUDS(server.SocketPath)

	request, err := http.NewRequest("GET", "http://uds/test", nil)
	require.NoError(t, err)

	// Act
	response, err := client.Do(request)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedStatusCode, response.StatusCode)
	require.NoError(t, response.Body.Close())
}

func newClientFactory() *client.Factory {
	application := integration.NewEmptyApplication()
	return application.HTTPClientFactory
}

func newOtherCertificatePEM(t *testing.T) []byte {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate})
}

func newTestHTTPSServer(t *testing.T) *httptest.Server {
	t.Helper()

	expectedStatusCode := http.StatusOK

	return httptest.NewTLSServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.WriteHeader(expectedStatusCode)
	}))
}

func newTestUDSServer(t *testing.T, handler http.HandlerFunc) *testUDSServer {
	t.Helper()

	// Use os.TempDir() with a short unique name to avoid Windows UDS path length limit (~108 chars).
	// t.TempDir() creates paths that are too long for Windows UDS.
	socketPath := filepath.Join(os.TempDir(), fmt.Sprintf("uds%d.sock", os.Getpid())) //nolint:usetesting // intentional: t.TempDir() path too long for Windows UDS
	t.Cleanup(func() {
		_ = os.Remove(socketPath)
	})

	listener, err := net.Listen("unix", socketPath)
	require.NoError(t, err, "Failed to create unix socket listener")

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: time.Second,
	}

	return &testUDSServer{
		listener:   listener,
		server:     server,
		SocketPath: socketPath,
	}
}

type testUDSServer struct {
	listener   net.Listener
	server     *http.Server
	SocketPath string
}

func (s *testUDSServer) Serve() error {
	return s.server.Serve(s.listener)
}

func (s *testUDSServer) Close(t *testing.T) {
	t.Helper()

	err := s.server.Close()
	require.NoError(t, err, "Failed to close server")
}
