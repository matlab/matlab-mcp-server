// Copyright 2026 The MathWorks, Inc.

package connectionclient

import (
	"context"
	"net/http"

	httpclient "github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
)

type proxySender struct {
	host       string
	port       string
	basePath   string
	authToken  string
	httpClient httpclient.HttpClient
}

func newProxySender(host, port, basePath, authToken string, httpClient httpclient.HttpClient) *proxySender {
	return &proxySender{
		host:       host,
		port:       port,
		basePath:   basePath,
		authToken:  authToken,
		httpClient: httpClient,
	}
}

func (s *proxySender) Send(ctx context.Context, endpointPath string, body []byte) ([]byte, error) {
	endpoint, err := joinEndpointURL(s.host, s.port, s.basePath, endpointPath)
	if err != nil {
		return nil, err
	}

	return doSend(ctx, s.httpClient, endpoint, body, func(req *http.Request) {
		// The session file carries the proxy token as apiKey.
		req.Header.Set("mwi-auth-token", s.authToken)
	})
}
