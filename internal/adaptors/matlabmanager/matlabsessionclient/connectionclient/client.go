// Copyright 2025-2026 The MathWorks, Inc.

package connectionclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	httpclient "github.com/matlab/matlab-mcp-server/internal/adaptors/http/client"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/time/retry"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

// ErrCertificateRequired is returned when a connection has no certificate to pin TLS to.
var ErrCertificateRequired = errors.New("certificate required")

const defaultPingRetry = 100 * time.Millisecond
const defaultPingTimeout = 1 * time.Second

const evalEndpointPath = "/messageservice/json/secure"
const stateEndpointPath = "/messageservice/json/state"

type HttpClientFactory interface {
	NewClientForSelfSignedTLSServer(certificatePEM []byte) (httpclient.HttpClient, error)
}

type ConnectionDetails struct {
	Host     string
	Port     string
	BasePath string // URL path prefix (e.g., "/matlab"); empty means no prefix
	// Sent as mwapikey (EC) or mwi-auth-token (matlab-proxy).
	APIKey         string
	CertificatePEM []byte

	ConnectionType entities.ConnectionType
}

type Client struct {
	sender Sender

	pingRetry   time.Duration
	pingTimeout time.Duration
}

func newClient(sender Sender) *Client {
	return &Client{
		sender: sender,

		pingRetry:   defaultPingRetry,
		pingTimeout: defaultPingTimeout,
	}
}

func NewForEmbeddedConnector(endpoint ConnectionDetails, httpClientFactory HttpClientFactory) (entities.MATLABSessionClient, error) {
	if len(endpoint.CertificatePEM) == 0 {
		return nil, ErrCertificateRequired
	}

	httpClient, err := httpClientFactory.NewClientForSelfSignedTLSServer(endpoint.CertificatePEM)
	if err != nil {
		return nil, fmt.Errorf("creating pinned TLS client: %w", err)
	}

	return newClient(newECSender(endpoint.Host, endpoint.Port, endpoint.BasePath, endpoint.APIKey, httpClient)), nil
}

func NewForProxy(endpoint ConnectionDetails, httpClientFactory HttpClientFactory) (entities.MATLABSessionClient, error) {
	if len(endpoint.CertificatePEM) == 0 {
		return nil, ErrCertificateRequired
	}

	httpClient, err := httpClientFactory.NewClientForSelfSignedTLSServer(endpoint.CertificatePEM)
	if err != nil {
		return nil, fmt.Errorf("creating pinned TLS client: %w", err)
	}

	return newClient(newProxySender(endpoint.Host, endpoint.Port, endpoint.BasePath, endpoint.APIKey, httpClient)), nil
}

func (c *Client) SetPingTimeout(timeout time.Duration) {
	c.pingTimeout = timeout
}

func (c *Client) SetPingRetry(retry time.Duration) {
	c.pingRetry = retry
}

func (c *Client) Eval(ctx context.Context, logger entities.Logger, input entities.EvalRequest) (entities.EvalResponse, error) {
	payload := ConnectorPayload{
		Messages: ConnectorMessage{
			Eval: []EvalMessage{
				{
					Code: input.Code,
				},
			},
		},
	}

	response, err := c.sendRequestToEvaluationEndpoint(ctx, logger, payload)
	if err != nil {
		return entities.EvalResponse{}, err
	}

	if len(response.Messages.EvalResponse) == 0 {
		logger.Debug("No EvalResponse messages received")
		return entities.EvalResponse{}, fmt.Errorf("no response messages received")
	}

	if response.Messages.EvalResponse[0].IsError {
		matlabErr := matlabExceptionsError{
			Exceptions: []matlabException{
				{
					Message: response.Messages.EvalResponse[0].ResponseStr,
				},
			},
		}
		return entities.EvalResponse{
			PromptType: response.Messages.EvalResponse[0].PromptType,
		}, matlabErr
	}

	return entities.EvalResponse{
		ConsoleOutput: response.Messages.EvalResponse[0].ResponseStr,
		Images:        nil,
		PromptType:    response.Messages.EvalResponse[0].PromptType,
	}, nil
}

func (c *Client) EvalWithCapture(ctx context.Context, logger entities.Logger, input entities.EvalRequest) (entities.EvalResponse, error) {
	fevalRequest := entities.FEvalRequest{
		Function:   "matlab_mcp.mcpEval",
		Arguments:  []string{input.Code},
		NumOutputs: 1,
	}

	response, err := c.FEval(ctx, logger, fevalRequest)
	if err != nil {
		return entities.EvalResponse{}, err
	}

	outputs, err := parseEvalWithCaptureResponse(response)
	if err != nil {
		return entities.EvalResponse{}, err
	}

	return outputs, nil
}

func (c *Client) FEval(ctx context.Context, logger entities.Logger, input entities.FEvalRequest) (entities.FEvalResponse, error) {
	payload := ConnectorPayload{
		Messages: ConnectorMessage{
			FEval: []FevalMessage{
				{
					Function:  input.Function,
					Arguments: input.Arguments,
					Nargout:   input.NumOutputs,
				},
			},
		},
	}

	response, err := c.sendRequestToEvaluationEndpoint(ctx, logger, payload)
	if err != nil {
		return entities.FEvalResponse{}, err
	}

	if len(response.Messages.FevalResponse) == 0 {
		logger.
			Debug("No FEvalResponse messages received")
		return entities.FEvalResponse{}, fmt.Errorf("no response messages received")
	}

	if response.Messages.FevalResponse[0].IsError {
		if len(response.Messages.FevalResponse[0].MessageFaults) == 0 {
			logger.
				Debug("Response was in error state but no fault messages received")
			return entities.FEvalResponse{}, fmt.Errorf("response was in error state but no fault messages received")
		}

		var errorMessage string
		for _, rawFault := range response.Messages.FevalResponse[0].MessageFaults {
			var f Fault
			if err := json.Unmarshal(rawFault, &f); err != nil {
				logger.
					WithError(err).
					Debug("Failed to deserialize fault message into a fault")
			}
			errorMessage += f.Message + "\n\n"
		}
		return entities.FEvalResponse{}, newMATLABError(errorMessage)
	}

	return entities.FEvalResponse{
		Outputs: response.Messages.FevalResponse[0].Results,
	}, nil
}

func (c *Client) Ping(ctx context.Context, sessionLogger entities.Logger) entities.PingResponse {
	pingCtx, cancel := context.WithTimeout(ctx, c.pingTimeout)
	defer cancel()

	_, err := retry.Retry(pingCtx, func() (struct{}, bool, error) {
		status, err := c.pingMATLAB(pingCtx, sessionLogger)
		if err != nil {
			sessionLogger.WithError(err).Debug("Ping to MATLAB session failed")
		}
		return struct{}{}, status, nil
	}, retry.NewLinearRetryStrategy(c.pingRetry))

	if err != nil {
		sessionLogger.Warn("timeout waiting for matlab to be ready")
		return entities.PingResponse{
			IsAlive: false,
		}
	}

	return entities.PingResponse{
		IsAlive: true,
	}
}

func (c *Client) pingMATLAB(ctx context.Context, logger entities.Logger) (bool, error) {
	payload := ConnectorPayload{
		Messages: ConnectorMessage{
			Ping: []PingMessage{{}},
		},
	}

	response, err := c.sendRequestToStateEndpoint(ctx, logger, payload)
	if err != nil {
		return false, err
	}

	if len(response.Messages.PingResponse) == 0 {
		return false, fmt.Errorf("no response messages received")
	}

	messageFaults := response.Messages.PingResponse[0].MessageFaults
	if len(messageFaults) > 0 {
		var errorMessage strings.Builder
		for _, rawFault := range response.Messages.PingResponse[0].MessageFaults {
			var f Fault
			if err := json.Unmarshal(rawFault, &f); err != nil {
				logger.
					WithError(err).
					Debug("Failed to deserialize fault message into a fault")
			}
			errorMessage.WriteString(f.Message)
			errorMessage.WriteString("\n\n")
		}
		return false, newMATLABError(errorMessage.String())
	}

	return true, nil
}

func (c *Client) sendRequestToEvaluationEndpoint(ctx context.Context, logger entities.Logger, payload ConnectorPayload) (ConnectorPayload, error) {
	return c.sendRequest(ctx, logger, evalEndpointPath, payload)
}

func (c *Client) sendRequestToStateEndpoint(ctx context.Context, logger entities.Logger, payload ConnectorPayload) (ConnectorPayload, error) {
	return c.sendRequest(ctx, logger, stateEndpointPath, payload)
}

func (c *Client) sendRequest(ctx context.Context, logger entities.Logger, endpointPath string, payload ConnectorPayload) (ConnectorPayload, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return ConnectorPayload{}, fmt.Errorf("failed to marshal request payload: %w", err)
	}

	responseBytes, err := c.sender.Send(ctx, endpointPath, payloadBytes)
	if err != nil {
		logger.
			WithError(err).
			Debug("Failed to send request")
		return ConnectorPayload{}, err
	}

	var response ConnectorPayload
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		logger.
			Debug("Failed to unmarshal response")
		return ConnectorPayload{}, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return response, nil
}
