function folder = INSTALLER_FUNCTION(folder, varargin)
% Writes each relative path and contents pair under folder. Arguments after folder come in
% pairs: relativePath, contents. Each file is read back and compared with its contents.
% Requires R2022a or later (writelines). Use it only for attached sessions.
% Copyright 2026 The MathWorks, Inc.

assert(mod(numel(varargin), 2) == 0, 'matlab_mcp:install', 'Expected relative path and contents pairs');
for k = 1:2:numel(varargin)
    target = fullfile(folder, varargin{k});
    contents = varargin{k + 1};
    if endsWith(contents, newline)
        contents = contents(1:end - 1);
    end
    targetFolder = fileparts(target);
    if ~isfolder(targetFolder)
        [ok, msg] = mkdir(targetFolder);
        assert(ok, 'matlab_mcp:install', 'Failed to create %s: %s', targetFolder, msg);
    end
    writelines(contents, target, 'WriteMode', 'overwrite');
    written = strrep(fileread(target), char(13), '');
    if endsWith(written, newline)
        written = written(1:end - 1);
    end
    assert(strcmp(written, contents), 'matlab_mcp:install', 'Read back of %s does not match what was written', target);
end
end
