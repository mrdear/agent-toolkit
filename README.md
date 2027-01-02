# agent-toolkit

[![skills.sh](https://skills.sh/b/mrdear/agent-toolkit)](https://skills.sh/mrdear/agent-toolkit)

个人维护的通用 Agent Skill 和客户端插件合集，每项都可以从 GitHub 单独安装。

## 目录

| 位置 | 用途 |
| --- | --- |
| [`skills/`](skills/) | 通用 Skill，每个子目录包含一个 `SKILL.md`。 |
| [`scripts/link-skills.mjs`](scripts/link-skills.mjs) | 交互式将本地 `skills/` 软链接到 `~/.agents/skills/` 或当前目录 `.agents/skills/`。 |
| [`plugins/codex-claude/tern/`](plugins/codex-claude/tern/) | [Tern（雁回）](#tern) 让 Codex 和 Claude Code 操作 7 款 Mac 应用。可整包安装，也可按应用单独安装。 |
| [`plugins/deepseek/`](plugins/deepseek/) | DeepSeek Harness 插件，可独立安装[京东、淘宝和天猫历史比价](plugins/deepseek/dsh-jd-price/)、[search-cli 联网搜索与抓取](plugins/deepseek/dsh-search-cli/)和[视频下载](plugins/deepseek/dsh-video-download/)。 |
| [`cli/search-cli/`](cli/search-cli/) | Go 命令行工具，支持网页搜索、正文抓取及 FxTwitter、Hacker News、V2EX、60s 渠道查询，默认输出 Markdown。 |

新增或调整条目时遵循 [维护约定](AGENTS.md)。

## Tern

让 Agent 帮你处理 Mac 上的日常事务。比如直接问「帮我看看明天下午日历上有没有连续一小时的空档」，或是「找出这周收到的发票邮件，把 PDF 附件存到下载目录」。

[Tern（雁回）官网](https://tern.mrdear.cn/zh/?utm_source=github) · [直接下载 Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=github) · 适用于 Apple 芯片和 macOS 14 及以上版本

7 款应用的 113 条命令均可免费使用，无需注册 Tern 账号。Pro 提供逐条命令的权限开关和本机加密操作记录。播放 Apple Music 在线曲库需要 Apple Music 订阅。

### 安装插件

在 Mac 终端中选用对应客户端的一组命令，一次安装全部 7 个 Skill。

**[Codex](https://developers.openai.com/plugins/build/plugins)**

```sh
codex plugin marketplace add mrdear/agent-toolkit
codex plugin add tern@mrdear-agent-toolkit
```

**[Claude Code](https://code.claude.com/docs/en/plugins/create-marketplace)**

```sh
claude plugin marketplace add mrdear/agent-toolkit
claude plugin install tern@mrdear-agent-toolkit
```

### 第一次使用

1. 在这台 Mac 上新开一个 Agent 会话，直接说出需求。缺少对应工具时，Agent 会给出下载链接和安装步骤。
2. 打开 [Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=github)，将 Tern 拖到「应用程序」并打开。已经安装可以跳过这一步。
3. 在 Tern 中选择要用的应用，例如「日历」。在「Agent 工具」里只勾选「命令行工具」，点击「安装 CLI」。插件已包含 Skill，无需重复安装。
4. 在「访问权限」里按需授权，回到会话告诉 Agent「已装好，继续」。

### 按应用单独安装

如果只需要其中几个应用，支持 `.agents/skills/` 的客户端可以在项目目录按下表安装，随后按上面的步骤配置对应的命令行工具。已安装 Tern 插件的用户可以跳过本节。

| Skill | 可以让 Agent 做什么 | 安装命令 |
| --- | --- | --- |
| [tern-calendar](plugins/codex-claude/tern/skills/tern-calendar/SKILL.md) | 查日程空档、安排会议、设置农历生日。 | `npx skills add mrdear/agent-toolkit --skill tern-calendar -a universal` |
| [tern-reminders](plugins/codex-claude/tern/skills/tern-reminders/SKILL.md) | 整理待办、设置重复提醒、批量创建任务。 | `npx skills add mrdear/agent-toolkit --skill tern-reminders -a universal` |
| [tern-notes](plugins/codex-claude/tern/skills/tern-notes/SKILL.md) | 搜索和撰写备忘录、整理文件夹、添加附件。 | `npx skills add mrdear/agent-toolkit --skill tern-notes -a universal` |
| [tern-mail](plugins/codex-claude/tern/skills/tern-mail/SKILL.md) | 查找邮件、保存附件、起草回复。 | `npx skills add mrdear/agent-toolkit --skill tern-mail -a universal` |
| [tern-photos](plugins/codex-claude/tern/skills/tern-photos/SKILL.md) | 按内容筛选照片、导出原片、整理相簿。 | `npx skills add mrdear/agent-toolkit --skill tern-photos -a universal` |
| [tern-maps](plugins/codex-claude/tern/skills/tern-maps/SKILL.md) | 查找附近地点、估算通勤时间和出发时间。 | `npx skills add mrdear/agent-toolkit --skill tern-maps -a universal` |
| [tern-music](plugins/codex-claude/tern/skills/tern-music/SKILL.md) | 在 Apple Music 点歌、控制播放、整理歌单。 | `npx skills add mrdear/agent-toolkit --skill tern-music -a universal` |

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
