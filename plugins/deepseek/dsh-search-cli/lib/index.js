import Schema from '@deepseek-ai/schemastery';
import { readConfigValue, runSearchCli } from './runner.js';

export const name = 'search-cli';
export const inject = ['tools'];

const SEARCH_ENGINES = ['auto', 'keenable', 'jina', 'exa', 'firecrawl', 'markdownnew', 'tavily'];
const FETCH_ENGINES = ['auto', 'keenable', 'jina', 'firecrawl', 'markdownnew', 'local'];

export const Config = Schema.object({
  engine: Schema.union(SEARCH_ENGINES)
    .default('auto')
    .description('默认搜索引擎（auto 按 keenable → jina → exa → firecrawl → markdownnew → tavily 自动 fallback）')
    .volatile(),
  fetchEngine: Schema.union(FETCH_ENGINES)
    .default('auto')
    .description('默认网页抓取引擎（auto 按 keenable → jina → firecrawl → markdownnew → local 自动 fallback）')
    .volatile(),
  defaultLimit: Schema.number()
    .min(1)
    .max(50)
    .default(10)
    .description('搜索默认返回条数')
    .volatile(),
  timeoutSeconds: Schema.number()
    .min(5)
    .max(180)
    .default(30)
    .description('单次搜索或抓取超时时间（秒）')
    .volatile(),
  keenableApiKey: Schema.string()
    .role('secret')
    .default('')
    .description('Keenable API Key（可选，留空可免 Key 或复用本机 search-cli 配置）')
    .volatile(),
  jinaApiKey: Schema.string()
    .role('secret')
    .default('')
    .description('Jina API Key（可选，留空时复用本机 search-cli 配置）')
    .volatile(),
  exaApiKey: Schema.string()
    .role('secret')
    .default('')
    .description('Exa API Key（可选，留空时复用本机 search-cli 配置）')
    .volatile(),
  firecrawlApiKey: Schema.string()
    .role('secret')
    .default('')
    .description('Firecrawl API Key（可选，留空时复用本机 search-cli 配置）')
    .volatile(),
  tavilyApiKey: Schema.string()
    .role('secret')
    .default('')
    .description('Tavily API Key（可选，留空时复用本机 search-cli 配置）')
    .volatile(),
});

const renderText = (_args, result) => [{ type: 'text', text: result.text }];

function clampInt(value, fallback, min, max) {
  const num = Number(value);
  if (!Number.isFinite(num)) {
    return fallback;
  }
  return Math.min(max, Math.max(min, Math.trunc(num)));
}

export function apply(ctx, config) {
  ctx.tools.register({
    name: 'search_cli_search',
    description:
      '使用 search-cli 进行多引擎联网搜索，返回 Markdown 格式结果。' +
      '默认使用 auto 模式按 keenable → jina → exa → firecrawl → markdownnew → tavily 顺序自动 fallback；' +
      '显式指定非 auto 引擎时严格仅使用该引擎。',
    parameters: {
      type: 'object',
      properties: {
        query: { type: 'string', description: '搜索关键词或查询语句' },
        engine: {
          type: 'string',
          enum: SEARCH_ENGINES,
          description: '可选，指定搜索引擎（默认沿用插件设置）；指定非 auto 引擎时不触发 fallback',
        },
        limit: {
          type: 'integer',
          minimum: 1,
          maximum: 50,
          description: '可选，最大返回结果条数（默认沿用插件设置）',
        },
        timeoutSeconds: {
          type: 'integer',
          minimum: 5,
          maximum: 180,
          description: '可选，单次请求超时时间（秒）',
        },
      },
      required: ['query'],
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
    presentCall: ({ query, engine }) => ({
      card: 'generic',
      title: engine ? `联网搜索 (${engine})` : '联网搜索',
      rawInput: engine ? { query, engine } : { query },
    }),
    timeoutMs: 120_000,
    isConcurrencySafe: () => true,
    async execute({ query, engine, limit, timeoutSeconds }, exec) {
      const trimmedQuery = String(query ?? '').trim();
      if (!trimmedQuery) {
        throw new Error('query 不能为空。');
      }

      const defaultLimit = clampInt(readConfigValue(config.defaultLimit), 10, 1, 50);
      const defaultTimeout = clampInt(readConfigValue(config.timeoutSeconds), 30, 5, 180);
      const resolvedLimit = clampInt(limit, defaultLimit, 1, 50);
      const resolvedTimeout = clampInt(timeoutSeconds, defaultTimeout, 5, 180);

      const args = [
        'search',
        '--format',
        'markdown',
        '--limit',
        String(resolvedLimit),
        '--timeout',
        `${resolvedTimeout}s`,
      ];
      if (engine) {
        args.push('--engine', engine);
      }
      args.push('--', trimmedQuery);

      const text = await runSearchCli(args, {
        config,
        signal: exec?.signal,
        timeoutSeconds: resolvedTimeout,
      });
      return { ok: true, text };
    },
  });

  ctx.tools.register({
    name: 'search_cli_fetch',
    description:
      '使用 search-cli 抓取指定网页正文并返回干净的 Markdown。' +
      '默认使用 auto 模式按 keenable → jina → firecrawl → markdownnew → local 顺序自动 fallback；' +
      '显式指定非 auto 引擎时严格仅使用该引擎。',
    parameters: {
      type: 'object',
      properties: {
        url: { type: 'string', description: '要抓取的网页 URL（http:// 或 https://）' },
        engine: {
          type: 'string',
          enum: FETCH_ENGINES,
          description: '可选，指定抓取引擎（默认沿用插件设置）；指定非 auto 引擎时不触发 fallback',
        },
        timeoutSeconds: {
          type: 'integer',
          minimum: 5,
          maximum: 180,
          description: '可选，单次抓取超时时间（秒）',
        },
      },
      required: ['url'],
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
    presentCall: ({ url, engine }) => ({
      card: 'generic',
      title: engine ? `抓取网页 (${engine})` : '抓取网页',
      rawInput: engine ? { url, engine } : { url },
    }),
    timeoutMs: 120_000,
    isConcurrencySafe: () => true,
    async execute({ url, engine, timeoutSeconds }, exec) {
      const trimmedUrl = String(url ?? '').trim();
      if (!trimmedUrl) {
        throw new Error('url 不能为空。');
      }

      const defaultTimeout = clampInt(readConfigValue(config.timeoutSeconds), 30, 5, 180);
      const resolvedTimeout = clampInt(timeoutSeconds, defaultTimeout, 5, 180);

      const args = [
        'fetch',
        '--format',
        'markdown',
        '--timeout',
        `${resolvedTimeout}s`,
      ];
      if (engine) {
        args.push('--engine', engine);
      }
      args.push('--', trimmedUrl);

      const text = await runSearchCli(args, {
        config,
        signal: exec?.signal,
        timeoutSeconds: resolvedTimeout,
      });
      return { ok: true, text };
    },
  });
}
