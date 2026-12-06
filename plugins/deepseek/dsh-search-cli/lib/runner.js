import { execFile } from 'node:child_process';
import { existsSync } from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';
import { promisify } from 'node:util';

const execFileAsync = promisify(execFile);

const MAX_BUFFER = 10 * 1024 * 1024;

const PLATFORM_PACKAGES = {
  'darwin-arm64': '@lynq-cli/search-cli-darwin-arm64',
  'darwin-x64': '@lynq-cli/search-cli-darwin-x64',
  'linux-x64': '@lynq-cli/search-cli-linux-x64',
  'linux-arm64': '@lynq-cli/search-cli-linux-arm64',
  'win32-x64': '@lynq-cli/search-cli-win32-x64',
};

const API_KEY_ENV_MAP = [
  ['keenableApiKey', 'KEENABLE_API_KEY'],
  ['jinaApiKey', 'JINA_API_KEY'],
  ['exaApiKey', 'EXA_API_KEY'],
  ['firecrawlApiKey', 'FIRECRAWL_API_KEY'],
  ['tavilyApiKey', 'TAVILY_API_KEY'],
];

let cachedExecutable = null;

export function readConfigValue(field) {
  if (field && typeof field.get === 'function') {
    return field.get();
  }
  return field;
}

export function resolveExecutable() {
  if (cachedExecutable) {
    return cachedExecutable;
  }

  const requireFromPlugin = createRequire(import.meta.url);
  const binName = process.platform === 'win32' ? 'search-cli.exe' : 'search-cli';
  const platformPkg = PLATFORM_PACKAGES[`${process.platform}-${process.arch}`];

  let cliPkgPath = null;
  try {
    cliPkgPath = requireFromPlugin.resolve('@lynq-cli/search-cli/package.json');
  } catch {
    cliPkgPath = null;
  }

  if (cliPkgPath && platformPkg) {
    try {
      const requireFromCli = createRequire(cliPkgPath);
      const platPkgPath = requireFromCli.resolve(`${platformPkg}/package.json`);
      const binPath = path.join(path.dirname(platPkgPath), 'bin', binName);
      if (existsSync(binPath)) {
        cachedExecutable = { command: binPath, prefixArgs: [] };
        return cachedExecutable;
      }
    } catch {
      // Fall through to launcher script or PATH lookup.
    }
  }

  if (cliPkgPath) {
    const launcherPath = path.join(path.dirname(cliPkgPath), 'bin', 'search-cli.js');
    if (existsSync(launcherPath)) {
      cachedExecutable = { command: process.execPath, prefixArgs: [launcherPath] };
      return cachedExecutable;
    }
  }

  cachedExecutable = { command: 'search-cli', prefixArgs: [] };
  return cachedExecutable;
}

export function buildEnv(config) {
  const env = { ...process.env };

  const engine = String(readConfigValue(config?.engine) ?? '').trim();
  if (engine) {
    env.SEARCH_CLI_ENGINE = engine;
  }

  const fetchEngine = String(readConfigValue(config?.fetchEngine) ?? '').trim();
  if (fetchEngine) {
    env.SEARCH_CLI_FETCH_ENGINE = fetchEngine;
  }

  for (const [field, envName] of API_KEY_ENV_MAP) {
    const value = String(readConfigValue(config?.[field]) ?? '').trim();
    if (value) {
      env[envName] = value;
    }
  }

  return env;
}

export async function runSearchCli(args, { config, signal, timeoutSeconds } = {}) {
  const { command, prefixArgs } = resolveExecutable();
  const env = buildEnv(config);
  const timeoutMs = Math.max(10, Number(timeoutSeconds || 30) + 10) * 1000;

  try {
    const { stdout } = await execFileAsync(command, [...prefixArgs, ...args], {
      env,
      signal,
      timeout: timeoutMs,
      maxBuffer: MAX_BUFFER,
      windowsHide: true,
    });
    const text = String(stdout ?? '').trim();
    if (!text) {
      throw new Error('search-cli 返回了空结果。');
    }
    return text;
  } catch (error) {
    if (error?.name === 'AbortError' || signal?.aborted) {
      throw new Error('search-cli 请求已取消。');
    }
    if (error?.killed && error?.signal === 'SIGTERM') {
      throw new Error(`search-cli 执行超时（超过 ${Math.round(timeoutMs / 1000)}s）。`);
    }
    if (error?.code === 'ENOENT') {
      throw new Error('未找到 search-cli 可执行文件，请重新安装插件或确认 @lynq-cli/search-cli 依赖安装完整。');
    }
    const detail = String(error?.stderr || error?.stdout || error?.message || error).trim();
    throw new Error(detail || 'search-cli 执行失败。');
  }
}
