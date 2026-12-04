// Copyright 2025-2026 The MathWorks, Inc.

package connectionclient

import (
	httpclient "github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
)

type MATLABException = matlabException

type MATLABExceptionsError = matlabExceptionsError

func NewClientForTest(sender Sender) *Client {
	return newClient(sender)
}

func NewECSenderForTest(host, port, basePath, apiKey string, httpClient httpclient.HttpClient) Sender {
	return newECSender(host, port, basePath, apiKey, httpClient)
}

func NewProxySenderForTest(host, port, basePath, authToken string, httpClient httpclient.HttpClient) Sender {
	return newProxySender(host, port, basePath, authToken, httpClient)
}

func JoinEndpointURLForTest(host, port, basePath, endpointPath string) (string, error) {
	return joinEndpointURL(host, port, basePath, endpointPath)
}

func IsECSenderForTest(c *Client) bool {
	_, ok := c.sender.(*ecSender)
	return ok
}

func IsProxySenderForTest(c *Client) bool {
	_, ok := c.sender.(*proxySender)
	return ok
}
