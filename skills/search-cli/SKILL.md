---
name: search-cli
description: "用 search-cli 联网查找资料、核对最新信息、把公开网页抓成 Markdown，或安装和配置 @lynq-cli/search-cli 的搜索引擎与 API Key。"
---

# 查到能回答问题的原文

有明确网址就用 `fetch` 读正文。需要找来源时先用 `search`，再打开最可能回答问题的原文。优先找一手资料，核对日期、版本和适用范围。证据足够就停，把来源链接放在对应结论旁。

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
