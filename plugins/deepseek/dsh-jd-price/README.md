# 京东历史比价

适用于 DeepSeek Harness。通过慢慢买网页登录 Cookie 查询京东商品历史最低价、近 90 天走势，并支持在对话中跳过缓存刷新。

## 安装

在 DeepSeek Harness 的 **插件 → 添加插件** 中填入以下地址，将 `OWNER` 替换为这个仓库的 GitHub 用户名或组织名。

```text
github:OWNER/agent-toolkit#path:/plugins/deepseek/dsh-jd-price
```

Web 版也可以通过 CLI 安装到当前 profile。

```sh
dsh plugin --profile web add 'github:OWNER/agent-toolkit#path:/plugins/deepseek/dsh-jd-price'
```

## 填写或更新 Cookie

在 DeepSeek Harness 的「插件」页面找到 `jd-price-v2`，打开配置表单，在 `cookie` 字段填写自己的慢慢买网页登录 Cookie，保存后立即生效。设置表单会遮蔽这个字段。

也可以在 DeepSeek 中说「把我提供的慢慢买 Cookie 更新到比价插件」。DeepSeek 调用 `price_compare_auth` 的 `set-cookie` 操作，覆盖当前 profile 的同一字段。工具只回复保存结果。直接粘贴到对话的 Cookie 会出现在该条消息中。

让 DeepSeek「查看比价插件的 Cookie 状态」可查看配置来源。插件优先读取当前 profile，其次是 `MMB_COOKIE` 环境变量，再次是 `$DSH_HOME/price-compare/credentials.json` 中的 `cookie`。未设置 `DSH_HOME` 时使用 `~/.dsh`。

## 查询与刷新历史价

在 DeepSeek 对话中发送京东商品链接、短链或 SKU，插件在线查询慢慢买历史最低价和价格走势，并写入本机缓存（默认有效期 30 分钟）。

在同一对话中说「刷新」，插件会复用上一件商品的链接，跳过本机缓存重新在线查询并在成功后更新缓存。

从本地检出目录使用 CLI 时可执行以下命令。

```sh
cd plugins/deepseek/dsh-jd-price
node bin/cli.mjs set-cookie - < /path/to/private-cookie.txt
node bin/cli.mjs status
node bin/cli.mjs price 100012043978
node bin/cli.mjs price 100012043978 --refresh
```
