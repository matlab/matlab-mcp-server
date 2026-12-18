// Copyright 2026 The MathWorks, Inc.
import { describe, it, expect, vi } from "vitest";
import { createRequire } from "module";
import { createHash } from "crypto";
import { readFileSync } from "fs";

const require = createRequire(import.meta.url);
const { checkTarballManifest, checkServedVersion, npmVersionUrl } = require("../src/npm-publish.js");

const serverName = "io.github.matlab/matlab-mcp-server";
const packageName = "@mathworks/matlab-mcp-server";

const templateText = JSON.stringify({
    name: serverName,
    version: "{{.Version}}",
    packages: [
        { registryType: "mcpb", identifier: "https://example.test/{{.MCPBFilename}}", version: "{{.Version}}" },
        { registryType: "npm", identifier: packageName, version: "{{.Version}}" },
    ],
});

function manifestText(overrides = {}) {
    return JSON.stringify({ name: packageName, mcpName: serverName, version: "1.2.3", ...overrides });
}

function fakeCore() {
    return { info: vi.fn(), setOutput: vi.fn(), setFailed: vi.fn() };
}

function fakeFetch(status, body = {}) {
    return vi.fn().mockResolvedValue({ status, json: async () => body });
}

function integrityOf(tarball) {
    return `sha512-${createHash("sha512").update(tarball).digest("base64")}`;
}

describe("checkTarballManifest", () => {
    it("outputs the package name when the version, name and mcpName match", () => {
        const core = fakeCore();

        checkTarballManifest({ manifestText: manifestText(), templateText, version: "1.2.3", core });

        expect(core.setFailed).not.toHaveBeenCalled();
        expect(core.setOutput).toHaveBeenCalledWith("PACKAGE_NAME", packageName);
    });

    it("fails when the tarball version differs from the tag", () => {
        const core = fakeCore();

        checkTarballManifest({ manifestText: manifestText(), templateText, version: "1.2.4", core });

        expect(core.setFailed).toHaveBeenCalledWith("tarball version 1.2.3 does not match tag version 1.2.4");
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails when the package name differs from the template's npm identifier", () => {
        const core = fakeCore();

        checkTarballManifest({ manifestText: manifestText({ name: "@mathworks/other" }), templateText, version: "1.2.3", core });

        expect(core.setFailed).toHaveBeenCalledWith(expect.stringContaining("does not match the registry template's npm identifier"));
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails when mcpName differs from the registry server name", () => {
        const core = fakeCore();

        checkTarballManifest({ manifestText: manifestText({ mcpName: "io.github.matlab/other" }), templateText, version: "1.2.3", core });

        expect(core.setFailed).toHaveBeenCalledWith(expect.stringContaining("does not match the registry server name"));
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails when package.json is not valid JSON", () => {
        const core = fakeCore();

        checkTarballManifest({ manifestText: "{ broken", templateText, version: "1.2.3", core });

        expect(core.setFailed).toHaveBeenCalledWith(expect.stringContaining("package.json in the tarball is not valid JSON"));
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails when the template is not valid JSON", () => {
        const core = fakeCore();

        checkTarballManifest({ manifestText: manifestText(), templateText: "{ broken", version: "1.2.3", core });

        expect(core.setFailed).toHaveBeenCalledWith(expect.stringContaining("the registry template is not valid JSON"));
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails when the template lists no npm package", () => {
        const core = fakeCore();
        const mcpbOnly = JSON.stringify({ name: serverName, packages: [{ registryType: "mcpb" }] });

        checkTarballManifest({ manifestText: manifestText(), templateText: mcpbOnly, version: "1.2.3", core });

        expect(core.setFailed).toHaveBeenCalledWith("the registry template lists no npm package");
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("accepts the repository's package.json template against the repository's registry template", () => {
        const core = fakeCore();
        const packageTemplate = JSON.parse(
            readFileSync(new URL("../../../internal/adaptors/npm/npmtarball/assets/package.json", import.meta.url), "utf8"),
        );
        const registryTemplate = readFileSync(new URL("../../../.registry/server.template.json", import.meta.url), "utf8");

        checkTarballManifest({
            manifestText: JSON.stringify({ ...packageTemplate, version: "1.2.3" }),
            templateText: registryTemplate,
            version: "1.2.3",
            core,
        });

        expect(core.setFailed).not.toHaveBeenCalled();
        expect(core.setOutput).toHaveBeenCalledWith("PACKAGE_NAME", packageName);
    });
});

describe("npmVersionUrl", () => {
    it("escapes the scope's slash but not the @", () => {
        expect(npmVersionUrl(packageName, "1.2.3")).toBe("https://registry.npmjs.org/@mathworks%2Fmatlab-mcp-server/1.2.3");
    });
});

describe("checkServedVersion", () => {
    const tarball = Buffer.from("tarball bytes");

    it("outputs PUBLISHED=false when npm does not serve the version", async () => {
        const core = fakeCore();
        const fetch = fakeFetch(404);

        await checkServedVersion({ fetch, core, packageName, version: "1.2.3", tarball });

        expect(fetch).toHaveBeenCalledWith("https://registry.npmjs.org/@mathworks%2Fmatlab-mcp-server/1.2.3", expect.anything());
        expect(core.setFailed).not.toHaveBeenCalled();
        expect(core.setOutput).toHaveBeenCalledWith("PUBLISHED", "false");
    });

    it("outputs PUBLISHED=true when npm serves the same bytes", async () => {
        const core = fakeCore();
        const fetch = fakeFetch(200, { dist: { integrity: integrityOf(tarball) } });

        await checkServedVersion({ fetch, core, packageName, version: "1.2.3", tarball });

        expect(core.setFailed).not.toHaveBeenCalled();
        expect(core.setOutput).toHaveBeenCalledWith("PUBLISHED", "true");
    });

    it("fails when npm serves different bytes", async () => {
        const core = fakeCore();
        const fetch = fakeFetch(200, { dist: { integrity: integrityOf(Buffer.from("other bytes")) } });

        await checkServedVersion({ fetch, core, packageName, version: "1.2.3", tarball });

        expect(core.setFailed).toHaveBeenCalledWith(expect.stringContaining("with different contents from the release asset"));
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails when npm serves the version without an integrity", async () => {
        const core = fakeCore();
        const fetch = fakeFetch(200, {});

        await checkServedVersion({ fetch, core, packageName, version: "1.2.3", tarball });

        expect(core.setFailed).toHaveBeenCalledWith(expect.stringContaining("with different contents from the release asset"));
        expect(core.setOutput).not.toHaveBeenCalled();
    });

    it("fails on an unexpected HTTP status", async () => {
        const core = fakeCore();
        const fetch = fakeFetch(503);

        await checkServedVersion({ fetch, core, packageName, version: "1.2.3", tarball });

        expect(core.setFailed).toHaveBeenCalledWith(`npm returned HTTP 503 for ${packageName}@1.2.3`);
        expect(core.setOutput).not.toHaveBeenCalled();
    });
});
