// 慢慢买网页链路客户端（tool.manmanbuy.com）。
//
// 流程：
//   1. 带登录态 Cookie 请求 HistoryLowest.aspx，提取页面里的 #ticket 票据并合并会话 Cookie；
//   2. 请求头 Authorization = "BasicAuth " + ticket 末 4 位 + ticket 前段；
//   3. 表单参数按 key 排序，跳过空值，拼 salt + Σ(encodeURIComponent(k)+encodeURIComponent(v)) + salt，
//      整体转大写后取 MD5 再转大写作为 token，POST 到 api.ashx。

import { createHash } from 'node:crypto';

/** 网页链路签名盐，取自 tool.manmanbuy.com 前端脚本。 */
export const WEB_SALT = 'c5c3f201a8e8fc634d37a766a0299218';

const WEB_HOME = 'https://tool.manmanbuy.com/HistoryLowest.aspx';
const WEB_API = 'https://tool.manmanbuy.com/api.ashx';

const UA_WEB =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36';

/** 带业务码与修复提示的数据源错误。 */
export class MmbError extends Error {
  /**
   * @param {string} message 面向用户的说明
   * @param {{code?: string, hint?: string, raw?: unknown}} [detail]
   */
  constructor(message, detail = {}) {
    super(message);
    this.name = 'MmbError';
    this.code = detail.code ?? 'mmb_error';
    this.hint = detail.hint;
    this.raw = detail.raw;
  }
}

function md5Upper(text) {
  return createHash('md5').update(text, 'utf8').digest('hex').toUpperCase();
}

/**
 * 网页链路签名。
 * @param {Record<string, unknown>} params 不含 token 的表单参数
 * @returns {string} 32 位大写 MD5
 */
export function signWebParams(params) {
  const keys = Object.keys(params)
    .filter((key) => key.toLowerCase() !== 'token' && params[key] !== '' && params[key] != null)
    .sort();
  let input = WEB_SALT;
  for (const key of keys) {
    input += encodeURIComponent(key) + encodeURIComponent(String(params[key]));
  }
  input = (input + WEB_SALT).toUpperCase();
  return md5Upper(input);
}

/**
 * 把 Cookie 字符串解析成有序对，忽略空段。
 * @param {string} cookie
 * @returns {Array<[string, string]>}
 */
export function parseCookie(cookie) {
  const pairs = [];
  for (const segment of String(cookie ?? '').split(';')) {
    const part = segment.trim();
    if (!part) continue;
    const index = part.indexOf('=');
    const name = index < 0 ? part : part.slice(0, index).trim();
    const value = index < 0 ? '' : part.slice(index + 1).trim();
    if (!name) continue;
    pairs.push([name, value]);
  }
  return pairs;
}

/** 合并多段 Cookie，同名以后出现的为准。 */
export function mergeCookies(...cookies) {
  const merged = new Map();
  for (const cookie of cookies) {
    for (const [name, value] of parseCookie(cookie)) merged.set(name, value);
  }
  return [...merged].map(([name, value]) => `${name}=${value}`).join('; ');
}

function readSetCookies(headers) {
  if (typeof headers?.getSetCookie === 'function') return headers.getSetCookie();
  const single = headers?.get?.('set-cookie');
  return single ? [single] : [];
}

async function readText(response) {
  try {
    return await response.text();
  } catch {
    return '';
  }
}

async function request(fetchImpl, url, init, signal, timeoutMs) {
  const timeout = AbortSignal.timeout(timeoutMs);
  const composed = signal ? AbortSignal.any([signal, timeout]) : timeout;
  try {
    return await fetchImpl(url, { ...init, signal: composed });
  } catch (error) {
    if (signal?.aborted) throw error;
    const reason = timeout.aborted ? `请求超时（${timeoutMs}ms）` : String(error?.message ?? error);
    throw new MmbError(`访问慢慢买失败：${reason}`, {
      code: 'network_error',
      hint: '确认当前网络能直连 tool.manmanbuy.com；若走代理，慢慢买可能触发风控。',
    });
  }
}

/**
 * 网页链路：取票据。
 * @returns {Promise<{ticket: string, cookie: string}>}
 */
export async function fetchWebTicket({ cookie, signal, fetchImpl = fetch, timeoutMs = 12_000 } = {}) {
  const response = await request(
    fetchImpl,
    WEB_HOME,
    {
      method: 'GET',
      headers: {
        'User-Agent': UA_WEB,
        Accept: 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8',
        'Accept-Language': 'zh-CN,zh;q=0.9',
        ...(cookie ? { Cookie: cookie } : {}),
      },
      redirect: 'follow',
    },
    signal,
    timeoutMs,
  );
  const html = await readText(response);
  if (!response.ok) {
    throw new MmbError(`获取慢慢买票据失败：HTTP ${response.status}`, { code: 'ticket_http_error' });
  }
  const match = html.match(/id="ticket"[^>]*value="([^"]+)"/);
  if (!match) {
    if (/aliyunCaptcha|aliVal\.aspx/.test(html)) {
      throw new MmbError('慢慢买要求人机验证，当前网络/IP 被风控', {
        code: 'captcha_required',
        hint: '换一个网络（例如家用宽带/手机热点）后重试；或稍后再试。',
      });
    }
    throw new MmbError('慢慢买页面里没有找到票据（页面结构可能已变）', { code: 'ticket_missing' });
  }
  const sessionCookie = readSetCookies(response.headers)
    .map((line) => String(line).split(';')[0])
    .join('; ');
  return { ticket: match[1], cookie: mergeCookies(cookie ?? '', sessionCookie) };
}

function ticketAuthorization(ticket) {
  if (ticket.length < 8) throw new MmbError('慢慢买票据格式异常', { code: 'ticket_malformed' });
  return 'BasicAuth ' + ticket.slice(-4) + ticket.slice(0, -4);
}

function explainWebPayload(payload) {
  const message = typeof payload?.msg === 'string' && payload.msg ? payload.msg : '';
  if (message.includes('获取不到商品原地址')) {
    return new MmbError('慢慢买无法识别商品原地址', {
      code: 'product_unresolved',
      hint: '请重新复制商品详情页链接或带链接的分享文案。',
    });
  }
  return new MmbError(`慢慢买网页接口返回业务错误${message ? `：${message}` : ''}`, {
    code: 'web_business_error',
    raw: payload,
  });
}

/**
 * 网页链路：调用 api.ashx。
 * @param {Record<string, unknown>} params
 */
export async function callWebApi(params, { cookie, ticket, signal, fetchImpl = fetch, timeoutMs = 15_000 } = {}) {
  if (!ticket) ({ ticket, cookie } = await fetchWebTicket({ cookie, signal, fetchImpl, timeoutMs }));
  const body = { ...params, t: String(Date.now()) };
  body.token = signWebParams(body);

  const response = await request(
    fetchImpl,
    WEB_API,
    {
      method: 'POST',
      headers: {
        'User-Agent': UA_WEB,
        'Content-Type': 'application/x-www-form-urlencoded; charset=UTF-8',
        Origin: 'https://tool.manmanbuy.com',
        Referer: WEB_HOME,
        'X-Requested-With': 'XMLHttpRequest',
        Accept: 'application/json, text/javascript, */*; q=0.01',
        'Accept-Language': 'zh-CN,zh;q=0.9',
        Authorization: ticketAuthorization(ticket),
        ...(cookie ? { Cookie: cookie } : {}),
      },
      body: new URLSearchParams(
        Object.entries(body).map(([key, value]) => [key, String(value)]),
      ).toString(),
    },
    signal,
    timeoutMs,
  );

  const text = (await readText(response)).trim();
  if (!response.ok) {
    throw new MmbError(`慢慢买网页接口 HTTP ${response.status}`, { code: 'web_http_error' });
  }
  // 数字业务码：页面里 ret == 402 弹登录，403 去人机验证，4030 要求爬虫确认。
  if (/^\d+$/.test(text)) {
    const code = Number(text);
    if (code === 402) {
      throw new MmbError('慢慢买要求登录后才能查历史价（业务码 402）', {
        code: 'login_required',
        hint: '在浏览器登录 tool.manmanbuy.com 后导出网页 Cookie，在插件设置中更新后重试。',
      });
    }
    if (code === 403) {
      throw new MmbError('慢慢买触发人机验证（业务码 403）', {
        code: 'captcha_required',
        hint: '换个网络或稍后再试；登录态 Cookie 也一并检查是否过期。',
      });
    }
    if (code === 4030) {
      throw new MmbError('慢慢买要求先完成爬虫确认（业务码 4030）', {
        code: 'crawl_check',
        hint: '用浏览器打开 tool.manmanbuy.com 完成一次查询后再重试。',
      });
    }
    throw new MmbError(`慢慢买网页接口返回业务码 ${code}`, { code: 'web_business_code', raw: code });
  }

  let payload;
  try {
    payload = JSON.parse(text);
  } catch {
    throw new MmbError('慢慢买网页接口返回了非 JSON 内容', {
      code: 'web_bad_payload',
      hint: '可能是风控页或接口改版，原始内容前 200 字：' + text.slice(0, 200),
    });
  }

  if (payload?.code === 4) {
    throw new MmbError('慢慢买要求登录（code 4）', {
      code: 'login_required',
      hint: '在插件设置中更新慢慢买网页登录 Cookie 后重试。',
    });
  }
  if (payload?.code === 2) {
    throw new MmbError('慢慢买查询超时（code 2）', { code: 'web_timeout', hint: '稍后重试。' });
  }
  if (payload?.code !== 0) throw explainWebPayload(payload);
  return payload.data;
}

/**
 * @param {string} input 商品链接或淘口令
 */
export async function fetchWebHistory(input, options = {}) {
  const data = await callWebApi({ method: 'getHistoryTrend', key: input }, options);
  return { source: 'web', data };
}
