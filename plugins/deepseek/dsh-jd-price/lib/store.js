import { createHash, randomUUID } from 'node:crypto';
import { mkdir, readFile, rename, rm, writeFile } from 'node:fs/promises';
import { homedir } from 'node:os';
import { join } from 'node:path';

function dataDirectory() {
  return join(process.env.DSH_HOME || join(homedir(), '.dsh'), 'price-compare');
}

async function readLocalCredentials() {
  try {
    return JSON.parse(await readFile(join(dataDirectory(), 'credentials.json'), 'utf8'));
  } catch (error) {
    if (error.code === 'ENOENT') return {};
    throw new Error('无法读取本机比价凭据文件。');
  }
}

export function validateCookie(value) {
  const cookie = typeof value === 'string' ? value.trim() : '';
  if (!cookie.includes('=') || /[\r\n]/.test(cookie)) {
    throw new Error('请输入自己的单行慢慢买 Cookie。');
  }
  return cookie;
}

export async function resolveCookie(profileCookie) {
  if (profileCookie?.trim()) return { cookie: profileCookie.trim(), origin: '当前插件配置' };
  const fromEnv = process.env.MMB_COOKIE?.trim();
  if (fromEnv) return { cookie: fromEnv, origin: '环境变量 MMB_COOKIE' };
  const local = await readLocalCredentials();
  const cookie = typeof local?.cookie === 'string' ? local.cookie.trim() : '';
  return { cookie, origin: cookie ? '本机凭据文件' : null };
}

export async function saveCookie(value) {
  const cookie = validateCookie(value);
  const previous = await readLocalCredentials();
  const directory = dataDirectory();
  await mkdir(directory, { recursive: true, mode: 0o700 });
  const temporary = join(directory, 'credentials.' + randomUUID() + '.tmp');
  try {
    await writeFile(temporary, JSON.stringify({ ...previous, cookie, updatedAt: Date.now() }) + '\n', { flag: 'wx', mode: 0o600 });
    await rename(temporary, join(directory, 'credentials.json'));
  } finally {
    await rm(temporary, { force: true });
  }
}

function cacheFile(key) {
  const hash = createHash('sha1').update(key).digest('hex').slice(0, 24);
  return join(dataDirectory(), 'cache', hash + '.json');
}

export async function readCache(key, { ttlMs = 30 * 60 * 1000, now = Date.now() } = {}) {
  try {
    const cached = JSON.parse(await readFile(cacheFile(key), 'utf8'));
    const age = now - Number(cached.at);
    if (cached.v === 1 && cached.value && Number.isFinite(age) && age >= 0 && age <= ttlMs) return cached;
  } catch {
    // 缓存文件缺失或不可读时，按未命中处理。
  }
  return null;
}

export async function writeCache(key, value, { now = Date.now() } = {}) {
  const dir = join(dataDirectory(), 'cache');
  const target = cacheFile(key);
  const temporary = target + '.' + randomUUID() + '.tmp';
  try {
    await mkdir(dir, { recursive: true, mode: 0o700 });
    await writeFile(temporary, JSON.stringify({ v: 1, at: now, value }), { flag: 'wx', mode: 0o600 });
    await rename(temporary, target);
  } catch {
    // 缓存写入失败不影响主流程。
  } finally {
    await rm(temporary, { force: true }).catch(() => {});
  }
}
