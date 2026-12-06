#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const cliDir = path.resolve(__dirname, "..");

const SCOPE = "@lynq-cli";
const PKG_BASE = "search-cli";
const SEMVER_RE = /^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$/;

const TARGETS = [
  { os: "darwin", cpu: "arm64", goos: "darwin", goarch: "arm64", bin: "search-cli" },
  { os: "darwin", cpu: "x64", goos: "darwin", goarch: "amd64", bin: "search-cli" },
  { os: "linux", cpu: "x64", goos: "linux", goarch: "amd64", bin: "search-cli" },
  { os: "linux", cpu: "arm64", goos: "linux", goarch: "arm64", bin: "search-cli" },
  { os: "win32", cpu: "x64", goos: "windows", goarch: "amd64", bin: "search-cli.exe" },
];

function parseArgs(argv) {
  let version = "";
  let outDir = "";

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--version" && i + 1 < argv.length) {
      version = argv[++i];
    } else if (arg === "--out" && i + 1 < argv.length) {
      outDir = argv[++i];
    } else {
      throw new Error(`Unknown argument: ${arg}`);
    }
  }

  version = version.trim().replace(/^search-cli-v/, "").replace(/^v/, "");
  if (!SEMVER_RE.test(version)) {
    throw new Error(`Invalid semver version: "${version}"`);
  }
  if (!outDir) {
    throw new Error("Missing required --out <dir> argument");
  }

  return { version, outDir: path.resolve(outDir) };
}

function main() {
  const { version, outDir } = parseArgs(process.argv.slice(2));
  const templatePkg = JSON.parse(readFileSync(path.join(__dirname, "package.json"), "utf8"));

  rmSync(outDir, { recursive: true, force: true });
  mkdirSync(outDir, { recursive: true });

  const optionalDependencies = {};

  for (const target of TARGETS) {
    const dirName = `${PKG_BASE}-${target.os}-${target.cpu}`;
    const pkgName = `${SCOPE}/${dirName}`;
    const pkgDir = path.join(outDir, dirName);
    const binDir = path.join(pkgDir, "bin");
    const binPath = path.join(binDir, target.bin);

    mkdirSync(binDir, { recursive: true });

    console.log(`Building ${pkgName}@${version} (${target.goos}/${target.goarch})...`);
    execFileSync(
      "go",
      ["build", "-trimpath", "-ldflags", "-s -w", "-o", binPath, "./cmd/search-cli"],
      {
        cwd: cliDir,
        stdio: "inherit",
        env: {
          ...process.env,
          CGO_ENABLED: "0",
          GOOS: target.goos,
          GOARCH: target.goarch,
        },
      }
    );

    if (target.os !== "win32") {
      chmodSync(binPath, 0o755);
    }

    const platformPkg = {
      name: pkgName,
      version,
      description: `Platform binary (${target.os}-${target.cpu}) for ${SCOPE}/${PKG_BASE}`,
      license: templatePkg.license,
      os: [target.os],
      cpu: [target.cpu],
      files: ["bin/"],
      repository: templatePkg.repository,
      publishConfig: {
        access: "public",
      },
    };

    writeFileSync(
      path.join(pkgDir, "package.json"),
      `${JSON.stringify(platformPkg, null, 2)}\n`,
      "utf8"
    );

    optionalDependencies[pkgName] = version;
  }

  const mainDir = path.join(outDir, PKG_BASE);
  const mainBinDir = path.join(mainDir, "bin");
  mkdirSync(mainBinDir, { recursive: true });

  const launcherDst = path.join(mainBinDir, "search-cli.js");
  copyFileSync(path.join(__dirname, "bin", "search-cli.js"), launcherDst);
  chmodSync(launcherDst, 0o755);
  copyFileSync(path.join(cliDir, "README.md"), path.join(mainDir, "README.md"));

  const mainPkg = {
    ...templatePkg,
    version,
    optionalDependencies,
  };

  writeFileSync(
    path.join(mainDir, "package.json"),
    `${JSON.stringify(mainPkg, null, 2)}\n`,
    "utf8"
  );

  console.log(`Staged ${TARGETS.length + 1} packages for ${SCOPE}/${PKG_BASE}@${version} in ${outDir}`);
}

main();
