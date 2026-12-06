---
name: search-cli
description: "Use search-cli for multi-engine web search, Markdown-first webpage fetching, CLI installation, and API key configuration. Use when searching live web info (news, docs, X.com, financial updates), reading a URL as clean Markdown, or installing and configuring @lynq-cli/search-cli."
---

# search-cli

使用 `search-cli` 完成联网搜索与网页正文抓取。默认返回 Markdown，内置多引擎 `auto` 路由与自动 fallback（接口报错或返回空结果时自动切换下一个可用引擎）。

## 安装与检查

执行前先检查命令是否已安装：

```sh
command -v search-cli
```

未安装时优先全局安装（Node.js >= 18，按当前平台自动拉取预编译二进制）：

```sh
npm install -g @lynq-cli/search-cli
```

不方便全局安装时，可直接用 `npx` 免安装运行：

```sh
npx -y @lynq-cli/search-cli search "golang generics"
npx -y @lynq-cli/search-cli fetch "https://go.dev/doc/"
```

已有本仓库源码且安装 Go 时，也可本地构建：

```sh
cd cli/search-cli && go build -o search-cli ./cmd/search-cli
```

## 常用命令

### 1. 联网搜索（`search`）

```sh
search-cli search [flags] <query>
```

常用参数：
- `-e, --engine <name>`：指定引擎（默认 `auto`）。显式指定时仅使用该引擎，不触发 fallback。
- `--limit <n>`：最大结果条数（默认 `10`）。
- `--format <markdown|json>`：输出格式（默认 `markdown`）。
- `--timeout <duration>`：请求超时时间（默认 `30s`）。

默认 `auto` 顺序：`keenable → jina → exa → firecrawl → markdownnew → tavily`。

示例：

```sh
search-cli search "NVDA earnings latest"
search-cli search --limit 5 "site:x.com openai"
search-cli search -e exa --format json "golang 1.24 release notes"
```

### 2. 网页抓取（`fetch`）

```sh
search-cli fetch [flags] <url>
```

常用参数：
- `-e, --engine <name>`：指定引擎（默认 `auto`）。显式指定时不触发 fallback。
- `--format <markdown|json>`：输出格式（默认 `markdown`）。
- `--timeout <duration>`：请求超时时间（默认 `30s`）。

默认 `auto` 顺序：`keenable → jina → firecrawl → markdownnew → local`。
别名：`markdown.new` 等价于 `markdownnew`；`http` / `direct` 等价于 `local`。

示例：

```sh
search-cli fetch "https://go.dev/doc/"
search-cli fetch -e local "https://example.com"
search-cli fetch --format json "https://go.dev/doc/"
```

### 3. 配置与凭据管理（`config`）

无 API Key 时，免 Key 引擎（`keenable`、`markdownnew`、`jina` 抓取、`local`）即可开箱使用；配置 Key 后可启用更多引擎或提升额度。

```sh
# 查看当前生效配置、路径与各引擎可用状态（Key 自动脱敏）
search-cli config show
search-cli config path

# 写入配置：默认写入 ~/.search-cli/config.json（--global）
search-cli config set jina.apiKey <key>
search-cli config set engine auto
search-cli config set fetchEngine auto

# 写入当前目录 ./.search-cli/config.json（适合虚拟环境/容器持久化目录）
search-cli config set --local tavily.apiKey <key>

# 查询与删除
search-cli config get tavily.apiKey
search-cli config unset --local tavily.apiKey
```

配置加载优先级（低 → 高）：
1. `~/.search-cli/config.json`（`--global`）
2. `./.search-cli/config.json`（`--local`）
3. 环境变量（`SEARCH_CLI_ENGINE`、`SEARCH_CLI_FETCH_ENGINE`、`<ENGINE>_API_KEY`、`<ENGINE>_BASE_URL`；设置 `SEARCH_CLI_CONFIG` 时作为单文件覆盖）

支持的键：
- `engine`、`fetchEngine`
- `<engine>.apiKey`（支持逗号分隔多个 Key，遇到认证/限流/额度错误自动轮换）
- `<engine>.baseURL`
- `<engine>.enabled`（`true` / `false`，含 `local.enabled`）

## 使用建议

- 优先使用默认 `auto` 和默认 `markdown` 输出；仅在需要脚本解析时切换 `--format json`。
- 需要 AI 汇总答案时可指定 `-e tavily`（需配置 Key）；静态网页或极速兜底可用 `-e markdownnew` 或 `-e local`。
- 重 JS/SPA 页面（如 X.com、实时快讯页）直接使用默认 `auto`（优先 `keenable` / `jina`）。
- 在 Git 仓库内使用 `--local` 保存 Key 时，避免将 `./.search-cli/` 提交到版本控制。
