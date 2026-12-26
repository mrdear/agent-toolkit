import { createInterface } from 'node:readline';

export const qualities = ['best', '2160', '1440', '1080', '720', '480', '360'];
export const formats = ['auto', 'mp4', 'mkv'];
export const modes = ['video', 'audio', 'subtitles'];
const subtitleLoginMessage = '该视频的字幕仅登录后可用，当前为匿名访问。';

export function sizeText(bytes) {
  return bytes < 1024 * 1024
    ? `${Math.ceil(bytes / 1024)} KiB`
    : `${(bytes / 1024 / 1024).toFixed(1)} MiB`;
}

function subtitleTracks(languages, info) {
  if (!Array.isArray(languages) || !languages.length) throw new Error('请指定字幕语言。');
  const tracks = new Set();
  for (const lang of languages) {
    if (typeof lang !== 'string' || !/^[a-zA-Z]{2,3}(-[a-zA-Z0-9]+)*$/.test(lang) || lang === 'all') {
      throw new Error('请使用 video_info 返回的字幕语言代码。');
    }
    const codes = lang === 'zh' ? ['zh', 'zh-CN', 'zh-Hans', 'zh-TW', 'zh-Hant', 'zh-HK', 'zh-orig', 'ai-zh']
      : lang === 'en' ? ['en', 'en-US', 'en-GB', 'en-orig', 'ai-en'] : [lang];
    const code = codes.find(key => info.subtitles?.[key]?.length)
      ?? codes.find(key => info.automatic_captions?.[key]?.length);
    if (code) tracks.add(code);
  }
  if (!tracks.size) throw new Error('未找到所选字幕，请先用 video_info 查看可用语言。');
  return [...tracks].join(',');
}

export function downloadOptions(args, config) {
  const mode = args.mode ?? 'video';
  if (!modes.includes(mode)) throw new Error('请选择 video、audio 或 subtitles。');
  if (mode === 'subtitles') return { languages: args.languages ?? ['zh'] };
  const options = ['--paths', 'temp:.partial'];
  if (mode === 'audio') return { flags: [...options, '-f', 'ba/b', '--extract-audio', '--audio-format', 'mp3'] };
  const quality = args.quality ?? config.quality;
  const format = args.format ?? config.format;
  if (!qualities.includes(quality) || !formats.includes(format)) throw new Error('不支持该清晰度或封装格式。');
  if (quality !== 'best') {
    const limit = `[height<=${quality}]`;
    options.push('-f', `bv*${limit}+ba/b${limit}`);
  }
  if (format !== 'auto') options.push('--merge-output-format', format, '--remux-video', format);
  return { flags: options };
}

export async function resolveDownloader(subprocess, url, download, signal) {
  if (typeof url !== 'string' || !URL.canParse(url) || !['http:', 'https:'].includes(new URL(url).protocol)) {
    throw new Error('请提供 HTTP 或 HTTPS 视频链接。');
  }
  let executable;
  for (const name of download ? ['yt-dlp', 'ffmpeg', 'ffprobe'] : ['yt-dlp']) {
    try {
      const path = await subprocess.resolveExecutable(name, {}, signal);
      if (name === 'yt-dlp') executable = path;
    } catch (error) {
      signal.throwIfAborted();
      throw new Error(`Harness 找不到 ${name}，请在运行 Harness 的主机上安装并检查 PATH。`, { cause: error });
    }
  }
  return executable;
}

export async function runDownloader(subprocess, executable, cwd, url, signal, options, job) {
  const argv = [
    executable, '--ignore-config', '--no-cache-dir', '--no-playlist', '--playlist-items', '1',
    '--js-runtimes', 'node', '--no-colors',
  ];
  let stdin = 'ignore';
  if (!job || options.languages) {
    const { json, subtitleLogin } = await invoke(subprocess, [...argv, '--dump-json', '--simulate', '--write-subs', '--', url], cwd, signal);
    const info = JSON.parse(json);
    if (!job) return describe(info, subtitleLogin);
    if (subtitleLogin) throw new Error(subtitleLoginMessage);
    // 复用选轨时的元数据，避免重新请求视频页面或把临时媒体链接写入磁盘。
    stdin = { data: json };
    argv.push(
      '--load-info-json', '-', '--skip-download', '--write-subs', '--write-auto-subs',
      '--sub-langs', subtitleTracks(options.languages, info),
      '--sub-format', 'srt/vtt/best', '--convert-subs', 'srt',
    );
  }
  argv.push(
    '--quiet', '--progress', '--newline', '--progress-delta', '1',
    '--progress-template', 'download:dsh:%(progress._percent_str)s  %(progress._speed_str)s  ETA %(progress._eta_str)s',
    '--progress-template', 'postprocess:dsh:正在处理 %(progress.postprocessor)s',
    '--windows-filenames', '-o', '%(title).120B [%(id).48B].%(ext)s',
  );
  if (options.flags) argv.push(...options.flags, '--', url);
  return invoke(subprocess, argv, cwd, signal, job, stdin);
}

async function invoke(subprocess, argv, cwd, signal, job, stdin = 'ignore') {
  const proc = subprocess.spawn({
    argv, cwd, signal, graceMs: 2000,
    stdio: { stdin, stdout: job ? 'pipe' : { maxBytes: 16 * 1024 * 1024 }, stderr: 'pipe' },
  });
  let diagnostic = '';
  let subtitleLogin = false;
  for (const input of [proc.stdout, proc.stderr]) {
    if (!input) continue;
    const lines = createInterface({ input, crlfDelay: Infinity });
    lines.on('error', error => { diagnostic = error.message; });
    lines.on('line', line => {
      if (line.includes('Subtitles are only available when logged in')) subtitleLogin = true;
      if (line.startsWith('dsh:')) job?.updateProgress(line.slice(4).trim());
      else if (line.trim()) diagnostic = line.slice(-1000);
    });
  }
  const result = await proc.done;
  signal.throwIfAborted();
  if (result.exitCode !== 0) {
    throw new Error(diagnostic || `yt-dlp 退出，状态为 ${result.exitCode ?? result.signal}。`);
  }
  if (job) return;
  const { text, lossy } = proc.collected.stdout.readFrom(0);
  if (lossy) throw new Error('视频信息过大，无法读取。');
  if (!text.trim()) throw new Error(diagnostic || '未找到视频。');
  return { json: text, subtitleLogin };
}

function describe(info, subtitleLogin) {
  const lines = [info.title];
  if (info.duration_string) lines.push(`时长 ${info.duration_string}`);
  const streams = new Map();
  for (const f of info.formats ?? []) {
    if (f.vcodec === 'none' && f.acodec === 'none') continue;
    const kind = f.vcodec === 'none' ? '音频' : f.acodec === 'none' ? '仅视频' : '音视频';
    const label = [f.height && `${f.height}p`, f.ext, kind].filter(Boolean).join(' ');
    const size = f.filesize || f.filesize_approx;
    streams.set(label, size ? `${f.filesize ? '' : '约'}${sizeText(size)}` : '大小未知');
  }
  for (const [label, size] of streams) lines.push(`${label} · ${size}`);
  if (subtitleLogin) return [...lines, subtitleLoginMessage].join('\n');
  const subtitles = Object.keys(info.subtitles ?? {}).filter(lang => lang !== 'live_chat' && lang !== 'danmaku');
  const auto = Object.keys(info.automatic_captions ?? {});
  lines.push(`字幕  ${subtitles.join(', ') || '无'}`, `自动字幕  ${auto.join(', ') || '无'}`);
  return lines.join('\n');
}
