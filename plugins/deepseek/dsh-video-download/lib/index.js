import { mkdir, mkdtemp, readdir, rm, stat } from 'node:fs/promises';
import { join } from 'node:path';
import Schema from '@deepseek-ai/schemastery';
import { downloadOptions, formats, modes, qualities, resolveDownloader, runDownloader, sizeText } from './yt-dlp.js';

export const name = 'video-download';
export const inject = ['tools', 'agents', 'sessionProjections', 'sandboxPolicy', 'fs', 'subprocess', 'jobs'];

export const Config = Schema.object({
  outputDirectory: Schema.string().default('downloads').description('保存目录，相对路径以会话工作目录为准，也可填写允许写入的绝对路径'),
  quality: Schema.union(qualities).default('best').description('默认视频清晰度上限，best 表示最高可用画质'),
  format: Schema.union(formats).default('auto').description('默认视频封装格式，auto 由 yt-dlp 选择'),
});

const url = { type: 'string', description: '单条视频的 HTTP 或 HTTPS 链接' };
const labels = { video: '下载视频', audio: '提取音频', subtitles: '下载字幕' };

function workingDirectory(ctx, exec) {
  const service = ctx.get('workingDirectory');
  if (service) return service.ensure(exec.agent, exec.signal);
  return ctx.sandboxPolicy.resolve({ session: exec.agent.session }).workspaceRoot;
}

async function outputRoot(ctx, session, cwd, directory, signal) {
  const policy = ctx.sandboxPolicy.resolve({ session });
  if (policy.mode === 'read-only') throw new Error('当前会话为只读模式，无法保存文件。');
  const target = await ctx.fs.resolve(directory, { cwd, signal });
  if (policy.mode === 'workspace-write') {
    const roots = [policy.workspaceRoot, ...(policy.additionalWritableRoots ?? [])];
    const allowed = await Promise.all(roots.map(root => ctx.fs.resolve(root, { signal })));
    if (!allowed.some(root => ctx.fs.contains(root, target))) {
      throw new Error('保存目录超出当前会话可写范围，请在插件设置中修改保存目录。');
    }
  }
  return ctx.fs.processPath(target);
}

async function download(ctx, args, root, executable, options, signal, job) {
  job.updateProgress('正在解析视频');
  signal.throwIfAborted();
  await mkdir(root, { recursive: true });
  const cwd = await mkdtemp(join(root, 'dsh-video-'));
  try {
    await runDownloader(ctx.subprocess, executable, cwd, args.url, signal, options, job);
    await rm(join(cwd, '.partial'), { recursive: true, force: true });
    const files = [];
    for (const entry of await readdir(cwd, { withFileTypes: true })) {
      if (!entry.isFile()) continue;
      if (args.mode === 'subtitles' && !entry.name.endsWith('.srt')) continue;
      const path = join(cwd, entry.name);
      const { size } = await stat(path);
      if (size) files.push({ path, bytes: size });
    }
    signal.throwIfAborted();
    if (!files.length) {
      throw new Error(args.mode === 'subtitles' ? '未找到所选字幕，请先用 video_info 查看可用语言。' : '未生成媒体文件。');
    }
    return files;
  } catch (error) {
    await rm(cwd, { recursive: true, force: true });
    throw error;
  }
}

async function runJob(ctx, exec, label, start) {
  const controller = new AbortController();
  const signal = AbortSignal.any([exec.signal, controller.signal]);
  const owner = exec.agent.id;
  let work;
  const id = ctx.jobs.start({
    kind: 'video', label, owner,
    toolCall: { callId: exec.callId, rootCallId: exec.rootCallId },
    run(job) {
      work = start(signal, job);
      return {
        cancel: () => controller.abort(),
        done: work.then(
          () => ({ status: 'completed' }),
          error => signal.aborted ? { status: 'killed' } : { status: 'failed', detail: error.message },
        ),
      };
    },
  });
  // 前台调用自行返回结果，等待任务结算可避免额外发送后台完成通知。
  await ctx.jobs.wait(id, 24 * 60 * 60 * 1000, owner);
  return work;
}

export function apply(ctx, config) {
  const pending = new WeakMap();

  ctx.tools.register({
    name: 'video_info',
    description: '查看 YouTube、B 站、X 等视频的标题、时长、可用清晰度、格式、分轨大小和字幕语言。不会下载媒体。',
    parameters: { type: 'object', properties: { url }, required: ['url'], additionalProperties: false },
    output: {
      schema: { type: 'object', properties: { text: { type: 'string' } }, required: ['text'] },
      render: (_args, result) => [{ type: 'text', text: result.text }],
    },
    presentCall: args => ({ card: 'generic', title: '查看视频信息', rawInput: args }),
    isConcurrencySafe: () => true,
    async execute({ url }, exec) {
      if (!exec.agent) throw new Error('请在会话中查询视频信息。');
      const cwd = await workingDirectory(ctx, exec);
      const executable = await resolveDownloader(ctx.subprocess, url, false, exec.signal);
      const text = await runDownloader(ctx.subprocess, executable, cwd, url, exec.signal);
      return { text };
    },
  });

  ctx.tools.register({
    name: 'video_download',
    description: '将用户有权下载的单条视频、MP3 音频或 SRT 字幕保存到插件设置的目录。成功后自动在会话中交付文件，无需再次 present。',
    parameters: {
      type: 'object',
      properties: {
        url,
        mode: { type: 'string', enum: modes, description: '默认 video，audio 仅提取音频，subtitles 仅下载字幕' },
        quality: { type: 'string', enum: qualities, description: '仅视频。清晰度上限，例如 1080，省略时沿用插件设置' },
        format: { type: 'string', enum: formats, description: '仅视频。封装格式，省略时沿用插件设置' },
        languages: {
          type: 'array', items: { type: 'string' },
          description: '仅字幕。语言代码列表，默认 ["zh"]。中英文用 ["zh","en"]，也可指定 video_info 返回的具体代码',
        },
      },
      required: ['url'],
      additionalProperties: false,
    },
    output: {
      schema: {
        type: 'object', required: ['files'],
        properties: {
          files: {
            type: 'array',
            items: {
              type: 'object', required: ['path', 'bytes'],
              properties: { path: { type: 'string' }, bytes: { type: 'integer' } },
            },
          },
        },
      },
      render: (_args, result) => [{
        type: 'text',
        text: result.files.map(file => `已保存 ${file.path}（${sizeText(file.bytes)}）`).join('\n'),
      }],
    },
    presentCall: args => ({ card: 'generic', title: labels[args.mode ?? 'video'], rawInput: args }),
    async execute(args, exec) {
      if (!exec.agent) throw new Error('请在会话中发起下载。');
      const { session } = exec.agent;
      const boundary = ctx.agents.turnBoundaryOf?.(session) ?? ctx.sessionProjections.stateOf(session, 'turnBoundary');
      if (!boundary || boundary.openTurnStartSeq === null) throw new Error('请在会话中发起下载。');
      const options = downloadOptions(args, config);
      const cwd = await workingDirectory(ctx, exec);
      const root = await outputRoot(ctx, session, cwd, config.outputDirectory, exec.signal);
      const executable = await resolveDownloader(ctx.subprocess, args.url, true, exec.signal);
      const label = labels[args.mode ?? 'video'];
      const files = await runJob(ctx, exec, label, (signal, job) =>
        download(ctx, args, root, executable, options, signal, job));
      pending.set(exec, { session, turn: boundary.lastTurn, files: files.map(({ path }) => ({ path })) });
      return { files };
    },
  });

  ctx.on('tools/result', (exec, result) => {
    const delivery = pending.get(exec);
    pending.delete(exec);
    if (!delivery || result.isError) return;
    const { session, turn, files } = delivery;
    session.append('deliverables/presented', { turn, callId: exec.callId, files });
  });
}
