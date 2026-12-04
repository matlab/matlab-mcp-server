// Copyright 2025-2026 The MathWorks, Inc.

package matlabsessionclient

import (
	"fmt"

	httpclient "github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

type HttpClientFactory interface {
	NewClientForSelfSignedTLSServer(certificatePEM []byte) (httpclient.HttpClient, error)
}

type Factory struct {
	httpClientFactory HttpClientFactory
}

func NewFactory(
	httpClientFactory HttpClientFactory,
) *Factory {
	return &Factory{
		httpClientFactory: httpClientFactory,
	}
}

func (f *Factory) New(endpoint connectionclient.ConnectionDetails) (entities.MATLABSessionClient, error) {
	switch endpoint.ConnectionType {
	case entities.ConnectionTypeMATLABProxy:
		return connectionclient.NewForProxy(endpoint, f.httpClientFactory)
	case "", entities.ConnectionTypeEmbeddedConnector:
		return connectionclient.NewForEmbeddedConnector(endpoint, f.httpClientFactory)
	default:
		return nil, fmt.Errorf("unsupported connection type %q", endpoint.ConnectionType)
	}
}
