// Copyright 2026 The MathWorks, Inc.

package matlabmanager

import (
	"context"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/asyncrunner"
	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/sessionselector/sessiondiscovery"
	"github.com/matlab/matlab-mcp-server/internal/entities"
)

func RetrieveCorrelationIDForTesting(ctx context.Context, sessionLogger entities.Logger, client entities.MATLABSessionClient) string {
	return retrieveCorrelationID(ctx, sessionLogger, client)
}

func CorrelationIDFromOutputForTesting(output any) string {
	return correlationIDFromOutput(output)
}

const CorrelationIDFunction = correlationIDFunction

func (m *MATLABManager) SetMATLABSessionConnectionRetryInterval(matlabSessionConnectionRetryInterval time.Duration) {
	m.matlabSessionConnectionRetryInterval = matlabSessionConnectionRetryInterval
}

func NewMATLABSession(matlabSessionClient entities.MATLABSessionClient, details sessiondiscovery.SessionDetails) *matlabSessionClient {
	return newMATLABSession(matlabSessionClient, details)
}

func NewGreetingSessionClient(client entities.MATLABSessionClient, greetingTask *asyncrunner.Task) *greetingSessionClient {
	return newGreetingSessionClient(client, greetingTask)
}
