# agent-toolkit

个人维护的通用 Agent Skill 和客户端插件合集，每项都可以从 GitHub 单独安装。

## 目录

| 位置 | 用途 |
| --- | --- |
| [`skills/`](skills/) | 通用 Skill，每个子目录包含一个 `SKILL.md`。 |
| [`scripts/link-skills.mjs`](scripts/link-skills.mjs) | 交互式将本地 `skills/` 软链接到 `~/.agents/skills/` 或当前目录 `.agents/skills/`。 |
| [`plugins/deepseek/`](plugins/deepseek/) | DeepSeek Harness 插件，可独立安装[京东、淘宝和天猫历史比价](plugins/deepseek/dsh-jd-price/)、[search-cli 联网搜索与抓取](plugins/deepseek/dsh-search-cli/)和[视频下载](plugins/deepseek/dsh-video-download/)。 |
| [`cli/search-cli/`](cli/search-cli/) | Go 命令行工具，支持网页搜索、正文抓取及 FxTwitter、Hacker News、V2EX、60s 渠道查询，默认输出 Markdown。 |

新增或调整条目时遵循 [维护约定](AGENTS.md)。

## 安装通用 Skill

在目标项目根目录按需执行对应的安装命令。

| Skill | 用途 | 安装命令 |
| --- | --- | --- |
| [think](skills/think/SKILL.md) | 梳理想法、比较方案，把讨论收敛成决策和实施计划。 | `npx skills add mrdear/agent-toolkit --skill think -a universal` |
| [write](skills/write/SKILL.md) | 审阅和改写中英文技术文章，可点评单段，也可按要求逐段详审全文。 | `npx skills add mrdear/agent-toolkit --skill write -a universal` |
| [summary](skills/summary/SKILL.md) | 将已经确定的决策或方案整理成一页 A4 文档，支持图表和 PDF。 | `npx skills add mrdear/agent-toolkit --skill summary -a universal` |
| [refactor](skills/refactor/SKILL.md) | 按指定范围重构，或处理当前改动中具体的命名、重复和职责边界问题。 | `npx skills add mrdear/agent-toolkit --skill refactor -a universal` |
| [ui-motion](skills/ui-motion/SKILL.md) | 为 React + shadcn/ui 设计和实现交互动效，从按钮反馈、选中背景滑移到列表重排和跨组件转场。 | `npx skills add mrdear/agent-toolkit --skill ui-motion -a universal` |
| [search-cli](skills/search-cli/SKILL.md) | 使用 `search-cli` 搜索和抓取网页、查询 X 动态、HN 和 V2EX 讨论、60s 热榜与新闻，管理安装与凭据。 | `npx skills add mrdear/agent-toolkit --skill search-cli -a universal` |

Skill 会安装到当前项目的 `.agents/skills/`，DeepSeek Harness 和其他支持该目录的客户端可以从这里加载它。

换机器时，可以重新执行上面的安装命令。手动迁移全局 Skill 时，将仓库里的整个 `skills/<name>/` 复制到新机器的 `~/.agents/skills/<name>/`，带上案例、参考资料、脚本和素材。使用软链接时，在新机器上运行下方脚本重建链接。

`think`、`write`、`refactor` 和 `ui-motion` 复制后即可使用。另两个 Skill 的运行环境按需准备。见 [search-cli 安装说明](skills/search-cli/SKILL.md#安装与检查)和 [summary 渲染环境](skills/summary/SKILL.md#安装与检查)。

本地克隆本仓库后，也可以在任意目录运行交互式脚本，将 `skills/` 下的 Skill 软链接到 `~/.agents/skills/` 或当前目录的 `.agents/skills/`：

```sh
/path/to/agent-toolkit/scripts/link-skills.mjs
```

## 安装 DeepSeek Harness 插件

### 京东、淘宝和天猫历史比价

在 DeepSeek 中使用慢慢买网页登录 Cookie 查询京东、淘宝和天猫商品的历史最低价和近 90 天走势，支持指定规格、淘口令、本机缓存与对话内刷新。[插件说明](plugins/deepseek/dsh-jd-price/README.md)

在桌面端打开 **插件 → 添加插件**，填入以下地址。

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-jd-price
```

使用 Web 版时，可以通过 CLI 将插件安装到 `web` profile。如果 Web 实例正在运行，重启后即可加载插件。

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-jd-price'
```

### search-cli 联网搜索与抓取

在 DeepSeek 中通过 `@lynq-cli/search-cli` 提供多引擎联网搜索与网页 Markdown 抓取，默认 `auto` 自动 fallback，免 Key 开箱可用，也支持在插件设置中配置各引擎 API Key。[插件说明](plugins/deepseek/dsh-search-cli/README.md)

在桌面端打开 **插件 → 添加插件**，填入以下地址。

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-search-cli
```

使用 Web 版时，可以通过 CLI 将插件安装到 `web` profile。

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-search-cli'
```

### 视频下载

在 DeepSeek 中查看 YouTube、哔哩哔哩、X 等视频的清晰度和字幕，下载视频、提取 MP3 或保存 SRT 字幕。运行 Harness 的主机需安装 `yt-dlp` 和 FFmpeg。[插件说明](plugins/deepseek/dsh-video-download/README.md)

在桌面端打开 **插件 → 添加插件**，填入以下地址。

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-video-download
```

使用 Web 版时，可以通过 CLI 将插件安装到 `web` profile。

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-video-download'
```

## CLI 工具

### search-cli

基于 Go 的命令行工具，默认输出 Markdown。`search` 搜索网页，`fetch` 抓取正文并自动识别 X 帖子和长文。`fxtwitter` 可单独查询账号动态、文章、媒体、讨论、趋势、资料和关注关系。`hn` 和 `v2ex` 查询社区话题与回复，`60s` 读取热榜、日报和 AI 新闻。[使用说明](cli/search-cli/README.md)

```sh
npm install -g @lynq-cli/search-cli
# 或本地源码构建
cd cli/search-cli && go build -o search-cli ./cmd/search-cli
```
