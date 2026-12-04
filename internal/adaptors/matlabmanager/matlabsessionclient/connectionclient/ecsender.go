// Copyright 2026 The MathWorks, Inc.

package connectionclient

import (
	"context"
	"net/http"

	httpclient "github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
)

type ecSender struct {
	host       string
	port       string
	basePath   string
	apiKey     string
	httpClient httpclient.HttpClient
}

func newECSender(host, port, basePath, apiKey string, httpClient httpclient.HttpClient) *ecSender {
	return &ecSender{
		host:       host,
		port:       port,
		basePath:   basePath,
		apiKey:     apiKey,
		httpClient: httpClient,
	}
}

func (s *ecSender) Send(ctx context.Context, endpointPath string, body []byte) ([]byte, error) {
	endpoint, err := joinEndpointURL(s.host, s.port, s.basePath, endpointPath)
	if err != nil {
		return nil, err
	}

	return doSend(ctx, s.httpClient, endpoint, body, func(req *http.Request) {
		req.Header.Set("mwapikey", s.apiKey)
	})
}
