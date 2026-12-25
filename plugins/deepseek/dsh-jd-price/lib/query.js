import { fetchJdCurrentPrice, resolveJdTarget } from './jd.js';
import { MmbError, fetchWebHistory } from './manmanbuy.js';
import { formatDay, normalizeWeb } from './normalize.js';
import { readCache, resolveCookie, writeCache } from './store.js';
import { parseTaobaoProduct, resolveTaobaoTarget } from './taobao.js';

function cacheKey(target) {
  return 'v1:web:' + (target.sku ?? target.url);
}

export async function queryPrice(
  input,
  { cookie, refresh = false, now = Date.now(), signal, fetchImpl = fetch, ttlMs } = {},
) {
  const started = Date.now();
  const options = { signal, fetchImpl };
  let target = (await resolveTaobaoTarget(input, options)) ?? await resolveJdTarget(input, options);
  const shareKey = target.share && 'v1:share:' + target.share;

  if (!refresh) {
    // 口令仅缓存商品映射，与链接共用一份按规格区分的价格记录。
    if (shareKey) target = (await readCache(shareKey, { now, ttlMs }))?.value ?? target;
    const hit = !target.share && await readCache(cacheKey(target), { now, ttlMs });
    if (hit) {
      const model = target.site ? { ...hit.value, site: target.site } : hit.value;
      return { model, cacheHit: true, elapsedMs: Date.now() - started, target };
    }
  }

  const { cookie: activeCookie } = await resolveCookie(cookie);
  if (!activeCookie) {
    throw new MmbError('尚未配置慢慢买网页登录 Cookie，无法查询历史价。', {
      code: 'cookie_missing',
      hint: '在插件设置中填写登录 tool.manmanbuy.com 后的网页 Cookie，保存后重试。',
    });
  }

  const spot = target.sku ? await fetchJdCurrentPrice(target.sku, options) : null;
  const { data } = await fetchWebHistory(target.url ?? target.share, { cookie: activeCookie, ...options });
  if (target.share) {
    target = parseTaobaoProduct(data?.spUrl);
    if (!target) throw new MmbError('慢慢买未能识别分享的商品，请发送商品详情页链接。', { code: 'product_unresolved' });
    // 慢慢买会将天猫链接也归一成 item.taobao.com。
    target.site = data.siteName || target.site;
  }
  // spUrl 可能只回显查询参数，规格价以慢慢买收录的商品编号为准。
  if (target.skuId && !String(data?.spbh).endsWith('|' + target.itemId + '_' + target.skuId)) {
    throw new MmbError('慢慢买没有该规格的历史价记录', {
      code: 'no_sku_history',
      hint: '如需查看商品整体的参考价，请去掉链接中的 skuId 再查。',
    });
  }
  const model = normalizeWeb(data, { ...target, signalPrice: spot, now });

  if (!model.title && !model.low && !model.series.length && !(model.named?.length > 0)) {
    throw new MmbError('慢慢买没有这个商品的比价记录', {
      code: 'no_history',
      hint: '请确认链接指向具体商品。新品、下架商品或慢慢买未收录的商品可能查不到历史价。',
    });
  }

  if (spot?.price != null && model.currentPrice == null) {
    model.currentPrice = spot.price;
    model.currentDate = formatDay(now);
    model.currentSource = 'p.3.cn';
  }
  if (spot?.price != null && model.currentPrice != null && Math.abs(spot.price - model.currentPrice) >= 0.01) {
    model.spot = { price: spot.price, source: spot.source };
  }

  await writeCache(cacheKey(target), model, { now });
  if (shareKey) await writeCache(shareKey, target, { now });

  return { model, cacheHit: false, elapsedMs: Date.now() - started, target };
}
