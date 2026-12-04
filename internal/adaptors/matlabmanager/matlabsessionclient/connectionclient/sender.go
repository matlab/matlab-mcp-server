// Copyright 2026 The MathWorks, Inc.

package connectionclient

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	httpclient "github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
)

// ErrUnexpectedStatus is returned when the server answers with a status other than 200 OK.
var ErrUnexpectedStatus = errors.New("unexpected status")

type Sender interface {
	Send(ctx context.Context, endpointPath string, body []byte) ([]byte, error)
}

func joinEndpointURL(host, port, basePath, endpointPath string) (string, error) {
	base := fmt.Sprintf("https://%s:%s", host, port)
	return url.JoinPath(base, basePath, endpointPath)
}

func doSend(ctx context.Context, httpClient httpclient.HttpClient, endpoint string, body []byte, addHeaders func(*http.Request)) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	addHeaders(req)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // close error is not actionable

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status code %d: %s", ErrUnexpectedStatus, resp.StatusCode, resp.Status)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return respBody, nil
}
