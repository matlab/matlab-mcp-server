function editorId = getEditorId()
    % getEditorId returns the editor id that mcpEval passes to the Live Editor
    % evaluator. It contains the MATLAB process id, so that MATLAB processes
    % running at the same time never use the same editor.

    % Copyright 2026 The MathWorks, Inc.

    editorId = sprintf('matlab_mcp_server_%d', feature('getpid'));
end
