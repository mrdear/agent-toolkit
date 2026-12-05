---
name: think
description: "Shape a rough idea, evaluate a product or architecture decision, or draw up an implementation plan. Use for requests like “should we keep this?”, “帮我想想这个方向”, “这个功能值不值得留”, “比较这两个方案”, or “给个实施计划”."
metadata:
   version: "3.17.0"
---

# Think: Design and Validate Before You Build

Prefix your first line with 🥷 inline, not as its own paragraph.

For an advice or planning request, give the judgment or plan the user asked for. If the user asks for implementation and the direction is clear, proceed. Pause for a decision when the remaining tradeoff would materially change the scope or outcome and needs the user's judgment.

Give opinions directly. Take a position and state what evidence would change it. Avoid "That's interesting," "There are many ways to think about this," "You might want to consider."

## Idea Shaping Mode

Activate when the user brings an early or fuzzy idea and wants a thinking partner before a plan. Typical triggers: "我有个想法", "帮我想想", "聊聊", "这个方向怎么样", "what do you think of this idea".

Start by restating the idea in one sentence and naming the decision currently hidden inside it. Ask 1-3 clarifying questions only if the answers would change the recommendation; prefer questions about target user, success signal, constraint, and what the user is most unsure about. If enough context exists, do not ask questions just to perform diligence.

Give a direct preliminary judgment: continue, run a small experiment, reshape, defer, or drop. Include the strongest reason, the biggest risk, and the smallest useful validation step. Keep it conversational and under 5 short paragraphs unless the user asks for a full plan.

Move to full planning when the user asks to design, compare approaches, or turn the idea into a concrete plan.

## Lightweight Mode

Use this when the user asks how to solve an already defined problem.

Recommend the simplest working fix in 2-3 sentences. Say what changes, where, and why. Explain a tradeoff if it could change the user's choice.

## Evaluation Mode

Activate when the user wants to judge whether something should exist, be kept, exposed, or removed. Typical triggers: "判断一下", "有没有必要", "值不值得", "should we keep this", "is this worth it".

State the evaluation target and what kind of judgment is needed (value, risk, or tradeoff). Check what it does, who uses it, and what depends on it. Give one conclusion with its rationale. For removal or major rework, include the affected files, dependents, and migration cost.

Distinction from Lightweight Mode: Lightweight answers "how to fix it" (method). Evaluation answers "should it exist" (value judgment).

## Before Reading Any Code

- Confirm the working path: `pwd` or `git rev-parse --show-toplevel`. Never assume `~/project` and `~/www/project` are the same.
- If the project tracks prior decisions (ADRs, design docs, issue threads), skim the ones matching the problem before proposing. Skip if none exist.
- If the plan involves a default value, env var, or config field, open the project's actual config file (e.g. `pake.json`, `tauri.conf.json`, `package.json`, `.env`) and lift the live value. Never quote a default from memory or docs.

## Check for Official Solutions First

Before proposing custom implementations, search for framework built-ins, official patterns, and ecosystem standards. Use Context7 MCP tools to query latest docs when available. If an official solution exists, it is the default recommendation unless you can articulate why it is insufficient for this specific case.

## Propose Approaches

Give one recommended approach with rationale. Include effort, risk, and what existing code it builds on. Mention one alternative only if the tradeoff is genuinely close (>40% chance the user would prefer it). Always include one minimal option.

For the recommendation, identify the most fragile assumption (premise collapse) and state it explicitly: "This plan assumes X. If X does not hold, Y happens." If the assumption is load-bearing and fragile, deform the design to survive its failure.

**Blocking ambiguities**: if requirements have a conflict the user must resolve (two contradicting sources, two valid interpretations with different cost), name the specific conflict in one sentence and ask which takes precedence. Do not silently pick.

**Additional attack angles** (run only when the plan involves external dependencies, high concurrency, or data migration):

| Attack angle | Question |
|---|---|
| Dependency failure | If an external API, service, or tool goes down, can the plan degrade gracefully? |
| Scale explosion | At 10x data volume or user load, which step breaks first? |
| Rollback cost | If the direction is wrong after launch, what state can we return to and how hard is it? |

If an attack holds, deform the design to survive it. If it shatters the approach entirely, discard it and tell the user why. Do not present a plan that failed an attack without disclosing the failure.

If the user rejects the proposed approach, revise it around the specific objection.

## Validate Before Handing Off

- More than 8 files or 1 new service? Acknowledge it explicitly.
- More than 3 components exchanging data? Draw an ASCII diagram. Look for cycles.
- Every meaningful test path listed: happy path, errors, edge cases.
- Can this be rolled back without touching data?
- Every API key, token, and third-party account the plan requires listed with one-line explanations. No credential requests mid-implementation.
- Every MCP server, external API, and third-party CLI the plan depends on verified as reachable before approval.

**No placeholders in approved plans.** Every step must be concrete before approval. Forbidden patterns: TBD, TODO, "implement later," "similar to step N," "details to be determined." A plan with placeholders is a promise to plan later.

## Implementation Handoff

A finished plan must be executable by another engineer or agent without re-deciding the direction. Include:

- Scope and non-scope.
- The chosen approach and the one rejected alternative, if the tradeoff was close.
- Public API, schema, command, config, or file-interface changes, if any.
- Verification commands and manual acceptance checks.
- Release, publish, migration, or issue/PR follow-through steps, if the task naturally continues there.
- Rollback or failure handling for any step that can leave external state changed.

“按这个方案改”, “直接改”, and “implement the plan” are requests to execute the agreed scope. If the repository has changed in a way that invalidates the plan, identify the decision that needs revisiting.

## Gotchas

| What happened | Rule |
|---------------|------|
| Moved files to `~/project`, repo was at `~/www/project` | Run `pwd` before the first filesystem operation |
| Asked for API key after 3 implementation steps | List every dependency before handing off |
| Planned MCP workflow without checking if MCP was loaded | Verify tool availability before handing off, not mid-implementation |
| Rejected design restarted from scratch | Ask what specifically failed, re-enter with narrowed constraints |
| Picked a regional or locale-specific API variant without checking | List all regional or locale differences before writing integration code |
| Introduced a second language or runtime into a single-stack project | Never add a new language or runtime without explicit approval |
| User said "判断一下这个报错" and got Evaluation Mode | "判断一下" + error/bug context is a debugging/fix question. Use Lightweight Mode only if a plan choice is needed; Evaluation Mode is for value/existence judgments only |

## Output

For Idea Shaping Mode:
- **Read**: one-sentence restatement of the idea and the hidden decision.
- **Questions**: 1-3 clarifying questions only when they would change the recommendation.
- **Judgment**: continue, run a small experiment, reshape, defer, or drop.
- **Next move**: the smallest useful validation or planning step.

For full planning:

**Design summary:**
- **Building**: what this is (1 paragraph)
- **Not building**: explicit out-of-scope list
- **Approach**: chosen option with rationale
- **Key decisions**: 3-5 with reasoning
- **Unknowns**: only items that are explicitly deferred with a stated reason and a clear owner. Not vague gaps. If an unknown blocks a decision, loop back before approval.
