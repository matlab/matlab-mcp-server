// Copyright 2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"regexp"

	"github.com/matlab/matlab-mcp-server/internal/entities"
)

const correlationIDFunction = "matlab.internal.serviceprocess.getClientId"

var correlationIDPattern = regexp.MustCompile(`^[0-9A-Za-z]+$`)

func retrieveCorrelationID(ctx context.Context, sessionLogger entities.Logger, client entities.MATLABSessionClient) string {
	response, err := client.FEval(ctx, sessionLogger, entities.FEvalRequest{
		Function:   correlationIDFunction,
		NumOutputs: 1,
	})
	if err != nil || len(response.Outputs) == 0 {
		return ""
	}
	return correlationIDFromOutput(response.Outputs[0])
}

func correlationIDFromOutput(output any) string {
	clientID, ok := output.(map[string]any)
	if !ok {
		return ""
	}
	id, ok := clientID["id"].(string)
	if !ok || !correlationIDPattern.MatchString(id) {
		return ""
	}
	return id
}
