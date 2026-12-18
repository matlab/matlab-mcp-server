// Copyright 2026 The MathWorks, Inc.
const crypto = require("crypto");

const npmRegistryUrl = "https://registry.npmjs.org";

function parseJson(text, description) {
    try {
        return { value: JSON.parse(text) };
    } catch (error) {
        return { error: `${description} is not valid JSON: ${error.message}` };
    }
}

// Checks the tarball's package.json against the release tag and the MCP Registry
// template before anything is published, because a published npm version can
// never be replaced, and the registry rejects an npm package whose mcpName
// differs from the server name.
function checkTarballManifest({ manifestText, templateText, version, core }) {
    const manifest = parseJson(manifestText, "package.json in the tarball");
    if (manifest.error) {
        core.setFailed(manifest.error);
        return;
    }
    const template = parseJson(templateText, "the registry template");
    if (template.error) {
        core.setFailed(template.error);
        return;
    }

    const npmPackage = (template.value.packages || []).find((pkg) => pkg.registryType === "npm");
    if (!npmPackage) {
        core.setFailed("the registry template lists no npm package");
        return;
    }

    const { name, mcpName, version: packageVersion } = manifest.value;
    if (packageVersion !== version) {
        core.setFailed(`tarball version ${packageVersion} does not match tag version ${version}`);
        return;
    }
    if (name !== npmPackage.identifier) {
        core.setFailed(`tarball package name ${name} does not match the registry template's npm identifier ${npmPackage.identifier}`);
        return;
    }
    if (mcpName !== template.value.name) {
        core.setFailed(`tarball mcpName ${mcpName} does not match the registry server name ${template.value.name}`);
        return;
    }

    core.setOutput("PACKAGE_NAME", name);
}

// The same path the MCP Registry fetches: the scope's slash is escaped, the @ is not.
function npmVersionUrl(packageName, version) {
    return `${npmRegistryUrl}/${packageName.replace("/", "%2F")}/${version}`;
}

function npmIntegrity(tarball) {
    return `sha512-${crypto.createHash("sha512").update(tarball).digest("base64")}`;
}

// Publishing goes ahead only when npm does not serve the version yet. A re-run, or
// a version published by hand, skips the publish when npm serves the same bytes.
async function checkServedVersion({ fetch, core, packageName, version, tarball }) {
    const response = await fetch(npmVersionUrl(packageName, version), {
        headers: { Accept: "application/json" },
    });
    if (response.status !== 200 && response.status !== 404) {
        core.setFailed(`npm returned HTTP ${response.status} for ${packageName}@${version}`);
        return;
    }
    if (response.status === 404) {
        core.info(`npm does not serve ${packageName}@${version} yet`);
        core.setOutput("PUBLISHED", "false");
        return;
    }

    const served = await response.json();
    if (served.dist?.integrity !== npmIntegrity(tarball)) {
        core.setFailed(`npm serves ${packageName}@${version} with different contents from the release asset`);
        return;
    }

    core.info(`npm already serves ${packageName}@${version} with the same contents, skipping the publish`);
    core.setOutput("PUBLISHED", "true");
}

module.exports = { checkTarballManifest, checkServedVersion, npmVersionUrl, npmIntegrity };
