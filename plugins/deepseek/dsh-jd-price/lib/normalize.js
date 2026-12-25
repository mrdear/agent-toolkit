const DAY_MS = 86_400_000;
const DATE_FMT = new Intl.DateTimeFormat('en-CA', {
  timeZone: 'Asia/Shanghai',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
});

/** 毫秒时间戳 → 上海时区 YYYY-MM-DD。 */
export function formatDay(ts) {
  if (!Number.isFinite(ts) || ts <= 0) return null;
  try {
    return DATE_FMT.format(new Date(ts));
  } catch {
    return null;
  }
}

/** 把秒/毫秒、数字/字符串时间戳统一成毫秒。 */
export function toMillis(value) {
  if (value == null) return null;
  if (typeof value === 'string') {
    const text = value.trim();
    // 慢慢买的 lowerDate 是 "2026-03-29T16:01:21"（本地时间、无时区），
    // 不能先把所有 - 换成 /，否则 T 还在、Date.parse 直接 NaN。
    if (/^\d{4}-\d{2}-\d{2}[T ]/.test(text)) {
      // 慢慢买服务器是北京时间；串里没有时区，就按 +08:00 解析，
      // 否则在 UTC 机器上会被当成 UTC，日期整体偏一天。
      const parsed = Date.parse(text.replace(' ', 'T') + (/(?:[zZ]|[+-]\d{2}:?\d{2})$/.test(text) ? '' : '+08:00'));
      if (Number.isFinite(parsed)) return parsed;
    }
    if (/^\d{4}-\d{1,2}-\d{1,2}/.test(text)) {
      const parsed = Date.parse(text.replace(/-/g, '/'));
      return Number.isFinite(parsed) ? parsed : null;
    }
  }
  const numeric = Number(value);
  if (!Number.isFinite(numeric) || numeric <= 0) return null;
  // 10 位是秒，13 位是毫秒；更短的按秒处理。
  return numeric < 1e12 ? numeric * 1000 : numeric;
}

/** 价格字段 → 正数，否则 null。 */
export function toPrice(value) {
  if (value == null) return null;
  const numeric = Number(String(value).replace(/[^\d.]/g, ''));
  if (!Number.isFinite(numeric) || numeric <= 0) return null;
  return Math.round(numeric * 100) / 100;
}

/**
 * 解析网页链路的 datePrice。
 * @param {unknown} raw
 * @returns {Array<{ts: number, price: number}>} 按时间升序
 */
export function parseDatePrice(raw) {
  if (raw == null) return [];
  let value = raw;

  if (typeof value === 'string') {
    const text = value.trim();
    if (!text) return [];
    if (!text.startsWith('[')) value = `[${text}]`;
    else if (!text.startsWith('[[') && /^\[\d/.test(text)) value = `[${text}]`;
    try {
      value = JSON.parse(value);
    } catch {
      // 兜底：逐段抠 `[ts,price]`，容忍末尾多余逗号/非法项。
      const points = [];
      for (const match of text.matchAll(/\[(\d{10,13})\s*,\s*([\d.]+)/g)) {
        const ts = toMillis(match[1]);
        const price = toPrice(match[2]);
        if (ts && price) points.push({ ts, price });
      }
      return dedupeSort(points);
    }
  }

  if (!Array.isArray(value)) return [];
  const points = [];
  for (const entry of value) {
    if (Array.isArray(entry)) {
      const ts = toMillis(entry[0]);
      const price = toPrice(entry[1]);
      if (ts && price) points.push({ ts, price });
      continue;
    }
    if (entry && typeof entry === 'object') {
      const ts = toMillis(entry.ts ?? entry.t ?? entry.date ?? entry.time ?? entry.d);
      const price = toPrice(entry.price ?? entry.p ?? entry.value ?? entry.v);
      if (ts && price) points.push({ ts, price });
    }
  }
  return dedupeSort(points);
}

function dedupeSort(points) {
  const byTime = new Map();
  for (const point of points) byTime.set(point.ts, point.price);
  return [...byTime]
    .map(([ts, price]) => ({ ts, price }))
    .sort((a, b) => a.ts - b.ts);
}

/** 在 [now - days, now] 窗口内的最低价。 */
export function windowLow(series, days, now = Date.now()) {
  const from = now - days * DAY_MS;
  let best = null;
  for (const point of series) {
    if (point.ts < from || point.ts > now + DAY_MS) continue;
    if (best === null || point.price < best.price) best = point;
  }
  return best;
}

/** 窗口内均价（保留 1 位小数）。 */
export function windowAverage(series, days, now = Date.now()) {
  const from = now - days * DAY_MS;
  let sum = 0;
  let count = 0;
  for (const point of series) {
    if (point.ts < from || point.ts > now + DAY_MS) continue;
    sum += point.price;
    count += 1;
  }
  return count ? Math.round((sum / count) * 10) / 10 : null;
}

function cleanNamedList(list) {
  if (!Array.isArray(list)) return [];
  const named = [];
  for (const item of list) {
    if (!item || typeof item !== 'object') continue;
    const name = String(item.Name ?? item.name ?? '').trim();
    const price = toPrice(item.Price ?? item.price);
    if (!name || price == null) continue;
    const ts = toMillis(item.Date ?? item.date);
    const diff = String(item.Difference ?? item.diff ?? '').trim();
    named.push({ name, price, date: ts ? formatDay(ts) : null, diff: diff || null });
  }
  return named;
}

/**
 * 网页链路 → 统一模型。
 * @param {any} data callWebApi('getHistoryTrend') 返回的 data
 */
export function normalizeWeb(data, { sku, itemId, skuId, site, url, signalPrice = null, now = Date.now() } = {}) {
  const series = parseDatePrice(data?.datePrice);
  const warnings = [];

  const currentFromSeries = series.length ? series[series.length - 1] : null;
  const reportedCurrent = toPrice(data?.currentPrice);
  let currentPrice = reportedCurrent;
  let currentDate = null;
  if (currentPrice != null) {
    currentDate = formatDay(now);
  } else if (currentFromSeries) {
    currentPrice = currentFromSeries.price;
    currentDate = formatDay(currentFromSeries.ts);
  } else if (signalPrice?.price) {
    currentPrice = signalPrice.price;
    currentDate = formatDay(now);
  }

  let lowPrice = toPrice(data?.lowerPrice);
  let lowDate = formatDay(toMillis(data?.lowerDate));
  if (lowPrice == null && series.length) {
    const min = series.reduce((acc, point) => (acc == null || point.price < acc.price ? point : acc), null);
    lowPrice = min?.price ?? null;
    lowDate = min ? formatDay(min.ts) : null;
  }
  if (!series.length) {
    warnings.push('没有拿到历史走势点（datePrice 为空），30/60/180 天最低只能依据慢慢买返回的榜单字段。');
  }

  const d30 = windowLow(series, 30, now);
  const d60 = windowLow(series, 60, now);
  const d180 = windowLow(series, 180, now);
  const avg60 = toPrice(data?.avgPrice60) ?? windowAverage(series, 60, now);

  return finalize({
    sku,
    itemId,
    skuId,
    url, // 用调用方给的规范链接；spUrl 可能是京粉/短链
    sourceUrl: data?.spUrl || null,
    title: data?.spName || null,
    site: site || data?.siteName || '京东',
    currentPrice,
    currentDate,
    low: lowPrice != null ? { price: lowPrice, date: lowDate } : null,
    stats: {
      d30: d30?.price ?? null,
      d30Date: d30 ? formatDay(d30.ts) : null,
      d60: d60?.price ?? null,
      d60Date: d60 ? formatDay(d60.ts) : null,
      d180: d180?.price ?? null,
      d180Date: d180 ? formatDay(d180.ts) : null,
      avg60,
    },
    named: cleanNamedList(data?.ListPriceDetail),
    series,
    source: 'web',
    fetchedAt: now,
    warnings,
  });
}

function finalize(model) {
  model.series = model.series.slice(-400);
  model.trend = buildTrend(model.series);
  model.verdict = buildVerdict(model);
  pruneNullish(model);
  return model;
}

// 工具的输出 schema 把 low.date / currentPrice 声明成 string / number，
// null 会触发「invalid output」而不是缺字段，所以这里统一删掉空字段：
// 慢慢买对部分商品不返回 lowerDate，currentPrice 也可能为空。
function pruneNullish(model) {
  for (const key of Object.keys(model)) {
    if (model[key] == null) delete model[key];
  }
  for (const key of ['low', 'stats', 'trend', 'verdict', 'spot']) {
    const value = model[key];
    if (!value || typeof value !== 'object') continue;
    for (const sub of Object.keys(value)) {
      if (value[sub] == null) delete value[sub];
    }
    if (Object.keys(value).length === 0) delete model[key];
  }
}

/** 近 90 天走势摘要：方向、区间、样本点。 */
export function buildTrend(series, now = Date.now()) {
  const from = now - 90 * DAY_MS;
  const points = series.filter((point) => point.ts >= from);
  if (points.length < 2) return null;

  const prices = points.map((point) => point.price);
  const min = Math.min(...prices);
  const max = Math.max(...prices);
  const first = points[0].price;
  const last = points[points.length - 1].price;
  const change = first > 0 ? Math.round(((last - first) / first) * 1000) / 10 : null;
  return {
    days: 90,
    points: points.length,
    min,
    max,
    first,
    last,
    changePct: change,
    direction: last < first ? 'down' : last > first ? 'up' : 'flat',
  };
}

/** 一句话结论：当前价处在什么位置。 */
export function buildVerdict(model) {
  const current = model.currentPrice;
  const low = model.low?.price;
  if (current == null) return null;
  if (low != null && current <= low) return { level: 'low', text: '当前价就是历史最低（或更低）' };
  if (low != null) {
    const pct = Math.round(((current - low) / low) * 1000) / 10;
    if (pct <= 3) return { level: 'near_low', text: `只比历史最低高 ${pct}%，接近最低价` };
    if (pct >= 20) return { level: 'high', text: `比历史最低高 ${pct}%，不是入手时机` };
    return { level: 'mid', text: `比历史最低高 ${pct}%` };
  }
  if (model.stats?.d30 != null) {
    if (current <= model.stats.d30) return { level: 'low', text: '低于近 30 天最低，近期低点' };
    const pct = Math.round(((current - model.stats.d30) / model.stats.d30) * 1000) / 10;
    return { level: pct >= 10 ? 'high' : 'mid', text: `比近 30 天最低高 ${pct}%` };
  }
  return { level: 'unknown', text: '缺少历史最低，无法判断位置' };
}
