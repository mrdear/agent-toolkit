# agent-toolkit

个人维护的通用 Agent Skill 和客户端插件合集，每项都可以从 GitHub 单独安装。

## 目录

| 位置 | 用途 |
| --- | --- |
| [`skills/`](skills/) | 通用 Skill，每个子目录包含一个 `SKILL.md`。 |
| [`scripts/link-skills.mjs`](scripts/link-skills.mjs) | 交互式将本地 `skills/` 软链接到 `~/.agents/skills/` 或当前目录 `.agents/skills/`。 |
| [`plugins/deepseek/`](plugins/deepseek/) | DeepSeek Harness 插件，每个子目录是一个独立安装包。 |

新增或调整条目时遵循 [维护约定](AGENTS.md)。

## 安装通用 Skill

在要使用 Skill 的项目根目录执行以下命令。将 `SKILL_NAME` 换成 `skills/` 下的目录名。

```sh
npx skills add mrdear/agent-toolkit --skill SKILL_NAME -a universal
```

Skill 会安装到当前项目的 `.agents/skills/`，DeepSeek Harness 和其他支持该目录的客户端可以从这里加载它。

本地克隆本仓库后，也可以在任意目录运行交互式脚本，将 `skills/` 下的 Skill 软链接到 `~/.agents/skills/` 或当前目录的 `.agents/skills/`：

```sh
/path/to/agent-toolkit/scripts/link-skills.mjs
```

## 安装 DeepSeek Harness 插件

### 京东历史比价

在 DeepSeek 中使用慢慢买网页登录 Cookie 在线查询京东商品的历史最低价和近 90 天走势，支持本机缓存与对话内刷新。[插件说明](plugins/deepseek/dsh-jd-price/README.md)

在桌面端打开 **插件 → 添加插件**，填入以下地址。

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-jd-price
```

使用 Web 版时，可以通过 CLI 将插件安装到 `web` profile。如果 Web 实例正在运行，重启后即可加载插件。

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-jd-price'
```
