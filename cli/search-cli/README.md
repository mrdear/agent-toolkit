# search-cli

基于 Go 的命令行工具，提供网页搜索 `search`、正文抓取 `fetch`、独立渠道 `fxtwitter`、`hn`、`v2ex`、`60s` 和配置管理 `config`，默认输出 Markdown。

## 目录结构

```text
cli/search-cli/
├── go.mod
├── cmd/search-cli/main.go        # 程序入口
└── internal/
    ├── cli/                      # 子命令分发与参数解析
    ├── config/                   # 多目录配置文件 (~/.search-cli 与 ./.search-cli) 与环境变量
    ├── search/                   # 多搜索引擎接入、auto 路由与自动 fallback
    ├── fetch/                    # 多引擎网页抓取、auto 路由与独立渠道查询
    └── output/                   # 输出格式化（默认 markdown，支持 json）
```

## 搜索引擎

`search` 默认使用 `auto` 模式，按以下顺序自动跳过不可用引擎并在失败时自动 fallback：

| 引擎 | 默认是否免 Key | 环境变量 |
| --- | --- | --- |
| `keenable` | 是（也可配置 Key 提升额度） | `KEENABLE_API_KEY` / `KEENABLE_BASE_URL` |
| `jina` | 否（需配置 Key） | `JINA_API_KEY` / `JINA_BASE_URL` |
| `exa` | 否（需配置 Key） | `EXA_API_KEY` / `EXA_BASE_URL` |
| `firecrawl` | 是（也可配置 Key 提升额度） | `FIRECRAWL_API_KEY` / `FIRECRAWL_BASE_URL` |
| `markdownnew` | 是（别名 `markdown.new`） | `MARKDOWNNEW_BASE_URL` |
| `tavily` | 否（需配置 Key） | `TAVILY_API_KEY` / `TAVILY_BASE_URL` |

## 抓取引擎

`fetch` 同样默认使用 `auto` 模式（优先读取 `fetchEngine`，未设置时若 `engine` 支持抓取则优先使用），按以下顺序自动 fallback，复用同名引擎的 Key 与 `baseURL` 配置：

| 引擎 | 说明 | 默认是否免 Key |
| --- | --- | --- |
| `fxtwitter` | 仅匹配 `x.com` 和 `twitter.com` 的 `/status/<id>` 帖子链接，提取正文、图片和 X Article（`FXTWITTER_BASE_URL`） | 是 |
| `keenable` | 云端阅读器抓取（`/v1/fetch/public` 或 `/v1/fetch`） | 是（也可配置 Key） |
| `jina` | Jina Reader 抓取（`r.jina.ai`） | 是（也可配置 Key 提升额度） |
| `firecrawl` | 云端浏览器渲染抓取（`/v2/scrape`），适合 JS 渲染页面 | 是（也可配置 Key） |
| `markdownnew` | Cloudflare 三级 Markdown 转换抓取（`markdown.new`，别名 `markdown.new`） | 是 |
| `local` | 内置直连 HTTP 抓取与 HTML 正文提取兜底（别名 `http` / `direct`） | 是（零配置） |

支持为单个引擎配置多个逗号分隔的 API Key，遇到认证/限流/额度错误时自动轮换。显式通过 `--engine` / `-e` 指定具体引擎时，严格仅使用该引擎，不触发 fallback。

## 安装与使用

```sh
npm install -g @lynq-cli/search-cli
# 或免安装直接运行
npx @lynq-cli/search-cli search "golang generics"
```

## FxTwitter 渠道

`search-cli fxtwitter` 仅请求 FxTwitter，复用 `fxtwitter.baseURL` 和 `FXTWITTER_BASE_URL`，出错时直接返回。账号名可以带 `@`。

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

- `timeline` 包含回复。`--since` 按相对时长筛选，如 `30m`、`24h`，没有更新时 JSON 返回空的 `items`。
- `articles` 返回标题、摘要和帖子链接，阅读完整长文用 `search-cli fetch <帖子链接>`。
- `conversation` 的 `--sort` 可选 `likes`（默认）和 `latest`。JSON 中的 `thread` 是对话串，`items` 是回复，`--limit` 只限制回复。
- 列表只请求一页，`--limit` 默认 20，最多 100 条，`trends` 最多 50 条。所有命令支持 `--format markdown|json` 和 `--timeout 30s`。

## Hacker News、V2EX 和 60s

三个渠道免 Key，独立于 `search` 和 `fetch` 的自动路由。支持 `--format markdown|json`、`--timeout 30s` 和 `--limit 20`。每次只取一页，最多 100 条，60s 热榜最多 50 条。`hn thread` 和 `v2ex topic` 的 JSON 用 `post` 保存原帖，`items` 保存回复，`--limit` 只限制回复。

### Hacker News

`hn` 使用 [HN Search API](https://hn.algolia.com/api)。帖子按相关性排序，评论和用户动态按时间倒序。用 `--since 24h` 限定时间范围，帖子还可以限定最低分数和评论数。`top` 读取首页，`thread` 按回复层级展开，保留 `parent_id`。

```sh
search-cli hn search "Claude Code" --since 168h --min-points 10 --min-comments 5
search-cli hn comments "OpenAI" --since 24h
search-cli hn top
search-cli hn thread 51027595 --limit 10 --format json
search-cli hn user pg
```

### V2EX

`v2ex search` 使用 [SOV2EX](https://www.sov2ex.com/) 的第三方索引，按发布时间倒序返回。热门、最新、节点、主题和回复通过 [V2EX 官方 API](https://www.v2ex.com/p/7v9tec53) 读取。节点使用短名，主题使用数字 ID。

```sh
search-cli v2ex search "Codex"
search-cli v2ex hot
search-cli v2ex latest
search-cli v2ex node programmer
search-cli v2ex topic 1267675 --limit 10
```

### 60s

`hot` 可查询知乎、微博、抖音和 B 站热榜。`news` 读取每日简报，`news ai` 读取 AI 新闻，日期以返回的 `date` 为准。

```sh
search-cli 60s hot zhihu
search-cli 60s hot weibo
search-cli 60s hot douyin
search-cli 60s hot bilibili
search-cli 60s news
search-cli 60s news ai
```

[60s](https://github.com/vikiboss/60s) 公共实例 `https://60s.viki.moe` 仅供开发调试，可能限流或因上游不可用返回错误。长期使用请部署自己的 v3 实例，将 `SEARCH_CLI_60S_BASE_URL` 设为实例根地址（不含 `/v3`）。

## 构建与运行

```sh
cd cli/search-cli
go build -o search-cli ./cmd/search-cli

# search：默认 auto 自动选择并 fallback（默认 markdown 输出）
./search-cli search "golang generics"
./search-cli search -e keenable --limit 5 "golang generics"
./search-cli search --format json "golang generics"

# fetch：默认 auto 自动选择并 fallback（默认 markdown 输出）
./search-cli fetch "https://go.dev/doc/"
./search-cli fetch -e local "https://go.dev/doc/"
./search-cli fetch --format json "https://go.dev/doc/"

# 管理配置与 API Key（默认写入 ~/.search-cli/config.json，加 --local 写入当前目录 ./.search-cli/config.json，权限 0600）
# 读取时自动按字段合并，优先级：~/.search-cli/config.json < ./.search-cli/config.json < 环境变量（或 SEARCH_CLI_CONFIG 单文件覆盖）
./search-cli config set tavily.apiKey tvly-xxx
./search-cli config set --local tavily.apiKey tvly-xxx
./search-cli config set engine tavily
./search-cli config set fetchEngine keenable
./search-cli config show
./search-cli config show --local
./search-cli config path
./search-cli config unset --local tavily.apiKey
```

## 发布

通过 `.github/workflows/publish-search-cli.yml` 使用仓库 `NPM_TOKEN` 发布 `@lynq-cli/search-cli` 及 5 个平台二进制子包（`darwin-arm64`、`darwin-x64`、`linux-x64`、`linux-arm64`、`win32-x64`）：

- 推送 `search-cli-v*` 标签自动发布（例如 `git tag search-cli-v0.1.0 && git push origin search-cli-v0.1.0`）
- 或在 GitHub Actions 页面手动运行 **Publish search-cli** 并填入版本号
