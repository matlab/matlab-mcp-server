function LIFETIME_FUNCTION(action, path, kind)
% LIFETIME_FUNCTION Removes a file or folder on release or MATLAB exit.
%
% LIFETIME_FUNCTION("acquire", PATH, KIND) registers an onCleanup object for PATH, keyed by
% PATH, and locks this function so clear cannot unload the registry. KIND is "file" or
% "dir" and says what to remove. The caller decides the kind.
%
% LIFETIME_FUNCTION("release", PATH) removes the entry for PATH only. Removing it destroys
% the onCleanup object, which runs the cleanup for PATH. Other entries are unaffected.
% When the last entry is removed, the function is unlocked.
%
% A "dir" is removed from the path and deleted recursively. A "file" is deleted.
% Releasing a PATH that is not registered does nothing.
%
% Copyright 2026 The MathWorks, Inc.

persistent lifetimes
if isempty(lifetimes)
    lifetimes = containers.Map('KeyType', 'char', 'ValueType', 'any');
end

switch action
    case "acquire"
        if ~any(strcmp(kind, {'file', 'dir'}))
            error('matlab_mcp:lifetime', 'Unknown kind: %s', kind);
        end
        if isKey(lifetimes, path)
            error('matlab_mcp:lifetime', 'Already acquired: %s', path);
        end
        mlock
        lifetimes(path) = onCleanup(@() cleanupPath(path, kind));
    case "release"
        if isKey(lifetimes, path)
            remove(lifetimes, path); % destroys the onCleanup, which runs the cleanup
        end
        if lifetimes.Count == 0
            munlock
        end
    otherwise
        error('matlab_mcp:lifetime', 'Unknown action: %s', action);
end
end

function cleanupPath(path, kind)
switch kind
    case "dir"
        if isfolder(path)
            try
                rmpath(path);
            catch
            end
            rmdir(path, 's');
        end
    case "file"
        if isfile(path)
            delete(path);
        end
end
end
