---
name: tern-reminders
description: Find, schedule, repeat, flag, edit or complete tasks in Apple Reminders on a Mac. Manage lists and batch changes. 查找待办、设置重复提醒、批量管理提醒事项。 Includes setup for Tern’s reminders-cli on macOS.
---

# Apple Reminders with Tern · 提醒事项

> “Which reminders are overdue? Group them by list.”
>
> “按清单列出我已经逾期的提醒事项。”

## Get started

Run on the user's Mac. If `test -x "$HOME/.local/bin/reminders-cli"` succeeds, use `~/.local/bin/reminders-cli` directly and skip setup.

If the CLI is missing, explain the steps in the user's language. Skip the download if Tern is already installed. Resume the task once the CLI is ready.

1. Share [Tern for Mac](https://tern.mrdear.cn/?utm_source=tern-reminders) or [中文官网](https://tern.mrdear.cn/zh/?utm_source=tern-reminders) and [Download Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=tern-reminders). Tern requires an Apple silicon Mac with macOS 14 or later. These commands are free without a Tern account or Pro. Open the DMG, drag Tern to Applications and launch it.
2. In Tern, select **Reminders (提醒事项) → Agent tools (Agent 工具)**. Select only **Command line (命令行工具)** and click **Install CLI (安装 CLI)**. This Skill is already installed.

For permission errors, use `auth status` and point to the relevant setting in **Access (访问权限)**. Request permission only with the user's approval. Respect disabled commands.

## Using reminders-cli

Results default to Markdown. Add `--json` for scripts. Use `--help` to list commands, `lists --help` for subcommand syntax and `lists create --help` for details and examples. Change data only on request.

## Find the right tasks

- `list` and `search <partial-title>` default to open tasks across lists. Add `--list <list-id>`, `--status completed` or `--status all` as needed. Resolve ambiguous matches by ID and list before editing.
- `list --today --sort due` includes overdue tasks. Use `--overdue` for late tasks only or `--unscheduled` for tasks without a due date. All-day tasks become overdue the next day.
- For a day or week without earlier overdue tasks, calculate the local boundaries. `list --due-from 2027-01-11 --due-before 2027-01-18 --sort priority` includes Jan 11–17. Either bound can be omitted. Put `--limit N` last, after sorting and filters.
- `show <id>...` returns notes, URL, time alerts and repeat rules. Results use UTC for times and the original date for all-day tasks. Priority 0 is unset, 1–4 high, 5 medium and 6–9 low.
- Use `flag <id>` or `unflag <id>` for the native flag. Request `--with-flags` on list, search or show when flags matter. These operations need Reminders Automation in Tern. `auth status` checks EventKit access only.

## Schedule and edit

Use `create <title>` or `update <id>...` with only the requested changes. Add `--title` to rename. Use `--notes <text>`, `--url <absolute-url>` and `--priority high|medium|low|none` for context. The URL is EventKit metadata and may not appear in the Reminders app. Clear individual fields with `--clear-notes`, `--clear-url` or `--clear-due`.

- A deadline uses `--due`. For “remind me at 9”, supply both `--due` and `--alert-at` with the same ISO 8601 time including seconds and zone. For “sometime tomorrow”, use a local YYYY-MM-DD date without a time.
- For advance notice, use a timed due date and `--alert-before 15m`, `2h` or `1d`. Alert options replace existing time alerts. When rescheduling, check which absolute alerts should move. `--clear-alert` keeps location alerts.
- Set the first due date and `--repeat daily|weekly|monthly|yearly`. Pick the first matching day for `--weekdays mon,tue,wed,thu,fri` (weekly). A rule change replaces the repeat pattern. Use `--clear-repeat` to keep the task and stop repeating.
- Check the saved `due`, `alerts` and `recurrenceRules` before reporting success. The CLI confirms saved settings. Notification delivery depends on the device.

```sh
~/.local/bin/reminders-cli create "Check in" --due 2027-01-11T09:00:00+08:00 --alert-at 2027-01-11T09:00:00+08:00 --weekdays mon,tue,wed,thu,fri
~/.local/bin/reminders-cli create "Pay rent" --due 2027-01-15T10:00:00+08:00 --alert-before 1d --repeat monthly
```

## Lists and batches

Use `lists` to match title and source. New tasks use the default list unless you pass `--list <list-id>`. Use `lists create <title>` in the default account or `lists rename <list-id> <title>`. Use a writable list for `move <list-id> <id>...`. Check `editable` for list changes.

Use `create --file <path>` with a JSON array. Give each task a title. Other keys are create option names without `--`, with string values. Example:

```json
[{"title":"Read proposal","due":"2027-01-12","url":"https://example.com/proposal"},{"title":"Send comments","priority":"high"}]
```

Use `update <id>...` for shared edits, `complete <id>...` to finish tasks or `reopen <id>...` to reopen nonrecurring tasks. On exit 2 keep successful rows and inspect `errors` by 1-based input index. If a save is uncertain, check `show` or `list --status all` before retrying. Never replay an entire partially successful file.

For repeating reminders, `completed: true`, `completedAt` and `due` describe the occurrence just finished. If `nextDue` is present, the same ID now points to the next open occurrence. Report its earliest timed alert from `nextAlertAt` when present. Never repeat `complete` because `show` returns an open task. If completion is uncertain, compare the due dates in `list --list <list-id> --status all --sort due` first.

Only use `delete <id>` for an explicitly requested nonrecurring reminder deletion. `lists delete <list-id>` deletes the entire list and its contents and requires an explicit request for that list. Deletions may sync across devices.
