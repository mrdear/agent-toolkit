---
name: tern-calendar
description: Check availability and scheduling conflicts in Apple Calendar on a Mac, manage events, alerts, calendar visibility, lunar birthdays, anniversaries and .ics files. 查日程和空档、安排会议、设置农历生日。 Includes setup for Tern’s calendar-cli on macOS.
---

# Apple Calendar with Tern · 日历

> “When do I have an uninterrupted hour tomorrow afternoon?”
>
> “明天下午，我有哪些连续一小时的空档？”

## Get started

Run on the user's Mac. If `test -x "$HOME/.local/bin/calendar-cli"` succeeds, use `~/.local/bin/calendar-cli` directly and skip setup.

If the CLI is missing, explain the steps in the user's language. Skip the download if Tern is already installed. Resume the task once the CLI is ready.

1. Share [Tern for Mac](https://tern.mrdear.cn/?utm_source=tern-calendar) or [中文官网](https://tern.mrdear.cn/zh/?utm_source=tern-calendar) and [Download Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=tern-calendar). Tern requires an Apple silicon Mac with macOS 14 or later. These commands are free without a Tern account or Pro. Open the DMG, drag Tern to Applications and launch it.
2. In Tern, select **Calendar (日历) → Agent tools (Agent 工具)**. Select only **Command line (命令行工具)** and click **Install CLI (安装 CLI)**. This Skill is already installed.

For permission errors, use `auth status` and point to the relevant setting in **Access (访问权限)**. Request permission only with the user's approval. Respect disabled commands.

## Using calendar-cli

Use `calendar-cli` first for discovery, changes and verification. Use the CLI's date conversion, batches and visibility commands directly. Avoid scripts, UI automation and temporary files for supported operations. Change data only on request.

1. Set `cli="$HOME/.local/bin/calendar-cli"` and use it throughout the task, including permission checks.
2. Check `"$cli" --help` for unfamiliar builds. When available, `"$cli" --version --json` gives the app path, version, build and `capabilities` by command. Check `<command> --help` for exact values and examples. Use `--json` to inspect results. Default output is Markdown.
3. Diagnose access with `"$cli" auth status --json`. Check `cliEnabled`, the exact path in `commands` and `calendar` separately. Only `calendars visibility` needs `calendarControl`. Both `perApp` and `allApps` allow Calendar access. Request data access with `auth` only when authorized. Respect disabled commands and denied permissions. Do not switch binaries or tools to bypass them.
4. If an action is missing, explain the limitation before using another method. For a supported write, check the returned saved event or deletion ID. If the result is uncertain, query the affected interval before retrying.

## Find events and available time

- Match a named calendar by title and source in `calendars`. Use its `id` with `--calendar <id>`. Check `isDefault` for new events, `writable` for event changes and `editable` for calendar changes.
- Use `list <start> <end>` or `search <query> <start> <end>`. Search matches titles, locations, notes, URLs, organizers and attendees. Pass the entire range in one call, even for decades. A trailing `--limit N` limits the combined result. Use the full interval before ruling out conflicts.
- For today, use local midnight to the next local midnight. For a week, use the requested week's start through the next week's start. Calculate each boundary in the requested zone, including daylight saving changes. Timed input needs ISO 8601 seconds and an offset or Z. Convert UTC results for the user. All-day dates are local and exclude the end date.
- For free time, combine the relevant calendars. Skip canceled events, events marked free and those the user declined. Flag tentative or pending meetings. `notSupported` means the calendar does not report availability. Merge overlapping busy intervals and look for gaps of the requested duration. Only infer availability for the user.
- Use `show <id>...` for notes, location, URL, time zone, alerts, repeat rules, organizer and attendee replies. `myStatus` is the user's reply when available. `hasAttendees` alone says nothing about acceptance. Resolve ambiguous matches before writing.

## Write events

Use `create <title> <start> <end>` or `update <id>...` with only the requested changes. Supply both `--start` and `--end` to move an event while keeping its duration. Use `--calendar <id>` to choose a destination or move events. A move can change the ID. Use the returned ID.

Use `--dry-run` with `create`, `update`, `duplicate`, `delete` or `import` to preview dates, scope and alerts. Preview bulk changes before applying them. A result with `dryRun: true` has saved nothing. When authorized, run the same command without `--dry-run` and check the actual result.

- For an all-day event, use `--all-day` and local dates. Monday through Wednesday ends on Thursday. To convert between all-day and timed, pass `--all-day` or `--timed` and both boundaries.
- For a named time zone, use `--timezone America/New_York` with the correct offset at each instant. This is especially important for meetings that repeat across daylight saving changes. A `floating` event has no fixed time zone.
- Set `--title` on update, `--location`, `--notes`, `--url` or `--availability busy|free|tentative|unavailable`. Use `--clear-location`, `--clear-notes` or `--clear-url` to remove a field.
- Use `--alert previous-day@09:00` for 9 a.m. on the preceding day in the event zone or local time. The CLI calculates a relative offset from the start. Use `30m` for 30 minutes before, `0m` for the start or an ISO timestamp for an absolute alert. Supply every time alert to keep. Use `--clear-alert` to clear them. Check absolute alerts when moving an event.
- `duplicate <id> <start> <end>` copies one event into a new single personal event, keeping its timed or all-day format. Use `--occurrence <start>` for a particular instance. Participants are not invited.
- Use `delete <id>...` only for explicitly requested deletions. Changes can sync across devices. For a meeting with attendees, check the organizer. Only edit or cancel a meeting the user organizes when they intend to notify attendees.
- Invitations, replies, proposed times, attachments, travel time, new FaceTime links and sharing permissions require Calendar. An existing meeting link can go in `--url`.

## Chinese lunar birthdays and anniversaries

For 农历十二月初九 or 腊月初九, use `--lunar 12-09`. Select a writable calendar by ID. Use the requested number of occurrences, clarifying the count if needed. For example, preview 20 birthdays with a reminder the previous morning.

```sh
"$cli" create "Birthday" --calendar "$calendar_id" --lunar 12-09 --count 20 \
  --alert previous-day@09:00 --availability free --dry-run --json
```

The CLI finds the next N regular lunar dates from today in China, skipping leap months and missing days. It creates independent all-day events. Omit Gregorian dates and `--repeat`. Two dates can share a Gregorian year. Check the first and last dates, `events` and `skipped`. Already scheduled dates count toward N. For a Gregorian birthday use `--all-day --repeat yearly`.

## Repeating events

Use `--repeat daily|weekly|monthly|yearly` with an optional `--interval N` and either `--count N` (including the first) or `--until YYYY-MM-DD` (inclusive). For weekly patterns, choose the first matching date and use `--weekdays mon,wed,fri`. A rule change replaces the whole pattern.

A recurring ID alone gives the first occurrence in `show`. For one instance, use its **current** `start` and `id` from the same list or search row. A moved occurrence can have a different original `occurrenceDate`. Clarify the scope if needed before changing a series.

| Request | Arguments for one ID |
| --- | --- |
| Inspect a specific occurrence | `show <id> --occurrence <start>` |
| Edit or delete only that occurrence | `--occurrence <start> --span this` |
| Change that occurrence and all later ones | `--occurrence <start> --span future` |
| Change the entire series | `--span all` |

Use the start before the edit for `--occurrence`. Supply the new time with `--start` and `--end`. For `--span all`, base new dates on the first occurrence. Use `--clear-repeat` to keep the selected event and stop repetition. Rule changes require future or all on an existing series.

```sh
"$cli" create "Leave" 2027-01-11 2027-01-14 --all-day
"$cli" create "Review" 2027-01-11T09:00:00-05:00 2027-01-11T10:00:00-05:00 --timezone America/New_York --repeat weekly --interval 2 --until 2027-06-30 --alert 1d --alert 15m
"$cli" update "$event_id" --occurrence 2027-01-11T14:00:00Z --span this --location "Room 4"
```

## Calendars, files and batches

- Use `calendars create <title>` in the default account or pass `--source <sourceID>`. Use `calendars rename <id> <title>` and `calendars update <id> --color '#3684CA'`. Only use `calendars delete <id>` for an explicit request to delete that calendar and its contents.
- Use `calendars visibility <id>...` to compare same-name calendars in one call. Check `calendar.visible` for one ID or `calendars[].visible` for multiple IDs. Append `show` or `hide` to **one ID** to set it on this Mac. Match source and title before choosing. Hiding keeps the subscription and events, and CLI queries still include hidden calendars.
- Only visibility checks and changes need Accessibility. Keep Calendar open with the calendar list visible and the account expanded. If access is missing, direct the user to Tern → Calendar → Access → Accessibility (optional) → Allow. If needed, use Open Settings and select only Calendar for that copy of Tern. Per-app requests require macOS 27.3 or later. Retry after the user grants access and verify the returned visibility.
- `calendars subscribe <webcal-url>` opens Calendar for the user to confirm. Report only that the link opened until the calendar appears in `calendars`.
- `import <path.ics> [--calendar <id>]` creates new personal copies. Use Calendar to import series with exceptions. `export <path.ics> <start> <end> [--calendar <id>]` saves each actual occurrence separately to a new file. Without a calendar filter, export covers all calendars. These file operations omit participants and attachments.
- Pipe a JSON array to `create --file -`. Use `--file <path>` for an existing file. Each object needs title, start and end. Other keys match dated create options without `--`. Use strings except for the all-day boolean. Use comma-separated alerts.

```sh
printf '%s\n' '[{"title":"Leave","start":"2027-01-11","end":"2027-01-14","all-day":true}]' |
  "$cli" create --file - --dry-run --json
```

Lunar, JSON and .ics batches skip matches by calendar, title, exact start, end and all-day status. Review `skipped` separately from `events`. An existing `id` retains its original details. `duplicateOfIndex` points to an earlier input. A single dated create can create duplicates. On exit 2 keep successes and inspect `errors` by 1-based index. Retry only the affected inputs.
