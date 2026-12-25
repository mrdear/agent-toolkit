# 京东、淘宝和天猫历史比价

适用于 DeepSeek Harness。通过慢慢买网页登录 Cookie 查询京东、淘宝和天猫商品的历史最低价和近 90 天走势，支持在对话中跳过缓存刷新。

同一款天猫键盘，普通链接查到商品整体参考价 705 元，保留 `skuId` 后查到选中规格的参考价 529 元。下图节选自两次实际查价，价格以查询时为准。

![同一款键盘的商品整体参考价与指定规格参考价](screenshots/price-compare.png)

## 安装

在 DeepSeek Harness 的 **插件 → 添加插件** 中填入以下地址。

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-jd-price
```

Web 版也可以通过 CLI 安装到当前 profile。

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-jd-price'
```

## 填写或更新 Cookie

在 DeepSeek Harness 的「插件」页面找到 `jd-price-v2`，打开配置表单，在 `cookie` 字段填写自己的慢慢买网页登录 Cookie，保存后立即生效。设置表单会遮蔽这个字段。

也可以在 DeepSeek 中说「把我提供的慢慢买 Cookie 更新到比价插件」。DeepSeek 调用 `price_compare_auth` 的 `set-cookie` 操作，覆盖当前 profile 的同一字段。工具只回复保存结果。直接粘贴到对话的 Cookie 会出现在该条消息中。

让 DeepSeek「查看比价插件的 Cookie 状态」可查看配置来源。插件优先读取当前 profile，其次是 `MMB_COOKIE` 环境变量，再次是 `$DSH_HOME/price-compare/credentials.json` 中的 `cookie`。未设置 `DSH_HOME` 时使用 `~/.dsh`。

## 查询与刷新历史价

在 DeepSeek 对话中发送商品信息，插件调用 `price_compare` 查价。结果默认在本机缓存 30 分钟。

- 京东支持商品链接、短链和纯数字 SKU。
- 淘宝和天猫支持商品链接、`e.tb.cn` 或 `m.tb.cn` 短链、分享文案和淘口令。分享文案优先使用链接。口令查价请核对返回的商品名，口令失效时改发详情页链接。
- 查询特定规格时，请保留详情页链接中的 `skuId`。插件按商品和规格分别缓存。慢慢买没有收录该规格时会明确提示。去掉 `skuId` 可查商品整体参考价。

在同一对话中说「刷新」，插件会复用上一件商品的链接，跳过本机缓存重新在线查询并在成功后更新缓存。

从本地检出目录使用 CLI 时可执行以下命令。

```sh
cd plugins/deepseek/dsh-jd-price
node bin/cli.mjs set-cookie - < /path/to/private-cookie.txt
node bin/cli.mjs status
node bin/cli.mjs price 100012043978
node bin/cli.mjs price 100012043978 --refresh
node bin/cli.mjs price 'https://item.taobao.com/item.htm?id=727772754422'
node bin/cli.mjs price 'https://detail.tmall.com/item.htm?id=765103070787&skuId=5431751030696' --json
```
