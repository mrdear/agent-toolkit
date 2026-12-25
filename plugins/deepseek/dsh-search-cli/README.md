# search-cli 联网搜索与抓取

适用于 DeepSeek Harness。内置 `@lynq-cli/search-cli` 依赖，安装插件后即可直接在对话中调用多引擎联网搜索与网页 Markdown 抓取，免 Key 开箱可用。

试着问「在 go.dev 搜索 Go 的发布说明，打开第一条结果，列出文档章节」。下图节选了搜索工具返回的链接和抓取工具提取的 Markdown 标题。

![搜索 Go 官方发布说明并抓取第一条结果的 Markdown 标题](screenshots/search-fetch.png)

## 安装

在 DeepSeek Harness 的 **插件 → 添加插件** 中填入以下地址：

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-search-cli
```

Web 版也可以通过 CLI 安装到当前 profile：

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-search-cli'
```

## 注册的工具

- `search_cli_search`：多引擎联网搜索，返回 Markdown 结果。默认 `auto` 按 `keenable → jina → exa → firecrawl → markdownnew → tavily` 自动 fallback，也可在调用时指定 `engine`、`limit` 和 `timeoutSeconds`。
- `search_cli_fetch`：网页正文抓取，返回干净的 Markdown。默认 `auto` 按 `keenable → jina → firecrawl → markdownnew → local` 自动 fallback，也可指定 `engine` 和 `timeoutSeconds`。

## 插件配置

在 DeepSeek Harness 的「插件」页面找到 `search-cli`，按需调整配置项（修改后立即生效）：

- `engine` / `fetchEngine`：默认搜索与抓取引擎，默认均为 `auto`。
- `defaultLimit`：默认搜索返回条数（默认 `10`）。
- `timeoutSeconds`：单次请求超时时间，单位秒（默认 `30`）。
- `keenableApiKey`、`jinaApiKey`、`exaApiKey`、`firecrawlApiKey`、`tavilyApiKey`：可选 API Key，支持逗号分隔多个 Key 自动轮换。全部留空时可直接使用免 Key 引擎，或自动沿用本机 `~/.search-cli/config.json`、`./.search-cli/config.json` 与系统环境变量中的凭据。
