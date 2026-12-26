# 视频下载

在 DeepSeek Harness 对话里查看视频信息、下载视频、提取 MP3 或保存 SRT 字幕。支持 YouTube、哔哩哔哩、X 等 [yt-dlp 支持的站点](https://github.com/yt-dlp/yt-dlp/blob/master/supportedsites.md)。实际可用画质和字幕取决于站点。仅下载你有权保存的内容。

## 安装

在运行 Harness 的主机或容器里安装 [yt-dlp](https://github.com/yt-dlp/yt-dlp#installation) 和 [FFmpeg](https://ffmpeg.org/download.html)，确保 Harness 的 `PATH` 能找到 `yt-dlp`、`ffmpeg`、`ffprobe`。下载 YouTube 视频还需按 [yt-dlp 的 EJS 说明](https://github.com/yt-dlp/yt-dlp/wiki/EJS) 准备 `yt-dlp-ejs` 和 JavaScript 运行时。插件启用了 Node.js 22+，也可用 yt-dlp 默认启用的 Deno。

在桌面端打开 **插件 → 添加插件**，填入以下地址。

```text
github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-video-download
```

Web 版可通过 CLI 安装到 `web` profile。

```sh
dsh plugin --profile web add 'github:mrdear/agent-toolkit#path:/plugins/deepseek/dsh-video-download'
```

## 在对话中使用

把单条视频链接和下面任意一句一起发送。

- 「这个视频多长？有哪些画质和字幕？1080p 大概多大？」调用 `video_info`，分轨显示视频和音频大小。
- 「帮我下载 1080p 的 MP4。」调用 `video_download`，选择不超过 1080p 的最高可用画质。
- 「只要 MP3。」选择 `audio` 模式。
- 「只下载中英文字幕。」选择 `subtitles` 模式，语言为 `["zh", "en"]`。每种语言优先选已有字幕，其次选自动字幕。默认只取中文，也可指定 `zh-CN`、`zh-TW` 等具体语言代码。

插件匿名访问视频站点。哔哩哔哩的部分 CC 字幕需要登录，遇到这种情况插件会提示登录限制。

在 Harness 任务列表中查看进度或取消。成功后对话会显示文件卡片。使用 Web 连接 NAS 时，打开卡片菜单，选择 **保存到本机（分段下载）**，浏览器收到所有分段后开始保存。

## 插件设置

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `outputDirectory` | `downloads` | 相对于会话工作目录，也可以填写会话有权写入的绝对路径。每次下载单独建一个子目录。 |
| `quality` | `best` | 最高可用画质，或指定 `2160`、`1440`、`1080`、`720`、`480`、`360` 作为高度上限。 |
| `format` | `auto` | 由 yt-dlp 选择视频封装格式，也可以指定 `mp4` 或 `mkv`。 |
