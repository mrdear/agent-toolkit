import Schema from '@deepseek-ai/schemastery';
import { formatError, formatReport } from './format.js';
import { queryPrice } from './query.js';
import { resolveCookie, validateCookie } from './store.js';

export const name = 'jd-price';
export const inject = ['tools', 'settings'];

export const Config = Schema.object({
  cookie: Schema.string()
    .role('secret')
    .description('慢慢买网页登录 Cookie')
    .default('')
    .volatile(),
  cacheTtlMs: Schema.number().min(0).default(30 * 60 * 1000),
});

const renderText = (_args, result) => [{ type: 'text', text: result.text }];

export function apply(ctx, config) {
  const entryId = ctx.fiber.entry.options.id;

  ctx.tools.register({
    name: 'price_compare_auth',
    description: '查看或更新当前 profile 的慢慢买网页登录 Cookie。用户主动提供新 Cookie 时使用 set-cookie。',
    parameters: {
      type: 'object',
      properties: {
        action: { type: 'string', enum: ['status', 'set-cookie', 'clear'] },
        value: { type: 'string', description: 'set-cookie 时填写用户提供的 Cookie。' },
      },
      required: ['action'],
      additionalProperties: false,
    },
    output: {
      schema: {
        type: 'object',
        properties: { ok: { type: 'boolean' }, text: { type: 'string' } },
        required: ['ok', 'text'],
      },
      render: renderText,
    },
    presentCall: ({ action }) => ({ card: 'generic', title: '慢慢买 Cookie', rawInput: { action } }),
    isConcurrencySafe: () => false,
    async execute({ action, value }) {
      if (action === 'set-cookie') {
        await ctx.settings.update(entryId, { cookie: validateCookie(value) });
        return { ok: true, text: '已更新当前 profile 的慢慢买 Cookie。' };
      }
      if (action === 'clear') {
        await ctx.settings.update(entryId, { cookie: '' });
        return { ok: true, text: '已清除当前 profile 配置项中的 Cookie。' };
      }
      const { origin } = await resolveCookie(config.cookie.get());
      return { ok: true, text: origin ? '慢慢买 Cookie 已配置，来源为' + origin + '。' : '尚未配置慢慢买 Cookie。' };
    },
  });

  ctx.tools.register({
    name: 'price_compare',
    description:
      '查询京东、淘宝和天猫商品的当前参考价、历史最低价、30/60/180 天最低、60 天均价、618/双11 价与近 90 天走势。' +
      '输入商品链接、京东或淘宝短链、淘宝分享文案、淘口令或纯数字京东 SKU。保留淘宝和天猫的 skuId，缺少时仅代表商品整体。' +
      '按返回的商品名和规格核对分享文案，若不一致请提示用户核实。' +
      '用户在同一对话中说「刷新」时，复用上一件商品的链接并传 refresh=true 跳过本机缓存。',
    parameters: {
      type: 'object',
      properties: {
        url: { type: 'string', description: '京东、淘宝、天猫商品链接或分享文案，也可填淘口令或京东 SKU' },
        refresh: { type: 'boolean', description: 'true 时跳过本机缓存，强制在线重新查询并更新缓存' },
      },
      required: ['url'],
      additionalProperties: false,
    },
    output: {
      schema: {
        type: 'object',
        properties: { ok: { type: 'boolean' }, text: { type: 'string' }, model: { type: 'object' } },
        required: ['ok', 'text', 'model'],
      },
      render: renderText,
    },
    timeoutMs: 90_000,
    isConcurrencySafe: () => true,
    async execute({ url, refresh }, exec) {
      try {
        const result = await queryPrice(url, {
          cookie: config.cookie.get(),
          refresh: refresh === true,
          signal: exec.signal,
          ttlMs: config.cacheTtlMs,
        });
        return {
          ok: true,
          text: formatReport(result.model, { cacheHit: result.cacheHit, elapsedMs: result.elapsedMs }),
          model: JSON.parse(JSON.stringify(result.model)),
        };
      } catch (error) {
        throw new Error(formatError(error));
      }
    },
  });
}
