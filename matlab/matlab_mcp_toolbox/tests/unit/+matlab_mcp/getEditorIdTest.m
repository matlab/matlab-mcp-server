classdef getEditorIdTest < matlab.unittest.TestCase
    %getEditorIdTest Unit tests for matlab_mcp.getEditorId

    % Copyright 2026 The MathWorks, Inc.

    methods (Test)
        function testGetEditorId_ReturnsServerIdWithProcessId(testCase)
            % Act
            editorId = matlab_mcp.getEditorId();

            % Assert
            testCase.verifyEqual(editorId, sprintf('matlab_mcp_server_%d', feature('getpid')));
        end
    end
end
