classdef getLastErrorIdentifierTest < matlab.unittest.TestCase
    %getLastErrorIdentifierTest Unit tests for matlab_mcp.getLastErrorIdentifier

    % Copyright 2026 The MathWorks, Inc.

    methods (TestMethodSetup)
        function restoreLastError(testCase)
            [message, identifier] = lasterr; %#ok<LERR>
            testCase.addTeardown(@() lasterr(message, identifier)); %#ok<LERR>
        end
    end

    methods (Test)
        function testGetLastErrorIdentifier_MessageMatches_ReturnsIdentifier(testCase)
            % Arrange
            lasterr(sprintf('Error using userFunc\nboom'), 'test:err'); %#ok<LERR>

            % Act
            identifier = matlab_mcp.getLastErrorIdentifier('boom');

            % Assert
            testCase.verifyEqual(identifier, 'test:err');
        end

        function testGetLastErrorIdentifier_MessageDiffers_ReturnsEmpty(testCase)
            % Arrange
            lasterr('an earlier error', 'test:earlier'); %#ok<LERR>

            % Act
            identifier = matlab_mcp.getLastErrorIdentifier('boom');

            % Assert
            testCase.verifyEmpty(identifier);
        end

        function testGetLastErrorIdentifier_EmptyText_ReturnsEmpty(testCase)
            % Arrange
            lasterr('boom', 'test:err'); %#ok<LERR>

            % Act
            identifier = matlab_mcp.getLastErrorIdentifier('');

            % Assert
            testCase.verifyEmpty(identifier);
        end
    end
end
