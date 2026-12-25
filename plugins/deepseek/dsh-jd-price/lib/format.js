// 面向人的文本渲染：比价表 + 近 90 天走势条。

const BLOCKS = ['▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'];

const STAMP_FORMAT = new Intl.DateTimeFormat('zh-CN', {
  timeZone: 'Asia/Shanghai',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
});

/** 金额：整数不带小数，非整数保留两位。 */
export function money(value) {
  if (value == null || !Number.isFinite(Number(value))) return '—';
  const numeric = Number(value);
  const text = Number.isInteger(numeric)
    ? numeric.toLocaleString('zh-CN')
    : numeric.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  return `¥${text}`;
}

function pct(value) {
  if (value == null || !Number.isFinite(Number(value))) return null;
  const numeric = Number(value);
  return `${numeric > 0 ? '+' : ''}${numeric}%`;
}

/**
 * 把走势点压成一行方块字符。按桶取最低价，能把「短暂低价」保留下来。
 * @param {Array<{ts: number, price: number}>} series
 * @param {{columns?: number, days?: number, now?: number}} [options]
 */
export function sparkline(series, { columns = 32, days = 90, now = Date.now() } = {}) {
  const from = now - days * 86_400_000;
  const points = series.filter((point) => point.ts >= from);
  if (points.length < 2) return null;

  const buckets = new Array(columns).fill(null);
  const span = Math.max(1, now - from);
  for (const point of points) {
    const ratio = Math.min(0.9999, Math.max(0, (point.ts - from) / span));
    const index = Math.floor(ratio * columns);
    if (buckets[index] == null || point.price < buckets[index]) buckets[index] = point.price;
  }

  const known = buckets.filter((value) => value != null);
  if (!known.length) return null;
  const min = Math.min(...known);
  const max = Math.max(...known);
  const spread = max - min;

  // 首尾空桶用最近的已知值补齐，中间空档沿用上一个值：
  // 慢慢买只在价格变动时落点，直接留空会画出一串「·······」，读不出走势。
  const firstKnown = buckets.findIndex((value) => value != null);
  const lastKnown = buckets.length - 1 - [...buckets].reverse().findIndex((value) => value != null);
  let previous = buckets[firstKnown];
  const filled = buckets.map((value, index) => {
    if (value != null) {
      previous = value;
      return value;
    }
    if (index < firstKnown) return buckets[firstKnown];
    if (index > lastKnown) return buckets[lastKnown];
    return previous;
  });

  let out = '';
  for (const current of filled) {
    if (spread <= 0) {
      out += '▄';
      continue;
    }
    const level = Math.round(((current - min) / spread) * (BLOCKS.length - 1));
    out += BLOCKS[Math.max(0, Math.min(BLOCKS.length - 1, level))];
  }
  return out;
}

function namedRow(model, names) {
  for (const name of names) {
    const hit = model.named?.find((item) => item.name === name);
    if (hit) return hit;
  }
  return null;
}

/**
 * 主报告。
 * @param {object} model normalizeWeb 的结果
 * @param {{cacheHit?: boolean, elapsedMs?: number, sourceLabel?: string}} [meta]
 */
export function formatReport(model, meta = {}) {
  const lines = [];
  const title = model.title || '（慢慢买未返回商品名）';
  if (model.itemId) {
    const scope = model.skuId ? '规格 ' + model.skuId : '商品整体参考价';
    lines.push([model.site, '商品 ' + model.itemId, scope].join(' · '));
  } else {
    lines.push(`京东 · ${model.sku ?? '未知 SKU'}`);
  }
  lines.push(model.skuId ? title : title.slice(0, 60));

  const current = model.currentPrice != null ? money(model.currentPrice) : '—';
  const low = model.low
    ? `${money(model.low.price)}（${model.low.date ?? '日期未知'}）`
    : '无记录';
  const spotNote =
    model.spot && model.spot.price != null && model.currentPrice != null && Math.abs(model.spot.price - model.currentPrice) >= 0.01
      ? `（京东页面价 ${money(model.spot.price)}）`
      : '';
  lines.push(`当前 ${current}${spotNote}    历史最低 ${low}`);

  if (model.verdict?.text) lines.push(`结论 ${model.verdict.text}`);

  const rows = [];
  const d30 = model.stats?.d30 != null ? `${money(model.stats.d30)}${model.stats.d30Date ? `（${model.stats.d30Date}）` : ''}` : null;
  const d60 = model.stats?.d60 != null ? `${money(model.stats.d60)}${model.stats.d60Date ? `（${model.stats.d60Date}）` : ''}` : null;
  const d180 = model.stats?.d180 != null ? `${money(model.stats.d180)}${model.stats.d180Date ? `（${model.stats.d180Date}）` : ''}` : null;
  if (d30 || d60 || d180) {
    rows.push(['30 天最低', d30 ?? '—']);
    rows.push(['60 天最低', d60 ?? '—']);
    rows.push(['180 天最低', d180 ?? '—']);
  }
  if (model.stats?.avg60 != null) rows.push(['60 天均价', money(model.stats.avg60)]);

  const d618 = namedRow(model, ['618价格', '618 价格']);
  const dDouble11 = namedRow(model, ['双11价格', '双11 价格', '双十一价格']);
  if (d618) rows.push(['618 价', money(d618.price)]);
  if (dDouble11) rows.push(['双 11 价', money(dDouble11.price)]);

  const currentHit = namedRow(model, ['当前到手价']);
  if (currentHit && currentHit.price !== model.currentPrice) {
    rows.push(['当前到手价', money(currentHit.price)]);
  }

  if (rows.length) {
    lines.push('');
    const width = Math.max(...rows.map(([label]) => [...label].length));
    for (const [label, value] of rows) {
      lines.push(`${label.padEnd(width, ' ')}  ${value}`);
    }
  }

  const spark = sparkline(model.series);
  const trend = model.trend;
  if (spark) {
    const change = pct(trend?.changePct);
    const range = trend ? `${money(trend.min)} ~ ${money(trend.max)}` : '';
    lines.push('');
    lines.push(`近 90 天 ${spark}`);
    lines.push(`区间 ${range}${change ? `，较 90 天前 ${change}` : ''}`);
  } else if (model.series?.length) {
    lines.push('');
    lines.push(`历史样本 ${model.series.length} 个点，但近 90 天不足 2 个，画不出走势。`);
  }

  const sourceLabel = model.source === 'web' ? '慢慢买 · 网页登录态' : model.source;
  const fetched = new Date(model.fetchedAt);
  // 进程时区可能是 UTC，统一按用户时区（上海）显示，避免「03:57 抓取」这种错觉。
  const parts = Object.fromEntries(
    STAMP_FORMAT.formatToParts(fetched)
      .filter((part) => part.type !== 'literal')
      .map((part) => [part.type, part.value]),
  );
  const stamp = `${parts.month}-${parts.day} ${parts.hour}:${parts.minute}`;
  const bits = [sourceLabel, `抓取于 ${stamp}`];
  if (meta.cacheHit) bits.push('缓存');
  if (Number.isFinite(meta.elapsedMs)) bits.push(`${meta.elapsedMs}ms`);
  lines.push('');
  lines.push(bits.join(' · '));

  for (const warning of model.warnings ?? []) lines.push(`注意 ${warning}`);
  return lines.join('\n');
}

/** 错误 → 给人看的两三行。 */
export function formatError(error) {
  const lines = [`查询失败：${error?.message ?? String(error)}`];
  if (error?.hint) lines.push(`建议：${error.hint}`);
  if (error?.code) lines.push(`错误码：${error.code}`);
  return lines.join('\n');
}
