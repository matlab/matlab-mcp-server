#!/usr/bin/env node
/* Copyright 2026 The MathWorks, Inc. */

import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { dirname, join, sep } from 'node:path';
import { platform, arch, constants } from 'node:os';
import { existsSync } from 'node:fs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);

// Values are the published release artifact names.
const BINARIES = {
  'linux-x64':    'matlab-mcp-server-linux-x64',
  'darwin-arm64': 'matlab-mcp-server-macos-arm64',
  'darwin-x64':   'matlab-mcp-server-macos-x64',
  'win32-x64':    'matlab-mcp-server-windows-x64.exe',
};

const SIGNALS = ['SIGINT', 'SIGTERM', 'SIGHUP', 'SIGQUIT'];

// Node.js ignores SIGPIPE and starts its debugger on SIGUSR1, so re-raising either
// would not end this process. Report them the way a shell does instead.
const NODE_HANDLED_SIGNALS = ['SIGPIPE', 'SIGUSR1'];

const CONTEXT_TAGS_VAR = 'MW_CONTEXT_TAGS';
const CONTEXT_TAG = 'MATLAB:MCP_NPM:V1';

function reinstallHint() {
  const npxMarker = `${sep}_npx${sep}`;
  // A parent folder can also be called _npx.
  const npxStart = __dirname.lastIndexOf(npxMarker);
  if (npxStart === -1) {
    return 'The npm package may be corrupt; try reinstalling.';
  }
  const keyStart = npxStart + npxMarker.length;
  const keyEnd = __dirname.indexOf(sep, keyStart);
  const npxFolder = keyEnd === -1 ? __dirname : __dirname.slice(0, keyEnd);
  const npxKey = npxFolder.slice(keyStart);
  return 'The npm package may be corrupt. To get a fresh copy, ' +
    `run "npm cache npx rm ${npxKey}" (npm 11.2 or later), then run npx again. ` +
    `With older npm, you can delete ${npxFolder} yourself instead; ` +
    'check that it is the right folder before you delete it.';
}

function exitFailedToStart(err) {
  const hint = err.code === 'EACCES'
    ? 'You do not have permission to run it. Check that programs are allowed to run from its folder.'
    : reinstallHint();
  console.error(`matlab-mcp-server: failed to start: ${err.message}. ${hint}`);
  process.exit(1);
}

function resolveBinary() {
  const key = `${platform()}-${arch()}`;
  const binaryName = BINARIES[key];
  if (!binaryName) {
    console.error(`matlab-mcp-server: unsupported platform ${key}. ` +
      `Supported: ${Object.keys(BINARIES).join(', ')}.`);
    process.exit(1);
  }
  const binaryPath = join(__dirname, 'bin', binaryName);
  if (!existsSync(binaryPath)) {
    console.error(`matlab-mcp-server: binary not found at ${binaryPath}. ${reinstallHint()}`);
    process.exit(1);
  }
  return binaryPath;
}

function contextTags() {
  const existing = process.env[CONTEXT_TAGS_VAR];
  return existing ? `${existing},${CONTEXT_TAG}` : CONTEXT_TAG;
}

function main() {
  const binaryPath = resolveBinary();

  // spawn reports a few errors, such as ENOENT, through the 'error' event, and
  // throws the rest, such as EFTYPE for a corrupt Windows executable.
  let child;
  try {
    child = spawn(binaryPath, process.argv.slice(2), {
      stdio: 'inherit',
      env: { ...process.env, [CONTEXT_TAGS_VAR]: contextTags() },
    });
  } catch (err) {
    exitFailedToStart(err);
  }

  // child.killed turns true once a signal is sent, not when the child exits,
  // so it would drop a SIGTERM that follows a SIGINT. Check for exit instead.
  const forward = (sig) => {
    if (child.pid && child.exitCode === null && child.signalCode === null) {
      try { child.kill(sig); } catch { /* child already gone */ }
    }
  };
  for (const sig of SIGNALS) {
    try { process.on(sig, () => forward(sig)); } catch { /* not available here */ }
  }

  child.on('error', exitFailedToStart);

  child.on('exit', (code, signal) => {
    if (signal && NODE_HANDLED_SIGNALS.includes(signal)) {
      process.exit(128 + constants.signals[signal]);
    }
    if (signal) {
      // A listener replaces the signal's default terminate action, so the
      // listeners must go before the re-raise, or this process catches it and exits 0.
      for (const sig of SIGNALS) {
        process.removeAllListeners(sig);
      }
      process.kill(process.pid, signal);
      return;
    }
    process.exit(code ?? 0);
  });
}

main();
