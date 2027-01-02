---
name: tern-photos
description: Find and visually select photos or videos in Apple Photos on a Mac, export original photos or organize albums. 按地点或内容找照片、挑图、导出原片、整理相簿。 Includes setup for Tern’s photos-cli on macOS.
---

# Apple Photos with Tern · 照片

> “Pick three landscape photos from my last trip to Kyoto.”
>
> “从我上次去京都拍的照片里挑出三张风景照。”

## Get started

Run on the user's Mac. If `test -x "$HOME/.local/bin/photos-cli"` succeeds, use `~/.local/bin/photos-cli` directly and skip setup.

If the CLI is missing, explain the steps in the user's language. Skip the download if Tern is already installed. Resume the task once the CLI is ready.

1. Share [Tern for Mac](https://tern.mrdear.cn/?utm_source=tern-photos) or [中文官网](https://tern.mrdear.cn/zh/?utm_source=tern-photos) and [Download Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=tern-photos). Tern requires an Apple silicon Mac with macOS 14 or later. These commands are free without a Tern account or Pro. Open the DMG, drag Tern to Applications and launch it.
2. In Tern, select **Photos (照片) → Agent tools (Agent 工具)**. Select only **Command line (命令行工具)** and click **Install CLI (安装 CLI)**. This Skill is already installed.

For permission errors, use `auth status` and point to the relevant setting in **Access (访问权限)**. Request permission only with the user's approval. Respect disabled commands.

## Using photos-cli

Add `--json` to reuse IDs and paths. See `<command> --help` for exact syntax. Keep IDs intact, including slashes.

## Find candidates

- For recent items, use `recent`. For a specific album, match its title in `album list` and pass its ID to `album show <album-id>`.
- For a place, subject or filename, use native Photos search, e.g. `search "Kyoto" --type image --limit 10`. If a filename gives no matches, try it without the extension.
- Combine `--type image|video`, `--favorite`, `--from` and `--to` with or without text. For a local day, use midnight through the next midnight, e.g. `search --from 2027-01-12T00:00:00+09:00 --to 2027-01-13T00:00:00+09:00`. The end is exclusive.
- Assets appear newest first. Lists default to 20. Raise the trailing `--limit N` when the cap could hide matches. Hidden items and items outside Tern’s access are excluded.

`auth status` checks library access only. Text queries also need **Tern → Photos → Access → Photos Automation**. Metadata filters work with library access alone.

## Inspect and choose

Use `show <id>...` for dimensions, favorite status and video duration. For visual choices, run `preview <id>...` on the shortlist. Inspect each temporary JPEG at its returned `path` with an image tool. Use the corresponding asset `id` for export or album changes.

Both commands return a single object for one ID or an `assets` array in input order for multiple IDs. On exit 2, keep successful rows and match `errors` by ID and 1-based input index.

## Export or organize

- Use `export <asset-id> <existing-directory>` once per requested photo. Report the returned `path`. The original keeps its filename and embedded metadata, including any location. Existing files are never overwritten. Live Photos export only the still image. Previews and exports may fetch data from iCloud.
- For a new album, use `album create <title>` and reuse its returned `id`. If creation is uncertain, check `album list` before retrying.
- Use `album add <album-id> <asset-id>...` or `album remove <album-id> <asset-id>...` on an editable regular album. Count actual changes from `changedIDs`. An empty list means membership already matched the request. Removing items keeps the originals in the library.
