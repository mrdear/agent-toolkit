---
name: summary
description: "用户需要一页纸、单页决策稿或 one-pager 时，将已明确的决定、方案或会议结论排成一页 A4，交付 HTML 和 PDF。"
metadata:
  version: "1.0.0"
---

# 把决定留在一页纸上

让没参加讨论的人读完也能回答三个问题。定了什么？为什么这么定？接下来做什么？

用户只要“用三句话总结”这类对话摘要时，直接在聊天中回答。

## 安装与检查

迁移时带上整个 `summary/`，包括 `assets/`、`scripts/` 和 `references/`。生成 PDF 需要 Python 3.10+、Pango、WeasyPrint 和 pypdf。已有可用环境时直接复用。

在 macOS 上可用 `brew install python pango` 补齐系统依赖。其他平台的安装方法和中文字体恢复步骤见[系统依赖与字体](references/production.md#dependencies)。首次安装时，在 Skill 目录外创建独立的 Python 环境。

```sh
python3 -m venv "$HOME/.venvs/agent-toolkit-summary"
. "$HOME/.venvs/agent-toolkit-summary/bin/activate"
python3 -m pip install weasyprint pypdf
python3 -c 'from weasyprint import HTML; from pypdf import PdfReader'
```

换到新终端后，重新执行上面的激活命令，或用 `"$HOME/.venvs/agent-toolkit-summary/bin/python"` 替换构建命令中的 `python3`。

## 先选内容

以原始材料为准，保留最有力的依据、接受的代价和可能改变结论的前提。“先试用两周”只代表同意试用。材料里有多个互斥方案且没有定论时，先问要记录哪一个。

只写有出处的数字、日期和负责人。非必要的空栏目直接删掉，影响行动的缺口用 `[缺口: …]` 或 `[GAP: …]` 标明。要引用会变化的外部事实时，先核对来源。组织材料时可参考[写作指南](references/writing.md)。

## 排版与交付

1. 按成稿语言选[中文、日文或混排模板](assets/templates/one-pager.html)或[英文模板](assets/templates/one-pager-en.html)。复制到交付目录，在副本中填好正文和元数据。按副本位置修正字体的相对路径，使其指向本 Skill 的 `assets/fonts/`。调整版式时看[设计规范](references/design.md)。
2. 图能让关系更清楚时，按[图表指南](references/diagrams.md)从 `assets/diagrams/` 选图，将填好的 SVG 嵌入正文的 `<figure>`。图注写出结论，重绘他人图表时标注“示意重绘”或“Schematic redrawn”。
3. 在本 Skill 目录运行下方命令，传入**已填好的 HTML 文件**。脚本检查占位符和实际页数，成功后在原文件旁写出同名 PDF。

```sh
python3 scripts/build.py "/path/to/decision.html"
```

打开本次生成的 PDF，确认只有一页 A4，文字、图例和图注清晰完整。溢出时先删重复或较弱的论据，再重新生成。依赖和排版问题见[制作说明](references/production.md)。

交付 HTML 和 PDF 链接，用一句话点明记录的决定。构建失败时说明具体阻塞，只交付本次实际生成的文件。
