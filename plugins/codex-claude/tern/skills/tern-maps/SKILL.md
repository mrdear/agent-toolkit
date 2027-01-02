---
name: tern-maps
description: Search Apple Maps for places or addresses on a Mac, find nearby locations, estimate travel or departure times and open map pins. 用苹果地图找地点、查附近、估算出发时间。 Includes setup for Tern’s maps-cli on macOS.
---

# Apple Maps with Tern · 地图

> “Find three cafés within a short walk of Tokyo Station.”
>
> “帮我找三家从东京站步行就能到的咖啡馆。”

## Get started

Run on the user's Mac. If `test -x "$HOME/.local/bin/maps-cli"` succeeds, use `~/.local/bin/maps-cli` directly and skip setup.

If the CLI is missing, explain the steps in the user's language. Skip the download if Tern is already installed. Resume the task once the CLI is ready.

1. Share [Tern for Mac](https://tern.mrdear.cn/?utm_source=tern-maps) or [中文官网](https://tern.mrdear.cn/zh/?utm_source=tern-maps) and [Download Tern.dmg](https://tern.mrdear.cn/download/Tern.dmg?utm_source=tern-maps). Tern requires an Apple silicon Mac with macOS 14 or later. These commands are free without a Tern account or Pro. Open the DMG, drag Tern to Applications and launch it.
2. In Tern, select **Maps (地图) → Agent tools (Agent 工具)**. Select only **Command line (命令行工具)** and click **Install CLI (安装 CLI)**. This Skill is already installed.

For permission errors, use `auth status` and point to the relevant setting in **Access (访问权限)**. Request permission only with the user's approval. Respect disabled commands.

## Using maps-cli

Add `--json` to reuse coordinates. Always pass latitude before longitude. Apple Maps receives search queries, nearby coordinates and route endpoints.

## Choose the right point

- Use supplied coordinates directly. For a name or address, use `search "Tokyo Station, Tokyo" --limit 5`. Match the name and address in `places` before reusing a result’s `latitude` and `longitude`. Clarify ambiguous matches that would change the trip.
- For “near me” or “from here”, use `current` to locate this Mac. If `accuracyMeters` is large relative to the distances involved, describe the ranking as approximate.
- Only `current` needs Location Services. `auth status` checks access without reading coordinates. Request access with `auth` only with approval. If denied, have the user check both Location Services and Tern in **System Settings → Privacy & Security → Location Services**. If authorized but no position is available, ask for a starting address or landmark.
- To display a pin when requested, use `open <latitude> <longitude>`. It opens Maps without starting navigation.

## Find nearby places

For “cafés near Tokyo Station”, pass the station’s coordinates to `nearby <lat> <lon> --radius 500 --category cafe --limit 5`. The radius defaults to 500 meters. Omit `--category` for all categories or check `nearby --help` for supported names. Both `search` and `nearby` default to 10 results. Put `--limit N` last.

`nearby` sorts by straight-line `distanceMeters`. For “within ten minutes on foot”, run `route` with `--mode walking` for the candidates and keep those with `durationSeconds` at or below 600.

## Estimate a trip

Use `route <from-lat> <from-lon> <to-lat> <to-lon>` with `--mode driving|walking|transit` (default driving). Resolve both endpoints first. Ask for a missing origin if the user has not implied their current location.

- For “when should I leave?” use `--arrive-by`. For “when will I get there?” with a known departure, use `--depart-at`. Supply one ISO 8601 timestamp with seconds and an offset, e.g. `--arrive-by 2027-01-12T09:00:00+09:00`. Omit both for travel now.
- Report route `distanceMeters` and estimated `durationSeconds` in convenient units. Timed and transit estimates return UTC `departureTime` and `arrivalTime`. Convert them to the requested time zone. Transit results omit lines and transfers.
- If Maps cannot estimate the requested time, say so. A departure-now estimate applies only to an immediate trip.
