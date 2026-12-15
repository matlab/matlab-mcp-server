// Copyright 2025-2026 The MathWorks, Inc.

package matlabfiles

import _ "embed"

//go:embed assets/+matlab_mcp/initializeMCP.m
var initializeMCP []byte

//go:embed assets/+matlab_mcp/mcpEval.m
var mcpEval []byte

//go:embed assets/+matlab_mcp/getOrStashExceptions.m
var getOrStashExceptions []byte

//go:embed assets/+matlab_mcp/getEditorId.m
var getEditorId []byte

//go:embed assets/+matlab_mcp/getLastErrorIdentifier.m
var getLastErrorIdentifier []byte

type MATLABFiles struct{}

func New() MATLABFiles {
	return MATLABFiles{}
}

func (g MATLABFiles) GetAll() map[string][]byte {
	return map[string][]byte{
		"initializeMCP.m":          initializeMCP,
		"mcpEval.m":                mcpEval,
		"getOrStashExceptions.m":   getOrStashExceptions,
		"getEditorId.m":            getEditorId,
		"getLastErrorIdentifier.m": getLastErrorIdentifier,
	}
}
