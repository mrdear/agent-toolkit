// 淘宝和天猫的 id 是商品，skuId 是选中的规格。
const LINK = /(?:^|[^a-z0-9._-])((?:https?:\/\/)?(?:[\w.-]+\.(?:taobao|tmall)\.com|[em]\.tb\.cn)\/[^\s"'<>()「」【】，。]+)/i;
const TOKEN = /[￥¥₤₴₳$][a-zA-Z0-9]{8,16}[￥¥₤₴₳$]/;

export function parseTaobaoProduct(link) {
  if (!link) return null;
  const url = URL.parse(link.replaceAll('&amp;', '&'));
  if (!url || !['http:', 'https:'].includes(url.protocol)) return null;
  const itemId = url.searchParams.get('id') || url.searchParams.get('shareDetailItemId');
  const skuId = url.searchParams.get('skuId');
  if (!itemId || (skuId && !/^\d+$/.test(skuId))) return null;

  let site, canonical;
  if (url.hostname === 'uland.taobao.com' && url.pathname === '/item/edetail') {
    site = '淘宝天猫';
    canonical = new URL('https://uland.taobao.com/item/edetail');
  } else {
    if (!/^[1-9]\d*$/.test(itemId)) return null;
    if (['detail.tmall.com', 'detail.m.tmall.com'].includes(url.hostname)) {
      site = '天猫';
      canonical = new URL('https://detail.tmall.com/item.htm');
    } else if (['item.taobao.com', 'h5.m.taobao.com', 'pages-g.m.taobao.com', 'pages-fast.m.taobao.com'].includes(url.hostname)) {
      site = '淘宝';
      canonical = new URL('https://item.taobao.com/item.htm');
    } else {
      return null;
    }
  }
  canonical.searchParams.set('id', itemId);
  if (skuId) canonical.searchParams.set('skuId', skuId);
  return { site, itemId, skuId, url: canonical.href };
}

export async function resolveTaobaoTarget(input, { signal, fetchImpl = fetch } = {}) {
  const text = String(input ?? '').trim();
  const link = text.match(LINK)?.[1];
  if (!link) {
    const token = text.match(TOKEN)?.[0];
    return token ? { share: token } : null;
  }

  const url = /^https?:\/\//i.test(link) ? link : 'https://' + link;
  if (!/^https?:\/\/[em]\.tb\.cn\//i.test(url)) {
    const target = parseTaobaoProduct(url);
    if (!target) throw new Error('请提供包含商品 id 的淘宝或天猫详情页链接。');
    return target;
  }

  const timeout = AbortSignal.timeout(8000);
  const response = await fetchImpl(url, {
    signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
    headers: { Accept: 'text/html' },
  });
  const direct = parseTaobaoProduct(response.url);
  if (direct) return direct;
  // e.tb.cn 通常返回一个用 window.location.replace(url) 跳转的 HTML 页面。
  const html = await response.text();
  const next = html.match(/\bvar\s+url\s*=\s*["']([^"']+)["']/)?.[1];
  const target = parseTaobaoProduct(next);
  // 领券页常常只有活动参数，慢慢买可直接识别原始分享短链。
  if (!target && /^https?:\/\/(?:uland|s\.click)\.taobao\.com\//i.test(next)) return { share: url };
  if (!target) throw new Error('无法从淘宝短链识别商品，请重新分享或发送完整的商品详情页链接。');
  return target;
}
