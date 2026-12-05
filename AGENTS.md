# agent-toolkit 维护约定

## 通用 Skill

- 每个可独立使用的 Skill 放在 `skills/<skill-name>/`。目录名使用小写字母、数字和连字符。
- 入口文件为 `SKILL.md`。YAML 头部的 `name` 与目录名一致，`description` 写明用途和适用场景。
- 脚本、参考资料和素材跟随所属 Skill，按需放在它的 `scripts/`、`references/` 和 `assets/` 中。

## 客户端插件

- 每个插件放在 `plugins/<客户端>/<插件名>/`。DeepSeek Harness 使用 `plugins/deepseek/`，其他客户端与 `deepseek/` 并列。
- 每个 DeepSeek 插件都是独立的 bundle，在自己的 `package.json` 中用 `dsh.bundle.patch` 指向 `./cordis.patch.yml`。
- 将插件运行所需的入口和资源放进同一插件目录。使用 TypeScript 时，一并提交清单或 patch 引用的编译后 JavaScript，让用户可以直接从 GitHub 子目录安装。

## 仓库目录和安装说明

- 新增或改名时，同步更新根目录 `README.md` 中该条目的用途、适用客户端和安装方式。Skill 命令写明具体的 `--skill` 名称，DeepSeek 插件地址写到 `#path:/plugins/deepseek/<插件名>`。
- 首次收录独立的 Agent 预设时，使用 `agents/<客户端>/<预设名>/`。
