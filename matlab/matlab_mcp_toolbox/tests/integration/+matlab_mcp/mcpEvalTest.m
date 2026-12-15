classdef mcpEvalTest < matlab.unittest.TestCase
    %mcpEvalTest Integration tests for matlab_mcp.mcpEval
    %   mcpEval calls the Live Editor evaluator differently depending on the
    %   MATLAB release, so run these tests on the oldest supported release as
    %   well as on the newest.

    % Copyright 2026 The MathWorks, Inc.

    methods (TestClassSetup)
        function startConnector(~)
            % The server starts the connector before any evaluation, and
            % figure capture needs it.
            connector.ensureServiceOn();
        end
    end

    methods (Test)
        function testMcpEval_Code_RunsFromScriptNamedAfterEditorId(testCase)
            % Act
            results = testCase.evaluate('disp(mfilename)');

            % Assert
            testCase.verifySubstring(testCase.streamText(results, 'stdout'), matlab_mcp.getEditorId());
        end

        function testMcpEval_Disp_ReturnsStdout(testCase)
            % Act
            results = testCase.evaluate('disp(''hello'')');

            % Assert
            testCase.verifySubstring(testCase.streamText(results, 'stdout'), 'hello');
        end

        function testMcpEval_Assignment_ReturnsVariableDisplay(testCase)
            % Act
            results = testCase.evaluate('x = 1 + 1');

            % Assert
            testCase.verifyEqual(results{1}.type, 'execute_result');
            testCase.verifySubstring(results{1}.value{end}, 'x = 2');
        end

        function testMcpEval_Warning_ReturnsStderr(testCase)
            % Act
            results = testCase.evaluate('warning(''test:warn'', ''careful'')');

            % Assert
            testCase.verifySubstring(testCase.streamText(results, 'stderr'), 'careful');
        end

        function testMcpEval_Error_ReturnsErrorWithIdentifier(testCase)
            % Act
            results = testCase.evaluate('error(''test:err'', ''boom'')');

            % Assert
            testCase.verifyTrue(results{end}.isError);
            testCase.verifyEqual(results{end}.identifier, 'test:err');
            testCase.verifyEqual(results{end}.content.text, 'boom');
        end

        function testMcpEval_SuccessfulCode_KeepsUserLastError(testCase)
            % Arrange
            [message, identifier] = lasterr; %#ok<LERR>
            testCase.addTeardown(@() lasterr(message, identifier)); %#ok<LERR>
            lasterr('user error', 'user:err'); %#ok<LERR>

            % Act
            testCase.evaluate('x = 1;');

            % Assert
            [lastMessage, lastIdentifier] = lasterr; %#ok<LERR>
            testCase.verifyEqual(lastMessage, 'user error');
            testCase.verifyEqual(lastIdentifier, 'user:err');
        end

        function testMcpEval_Plot_ReturnsPngImage(testCase)
            % Arrange
            testCase.addTeardown(@close, 'all');

            % Act
            results = testCase.evaluate('plot(1:3)');

            % Assert
            isImage = cellfun(@(r) isfield(r, 'mimetype') && any(strcmp(r.mimetype, 'image/png')), results);
            testCase.verifyEqual(nnz(isImage), 1);
        end
    end

    methods (Access = private)
        function results = evaluate(~, code)
            results = jsondecode(matlab_mcp.mcpEval(code));
            if isstruct(results)
                results = num2cell(results);
            end
        end

        function text = streamText(~, results, streamName)
            text = '';
            for k = 1:numel(results)
                result = results{k};
                if strcmp(result.type, 'stream') && strcmp(result.content.name, streamName)
                    text = [text, result.content.text]; %#ok<AGROW>
                end
            end
        end
    end
end
