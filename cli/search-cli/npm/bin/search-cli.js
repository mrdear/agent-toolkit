#!/usr/bin/env node
"use strict";

const { spawnSync } = require("node:child_process");
const path = require("node:path");

const PLATFORMS = {
  "darwin-arm64": "@lynq-cli/search-cli-darwin-arm64",
  "darwin-x64": "@lynq-cli/search-cli-darwin-x64",
  "linux-x64": "@lynq-cli/search-cli-linux-x64",
  "linux-arm64": "@lynq-cli/search-cli-linux-arm64",
  "win32-x64": "@lynq-cli/search-cli-win32-x64",
};

const key = `${process.platform}-${process.arch}`;
const pkg = PLATFORMS[key];

if (!pkg) {
  console.error(
    `search-cli: unsupported platform "${key}". Supported: ${Object.keys(PLATFORMS).join(", ")}`
  );
  process.exit(1);
}

const binName = process.platform === "win32" ? "search-cli.exe" : "search-cli";

let binPath;
try {
  const pkgJsonPath = require.resolve(`${pkg}/package.json`);
  binPath = path.join(path.dirname(pkgJsonPath), "bin", binName);
} catch {
  console.error(
    `search-cli: could not find platform package "${pkg}". Try reinstalling @lynq-cli/search-cli without --no-optional.`
  );
  process.exit(1);
}

const result = spawnSync(binPath, process.argv.slice(2), { stdio: "inherit" });

if (result.error) {
  console.error(`search-cli: failed to start ${binPath}: ${result.error.message}`);
  process.exit(1);
}

if (result.signal) {
  process.kill(process.pid, result.signal);
}

process.exit(result.status ?? 1);
