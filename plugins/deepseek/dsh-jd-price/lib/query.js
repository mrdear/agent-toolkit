import { fetchJdCurrentPrice, resolveJdTarget } from './jd.js';
import { MmbError, fetchWebHistory } from './manmanbuy.js';
import { formatDay, normalizeWeb } from './normalize.js';
import { readCache, resolveCookie, writeCache } from './store.js';

export async function queryPrice(
  input,
  { cookie, refresh = false, now = Date.now(), signal, fetchImpl = fetch, ttlMs } = {},
) {
  const started = Date.now();
  const target = await resolveJdTarget(input, { signal, fetchImpl });
  const key = 'v1:web:' + target.sku;

  if (!refresh) {
    const hit = await readCache(key, { now, ...(ttlMs !== undefined ? { ttlMs } : {}) });
    if (hit) {
      return { model: hit.value, cacheHit: true, elapsedMs: Date.now() - started, target };
    }
  }

  const { cookie: activeCookie } = await resolveCookie(cookie);
  if (!activeCookie) {
    throw new MmbError('尚未配置慢慢买网页登录 Cookie，无法查询历史价。', {
      code: 'cookie_missing',
      hint: '在插件设置中填写登录 tool.manmanbuy.com 后的网页 Cookie，保存后重试。',
    });
  }

  const spot = await fetchJdCurrentPrice(target.sku, { signal, fetchImpl });
  const { data } = await fetchWebHistory(target.url, { cookie: activeCookie, signal, fetchImpl });
  const model = normalizeWeb(data, { sku: target.sku, url: target.url, signalPrice: spot, now });

  if (!model.title && !model.low && !model.series.length && !(model.named?.length > 0)) {
    throw new MmbError('慢慢买没有这个商品的比价记录', {
      code: 'no_history',
      hint: '确认链接指向的是具体商品（不是店铺/搜索页）；新品、下架商品、或京东与慢慢买未收录的 SKU 都查不到历史价。',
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

  await writeCache(key, model, { now });

  return { model, cacheHit: false, elapsedMs: Date.now() - started, target };
}
