// Copyright 2025-2026 The MathWorks, Inc.

package connectionclient_test

import (
	"encoding/json"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/stretchr/testify/require"
)

func buildEvalWithCaptureResponse(t *testing.T, entries []connectionclient.LiveEditorResponseEntry) []byte {
	data, err := json.Marshal(entries)
	require.NoError(t, err, "Failed to marshal entries to JSON")

	return buildEvalWithCaptureResponseFromJSON(t, string(data))
}

func buildEvalWithCaptureResponseFromJSON(t *testing.T, entries string) []byte {
	responsePayload := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			FevalResponse: []connectionclient.FevalResponseMessage{
				{
					IsError: false,
					Results: []interface{}{entries},
				},
			},
		},
	}

	responseBody, err := json.Marshal(responsePayload)
	require.NoError(t, err, "Failed to marshal response payload to JSON")

	return responseBody
}

func parseEvalRequestBody(body []byte) (connectionclient.ConnectorPayload, bool) {
	var payload connectionclient.ConnectorPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return connectionclient.ConnectorPayload{}, false
	}
	return payload, true
}
