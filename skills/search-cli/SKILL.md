---
name: search-cli
description: "用 search-cli 联网搜索与抓取网页，查询 X/Twitter 动态、长文、媒体、讨论、关注关系和趋势，搜索 Hacker News（HN）与 V2EX 话题和回复，读取 60s 热榜、日报和 AI 新闻，或安装和配置 @lynq-cli/search-cli。"
---

# 查到能回答问题的原文

查 X 动态或讨论用 `fxtwitter`，查社区帖子和回复用 `hn` 或 `v2ex`，查中文热榜和简报用 `60s`。有明确网址就用 `fetch` 读正文。需要找来源时先用 `search`，再打开最可能回答问题的原文。优先找一手资料，核对日期、版本和适用范围。证据足够就停，把来源链接放在对应结论旁。

## 安装与检查

首次使用或换机后，先用 `command -v search-cli` 查找命令。已有命令且 `search-cli --help` 能显示帮助时，直接使用。

长期使用时，建议通过 Node.js 18+ 和 npm 全局安装。保留 npm 的可选依赖，安装器会按平台选择预编译程序。

```sh
npm install -g @lynq-cli/search-cli
search-cli --help
```

临时使用时，可用 `npx` 直接运行查询或抓取。

```sh
npx -y @lynq-cli/search-cli search --limit 5 "site:go.dev Go release notes"
npx -y @lynq-cli/search-cli fetch "https://go.dev/doc/"
```

已有完整仓库和 Go 1.24+ 时，也可以从仓库根目录构建。后续在构建目录下用 `./search-cli` 运行。

```sh
cd cli/search-cli
go build -o search-cli ./cmd/search-cli
./search-cli --help
```

## 搜索与抓取

```sh
search-cli search --limit 5 "site:go.dev Go release notes"
search-cli fetch "https://go.dev/doc/"
```

用搜索摘要筛选来源。遇到登录提示、空页或正文截断，先确认抓到了哪一段，再决定是否换来源。回答只覆盖能核实的内容。用户要求抓取 Markdown 时，按要求保留正文结构。

## 查询 X / Twitter

用 `search-cli fxtwitter --help` 查看渠道命令。若本机版本低于 0.1.3，可用 `npx -y @lynq-cli/search-cli@latest fxtwitter` 加相同参数临时运行。渠道命令只请求 FxTwitter，免 Key，失败时直接报告错误。

```sh
search-cli fxtwitter timeline dotey --since 24h --limit 20 --format json
search-cli fxtwitter articles dotey
search-cli fxtwitter media dotey
search-cli fxtwitter conversation "https://x.com/dotey/status/2134778081307173318" --sort latest
search-cli fxtwitter trends
search-cli fxtwitter profile dotey
search-cli fxtwitter followers dotey
search-cli fxtwitter following dotey
```

- 查看近期动态时用 `timeline`，包含回复。`--since` 指定相对时长，如 `30m`、`24h`。列表只查一页，默认最多 20 条。多次查询时按帖子 ID 去重。
- `articles` 提供标题和摘要。读全文时将结果的帖子 `url` 交给 `fetch`。
- `conversation` 默认按点赞排序，追踪新回复用 `--sort latest`。JSON 的 `thread` 是原帖所在的对话串，`items` 是回复，`--limit` 只限制回复。
- 用关键词找 X 帖子时，可用 `search` 加 `site:x.com` 查公开网页索引，再核对原帖和日期。索引可能漏掉新帖。

## 查询社区、热榜与新闻

`hn`、`v2ex` 和 `60s` 从 0.1.4 开始提供，免 Key，独立于通用搜索和抓取。若 `search-cli --help` 未列出所需渠道，把命令开头换成 `npx -y @lynq-cli/search-cli@latest`。默认 Markdown，按需加 `--format json`、`--timeout 30s`、`--limit 20`。每次取一页，最多 100 条，60s 热榜最多 50 条。

### Hacker News

```sh
search-cli hn search "Claude Code" --since 168h --min-points 10 --min-comments 5
search-cli hn comments "OpenAI" --since 24h
search-cli hn top
search-cli hn thread 51027595 --format json
search-cli hn user pg
```

用 `search` 按相关性找帖子，`comments` 按时间倒序搜评论，`top` 看首页，`user` 查资料和近期活动。帖子、评论搜索和用户动态可用 `--since` 限定时间。用帖子 `id` 或评论的 `story_id` 读取 `thread`，用 `parent_id` 对应父评论。引用讨论用 `url`，引用外部原文用 `source_url`。

### V2EX

```sh
search-cli v2ex search "Codex"
search-cli v2ex hot
search-cli v2ex latest
search-cli v2ex node programmer
search-cli v2ex topic 1267675 --format json
```

关键词搜索使用 SOV2EX 第三方索引。查最新动态、节点和主题详情走 V2EX 官方接口。节点用短名，主题用数字 ID。`v2ex topic` 和 `hn thread` 的 JSON 中，`post` 是原帖，`items` 是回复，`--limit` 只限制回复。

### 60s

```sh
search-cli 60s hot zhihu
search-cli 60s hot weibo
search-cli 60s hot douyin
search-cli 60s hot bilibili
search-cli 60s news
search-cli 60s news ai
```

按需选择知乎、微博、抖音或 B 站热榜。用 `news` 读每日简报，`news ai` 读 AI 新闻，核对返回的 `date` 和来源链接。公共实例仅供开发调试，遇到限流或上游错误时报告具体渠道和状态码。长期使用可将 `SEARCH_CLI_60S_BASE_URL` 设为自建实例根地址，不含 `/v3`。

## 选引擎

选项放在查询词或 URL 前。默认输出 Markdown，供程序处理时加 `--format json`。用 `--timeout 30s` 设置超时。

- 省略 `-e` 时优先用已配置的可用引擎，`-e auto` 则从内置顺序开始。两种方式遇到错误或空结果都会尝试下一个可用引擎。指定具体引擎时只用该引擎。
- 搜索支持 `keenable`、`jina`、`exa`、`firecrawl`、`markdownnew`、`tavily`。抓取支持 `fxtwitter`、`keenable`、`jina`、`firecrawl`、`markdownnew`、`local`。
- `fetch -e auto` 遇到 `x.com` 或 `twitter.com` 的 `/status/<id>` 链接时优先用 `fxtwitter`。抓取 X Article 时使用发布文章的帖子链接。
- 自动抓取可能把网址交给外部服务。需要本机直连时用 `search-cli fetch -e local "https://example.com"`。

## 配置与凭据

排查配置时，用 `search-cli config show` 看生效值和来源，`search-cli config path` 查路径，`search-cli config get fetchEngine` 查单项。可先用免 Key 引擎。只有用户要求时才改配置，凭据通过本机变量传入，输出保持脱敏。

默认写入 `~/.search-cli/config.json`。只为当前目录设置抓取偏好，可用 `search-cli config set --local fetchEngine local`。删除这项偏好用 `search-cli config unset --local fetchEngine`。

读取时 `./.search-cli/config.json` 覆盖全局同名字段。`SEARCH_CLI_CONFIG` 可指定单个文件取代这两层。引擎和凭据的环境变量优先级更高。

`engine` 控制搜索偏好，`fetchEngine` 控制抓取偏好。引擎配置包括 `<engine>.enabled`、`<engine>.baseURL` 和 `<engine>.apiKey`。

换机后按需在新环境配置 `SEARCH_CLI_ENGINE`、`SEARCH_CLI_FETCH_ENGINE`、`<ENGINE>_BASE_URL` 和 `<ENGINE>_API_KEY`。例如 Jina 可读取 `JINA_API_KEY`，多个 Key 用逗号分隔。密钥留在运行环境中，迁移 Skill 时只复制 Skill 目录。
