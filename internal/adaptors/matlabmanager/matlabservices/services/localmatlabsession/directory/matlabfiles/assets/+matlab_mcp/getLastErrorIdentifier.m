function identifier = getLastErrorIdentifier(errorText)
    % getLastErrorIdentifier returns the identifier of the last error when its
    % message ends with errorText, and '' otherwise. Older Live Editors leave
    % the identifier out of the error output, but lasterr still has it.

    % Copyright 2026 The MathWorks, Inc.

    identifier = '';
    [lastMessage, lastIdentifier] = lasterr; %#ok<LERR>
    if ~isempty(errorText) && endsWith(lastMessage, errorText)
        identifier = lastIdentifier;
    end
end
