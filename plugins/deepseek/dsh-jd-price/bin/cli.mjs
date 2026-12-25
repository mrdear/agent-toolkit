#!/usr/bin/env node
import { formatError, formatReport } from '../lib/format.js';
import { queryPrice } from '../lib/query.js';
import { resolveCookie, saveCookie } from '../lib/store.js';

async function main() {
  const [command, value, ...flags] = process.argv.slice(2);
  if (command === 'set-cookie') {
    let cookie = value;
    if (!cookie || cookie === '-') {
      if (!cookie && process.stdin.isTTY) throw new Error('请通过标准输入或参数提供自己的 Cookie。');
      const chunks = [];
      for await (const chunk of process.stdin) chunks.push(chunk);
      cookie = Buffer.concat(chunks).toString('utf8');
    }
    await saveCookie(cookie);
    console.log('已更新本机凭据文件中的 Cookie。');
    return;
  }
  if (command === 'status') {
    const { origin } = await resolveCookie();
    console.log(origin ? '已配置慢慢买 Cookie，来源为' + origin + '。' : '尚未配置慢慢买 Cookie。');
    return;
  }
  if (command === 'price' || command === 'doctor') {
    if (!value) throw new Error('请提供京东、淘宝、天猫商品链接，或提供淘口令、京东 SKU。');
    const result = await queryPrice(value, { refresh: flags.includes('--refresh') });
    console.log(flags.includes('--json') ? JSON.stringify(result.model, null, 2) : formatReport(result.model, result));
    return;
  }
  if (command && command !== 'help' && command !== '--help') throw new Error('未知命令。');
  console.log('dsh-jd-price set-cookie - | status | price <京东、淘宝或天猫链接 | 分享文案 | 淘口令 | 京东SKU> [--refresh] [--json]');
}

main().catch((error) => {
  console.error(formatError(error));
  process.exitCode = 1;
});
