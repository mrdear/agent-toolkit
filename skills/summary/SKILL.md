---
name: summary
description: "Turn an agreed decision, plan, or meeting conclusion into a one-page A4 brief in HTML and PDF. Use when the user asks for a one-pager, a decision paper, 把方案整理成一页纸, or 把讨论结论做成单页 PDF."
metadata:
  version: "1.0.0"
---

# Summary: One Paper After Think

Use the conclusion from a finished discussion, an approved plan, or meeting notes as the source for the paper. A completed `think` discussion is one such source.

For a document request, deliver a single A4 paper. Add a diagram when it clarifies the structure. For a chat recap such as “用三句话总结”, answer in the conversation.

## Relationship With Think

`think` explores and decides. `summary` records the finished thinking.

If the material leaves the decision open, ask which conclusion the paper should record.

Accept:
- Idea judgment from `think`
- Approved design summary
- Architecture or product decision
- Keep / remove evaluation
- Implementation handoff
- Meeting notes that already contain a clear conclusion

Do not handle:
- Resume, CV, portfolio, letter, changelog, slide deck
- Long white paper or multi-page report
- Open-ended brainstorming with no recommendation

## Language

Match the user's language.

| User language | Template |
|---|---|
| Chinese | `assets/templates/one-pager.html` |
| English | `assets/templates/one-pager-en.html` |
| Japanese or mixed CJK | `assets/templates/one-pager.html`, then visually verify line breaks |

## One-Paper Structure

Use this shape unless the user's material strongly suggests a better one-page order:

| Section | Content |
|---|---|
| Header | Decision name, one-line subtitle, date/context |
| Metrics | 3-4 constraints, signals, costs, milestones, or success measures |
| Core judgment | 1-2 short paragraphs naming the recommendation and reason |
| Evidence | 3-5 short bullets with facts, observations, or tradeoffs |
| Risks | 2-3 bullets, each paired with mitigation or owner |
| Next move | One concrete action with owner or trigger |

Length targets:
- Chinese: 400-600 characters
- English: 200-350 words
- Keep the PDF to exactly one page

## Content Rules

- Preserve the decision from the source material.
- Keep the strongest reason and the highest-risk assumption.
- Use numbers only when they came from the source conversation or checked material.
- Mark gaps as `[缺口: ...]` or `[GAP: ...]`.
- Remove ceremonial openings and generic strategic language.
- Section headlines should read as a standalone outline.
- If a claim depends on current external facts, verify the source before writing.

## Diagrams

Use a diagram only when it reduces cognitive load. A paragraph is better when the relationship is linear or already obvious.

Diagram templates live in `assets/diagrams/`. Extract the `<svg>` block and place it inside a `<figure>` in the one-pager body, or build it separately when the user wants an image asset.

| Need | Diagram template |
|---|---|
| Components, system boundaries | `architecture.html` |
| Decisions, branches, workflow | `flowchart.html` |
| Priorities or positioning | `quadrant.html` |
| Category comparison | `bar-chart.html` |
| Trends over time | `line-chart.html` |
| Share of whole, up to 6 items | `donut-chart.html` |
| Lifecycle or state transitions | `state-machine.html` |
| Milestones, roadmap | `timeline.html` |
| Cross-role process | `swimlane.html` |
| Hierarchy | `tree.html` |
| Layered stack | `layer-stack.html` |
| Overlap between 2-3 sets | `venn.html` |
| OHLC / stock movement | `candlestick.html` |
| Contribution bridge | `waterfall.html` |

Rules:
- One paper usually gets zero or one diagram.
- Use two diagrams only when the paper is mostly visual and still fits one page.
- Captions state the insight, not the chart type.
- Redrawn third-party paper figures must be captioned as `示意重绘` / `Schematic redrawn`.

## Design Rules

Read `references/design.md` when editing layout or CSS. The short version:

- A4 parchment background `#f5f4ed`
- Ink blue `#1B365D` as the only accent
- Warm neutrals only; avoid cool gray
- Chinese uses TsangerJinKai02 with CJK fallbacks
- English uses Charter / Georgia-style serif
- Serif heading weight 500, body 400
- No italic
- Tags use solid hex backgrounds, never `rgba()`
- Depth uses quiet ring / whisper shadow, no hard drop shadows

## Build And Verify

Copy the matching template into the user's output directory and fill in that copy. Adjust its relative font URLs to point to this skill's `assets/fonts/` from the saved HTML. Run the following command from the skill directory.

```bash
python3 scripts/build.py "/path/to/decision.html"
```

The command checks for unfilled placeholders and writes `decision.pdf` beside the HTML once the rendered PDF has exactly one page. If it overflows, shorten the content and rebuild the same file. See [production notes](references/production.md) for rendering dependencies and template checks.

## Handoff

Return the generated HTML/PDF paths and a one-sentence note naming the decision captured. If a diagram was used, name which template supplied it.
