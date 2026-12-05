// 京东商品链接解析与「当前价」抓取。
//
// 历史价来自慢慢买；当前价只是锦上添花：p.3.cn 在部分网络（尤其境外/内网 DNS）不可达，
// 这里失败一律返回 null，不阻断比价主流程。

const JD_SKU = /^[1-9]\d{5,}$/;
const UA =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36';

/** 解析失败时抛出，带可读原因。 */
export class JdTargetError extends Error {
  constructor(message, hint) {
    super(message);
    this.name = 'JdTargetError';
    this.hint = hint;
  }
}

/**
 * 从链接或纯数字里取出京东 SKU。
 * @param {string} input
 * @returns {{sku: string, url: string} | null}
 */
export function parseJdTarget(input) {
  const text = String(input ?? '').trim();
  if (!text) return null;
  if (JD_SKU.test(text)) return { sku: text, url: `https://item.jd.com/${text}.html` };

  // 任何形式的 /<sku>.html 或 /product/<sku>.html 都能覆盖：
  // item.jd.com/100.html、item.m.jd.com/product/100.html、in.m.jd.com/product/graphext/100.html
  const htmlMatch = text.match(/(?:^|\/)(\d{6,})\.html(?:[?#&]|$)/);
  if (htmlMatch) return { sku: htmlMatch[1], url: `https://item.jd.com/${htmlMatch[1]}.html` };

  const productMatch = text.match(/\/product\/(\d{6,})(?:[?#&/]|$)/);
  if (productMatch) return { sku: productMatch[1], url: `https://item.jd.com/${productMatch[1]}.html` };

  // 参数形式：?skuId=100&... / ?wareId=100 / J_100
  const paramMatch = text.match(/[?&](?:sku|skuId|wareId)=(\d{6,})/i) || text.match(/\bJ_(\d{6,})\b/);
  if (paramMatch) return { sku: paramMatch[1], url: `https://item.jd.com/${paramMatch[1]}.html` };

  return null;
}

/** 是不是需要联网展开的京东短链。 */
export function isJdShortLink(input) {
  const text = String(input ?? '').trim();
  return /^https?:\/\/(?:u\.jd\.com|3\.cn|jd\.cn|jd\.com\/[A-Za-z0-9]{4,})/i.test(text) && !parseJdTarget(text);
}

/**
 * 展开短链：跟随重定向后从最终 URL 或页面源码里找 SKU。
 * @param {string} input
 * @param {{signal?: AbortSignal, fetchImpl?: typeof fetch, timeoutMs?: number}} [options]
 */
export async function resolveJdTarget(input, { signal, fetchImpl = fetch, timeoutMs = 8000 } = {}) {
  const direct = parseJdTarget(input);
  if (direct) return direct;

  const text = String(input ?? '').trim();
  const url = /^https?:\/\//i.test(text) ? text : `https://${text}`;
  if (!isJdShortLink(url)) {
    throw new JdTargetError('没认出这是京东商品链接', '传 item.jd.com 商品页链接、item.m.jd.com/product/<sku>.html 或纯 SKU 数字。');
  }

  const timeout = AbortSignal.timeout(timeoutMs);
  const composed = signal ? AbortSignal.any([signal, timeout]) : timeout;
  let response;
  try {
    response = await fetchImpl(url, {
      redirect: 'follow',
      signal: composed,
      headers: { 'User-Agent': UA, Accept: 'text/html,*/*' },
    });
  } catch (error) {
    throw new JdTargetError('短链展开失败（网络错误）', String(error?.message ?? error));
  }

  const finalUrl = response?.url || url;
  const fromUrl = parseJdTarget(finalUrl);
  if (fromUrl) return fromUrl;

  let html = '';
  try {
    html = await response.text();
  } catch {
    html = '';
  }
  const fromHtml =
    html.match(/item\.jd\.com\/(\d{6,})\.html/) ||
    html.match(/"skuId"\s*:\s*"?(\d{6,})"?/) ||
    html.match(/sku=(\d{6,})/);
  if (fromHtml) {
    const sku = fromHtml[1];
    return { sku, url: `https://item.jd.com/${sku}.html` };
  }
  throw new JdTargetError('短链展开后没找到 SKU', '把商品页链接直接发给我（item.jd.com/…html）也行。');
}

/**
 * 京东当前价（p.3.cn）。失败返回 null，不抛错。
 * @param {string} sku
 * @param {{signal?: AbortSignal, fetchImpl?: typeof fetch, timeoutMs?: number}} [options]
 */
export async function fetchJdCurrentPrice(sku, { signal, fetchImpl = fetch, timeoutMs = 5000 } = {}) {
  if (!sku) return null;
  const url = `https://p.3.cn/prices/mgets?skuIds=J_${encodeURIComponent(sku)}&type=1`;
  const timeout = AbortSignal.timeout(timeoutMs);
  const composed = signal ? AbortSignal.any([signal, timeout]) : timeout;
  try {
    const response = await fetchImpl(url, {
      signal: composed,
      headers: {
        'User-Agent': UA,
        Referer: `https://item.jd.com/${sku}.html`,
        Accept: 'application/json, text/javascript, */*; q=0.01',
      },
    });
    if (!response.ok) return null;
    const text = await response.text();
    if (!text.trim()) return null;
    const list = JSON.parse(text);
    const first = Array.isArray(list) ? list[0] : null;
    const price = Number(first?.p);
    if (!Number.isFinite(price) || price <= 0) return null;
    const original = Number(first?.op);
    return {
      price,
      originalPrice: Number.isFinite(original) && original > 0 ? original : null,
      source: 'p.3.cn',
    };
  } catch {
    return null;
  }
}
