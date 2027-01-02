---
name: tern-music
description: Search Apple Music on a Mac, play songs or playlists, browse recent tracks, edit favorites and metadata, manage playlists and folders, or control playback. 点歌、整理歌单、创建智能播放列表、控制播放。 Includes setup for Tern’s music-cli on macOS.
---

# Apple Music with Tern · 音乐

> “Which songs have I played most often in my Music library?”
>
> “在我的音乐资料库里，哪些歌的播放次数最多？”

## Get started

Run on the user's Mac. If `test -x "$HOME/.local/bin/music-cli"` succeeds, use `~/.local/bin/music-cli` directly and skip setup.

If the CLI is missing, explain the steps in the user's language. Skip the download if Tern is already installed. Resume the task once the CLI is ready.

1. Share [Tern for Mac](https://tern.mrdear.cn/?utm_source=tern-music) or [中文官网](https://tern.mrdear.cn/zh/?utm_source=tern-music) and [Download Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=tern-music). Tern requires an Apple silicon Mac with macOS 14 or later. These commands are free without a Tern account or Pro. Open the DMG, drag Tern to Applications and launch it.
2. In Tern, select **Apple Music → Agent tools (Agent 工具)**. Select only **Command line (命令行工具)** and click **Install CLI (安装 CLI)**. This Skill is already installed.

For permission errors, use `auth status` and point to the relevant setting in **Access (访问权限)**. Request permission only with the user's approval. Respect disabled commands.

## Using music-cli

Results default to Markdown. Add `--json` for scripts. Use `--help` to list commands, `playlist --help` for subcommand syntax and `playlist list --help` for details and examples. `Next tips` are optional.

For a song request, try `play "Title"` or `play "Title" --artist "Artist"` for an exact local match. For alternate versions, use `track search "Song or artist" --limit 10`, match the title, artist and album, then `track play <persistentID>`. For a playlist use `playlist play "Name"` or its local `persistentID`.

For a catalog request or no local match, use `search "Title Artist" --limit 5` and pass the matching numeric `id` to `track play-catalog <catalog-id>`. Confirm ambiguous versions. This streams one song with an Apple Music subscription. Never add it to the library just to play it.

Use `now` for the active player, progress, duration and modes. Use `play` to resume, `pause`, `stop`, `repeat one|all|off` and `shuffle on|off`. The Music app's queue also supports `next` and `previous`. Catalog playback runs in a windowless process until the song ends, the user stops it or it stays paused for 5 minutes. After that, play the catalog ID again to restart it.

Use `tracks --sort last-played --limit 20` for recently played songs, `date-added` for recent additions or `play-count` for lifetime plays. Use `track show <id>...` to compare local versions, dates, favorites, ratings, skips, genre, year and BPM. On exit 2 keep successful tracks and check `errors` for failed IDs. On explicit request, set a local song's favorite status with `track favorite <id>` or `track unfavorite <id>`.

Use `playlist list --local` for local playlist IDs, counts, durations, folders and editability. Use `track playlists <local-track-id>` for membership. Create locally with `playlist create "Name" --local`. Use `playlist show <id>` for details and tracks. Both playlist reads accept a trailing `--limit N` for previews. Local playlist totals cover the whole list.

For a live Smart Playlist, use `playlist create-smart "Recently in rotation" --played-within-days 14 --limit 30` with a new name. Music selects up to 30 songs last played in the past 14 days, ranked by lifetime plays. This does not count plays within the window or set the display order. Music keeps the list current while Tern is closed. Only this rule is supported. Check `playlist list --local` before retrying an uncertain import. Use `playlist show` or `playlist play` with the local `persistentID` of a `type: smart` row. Leave edits and deletion to Music.

For deletion, match the name, `type` and `persistentID` in `playlist list --local`. Confirm targets if the request is broad or names repeat. Use `playlist delete <local-id>` for one personal playlist or a folder with `childCount` zero. Never empty a folder to make it deletable. Deletion can sync to other devices and remove a shared playlist from the user's profile. Library songs are kept. The command verifies local removal. If the outcome is unclear, list again before retrying.

To remove songs from a regular playlist while keeping them in the library, use `playlist remove <local-id> <local-track-id>...`. Each supplied ID removes one occurrence. Check `playlist show` before retrying an interrupted edit.

For a requested metadata edit, identify the exact recording and use its local track `persistentID`. Run `track update <id> --artist "Artist" --album "Album"` with only the fields to change. Use `--title` to rename the song. When filling gaps, preserve existing values and confirm ambiguous versions before writing. The result contains the values read back from Music. If an edit fails, recheck the track before retrying.

Use `library search` for the user's library and `search` for the online catalog. Compare song and artist for discovery. Cloud playlists use `p.` IDs and accept catalog or cloud library `i.` song IDs. Batch songs with `playlist add <id> <song-id>...`. Use `playlist show <p.id>` without a limit for cloud totals. For counts and durations across playlists, use `playlist list --local`.

Only change playlists, library or playback on request. After `accepted`, allow sync and check the local playlist before playback. For uncertain changes, inspect the playlist or `now` before retrying.

`auth status` covers media access. Music automation is separate. Developer token errors can block online access despite local permissions.
