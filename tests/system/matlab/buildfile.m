function plan = buildfile
    %buildfile Build tasks for MATLAB MCP Server Toolbox system tests

    % Copyright 2026 The MathWorks, Inc.

    import matlab.buildtool.Task

    plan = buildplan;

    prj = plan.RootFolder;
    testFiles = fullfile(prj, "tests");
    testResultsFile = fullfile(prj, "test_results", "system_tests.xml");

    plan("clean") = Task( ...
        Description="Clean up generated artifacts", ...
        Actions=@(~) cleanTask(fileparts(testResultsFile)) ...
    );

    plan("lint") = Task( ...
        Description="Check code for issues and style problems", ...
        Dependencies="clean", ...
        Actions=@(~) lintTask(testFiles) ...
    );

    plan("systemTests") = Task( ...
        Description="Run system tests", ...
        Dependencies="lint", ...
        Actions=@(~) systemTestsTask(testFiles, testResultsFile) ...
    );

    plan.DefaultTasks = "systemTests";
end

function cleanTask(resultsFolder)
    if isfolder(resultsFolder)
        rmdir(resultsFolder, "s");
    end
end

function lintTask(testFiles)
    issues = codeIssues(testFiles).Issues;
    issues = issues(issues.Severity ~= "info", :);
    if ~isempty(issues)
        disp(issues);
        error("buildfile:CodeIssues", "Code issues found in the system tests");
    end
end

function systemTestsTask(testFiles, resultsFile)
    import matlab.unittest.TestRunner
    import matlab.unittest.TestSuite
    import matlab.unittest.plugins.XMLPlugin

    resultsFolder = fileparts(resultsFile);
    if ~isfolder(resultsFolder)
        mkdir(resultsFolder);
    end

    runner = TestRunner.withTextOutput;
    runner.addPlugin(XMLPlugin.producingJUnitFormat(resultsFile));
    assertSuccess(runner.run(TestSuite.fromFolder(testFiles)));
end
