window.__ModuleLoader__.load({
  id: '@local/dsh-video-download',
  deps: [],
  factory() {
    async function readFile(workspaceFiles, sessionId, path, signal) {
      const parts = [];
      let offset = 0;
      let version;
      // 只传偏移量，让 Harness 用当前实例允许的分段大小读取。
      while (true) {
        const result = await workspaceFiles.readBytes(sessionId, path, { range: { offset } }, signal);
        if (!result.ok) throw new Error('无法读取下载文件。');
        const chunk = result.value;
        version ??= chunk.version;
        if (chunk.version !== version || chunk.offset !== offset || (!chunk.data.length && !chunk.eof)) {
          throw new Error('文件已变化或读取中断。');
        }
        parts.push(new Blob([new Uint8Array(chunk.data)]));
        offset += chunk.data.length;
        if (chunk.eof) return new Blob(parts, { type: 'application/octet-stream' });
      }
    }

    function registerMenu(ctx) {
      ctx.effect(() => ctx.contextMenus.register({
        id: 'video-download.save',
        target: 'file',
        order: 190,
        resolve: async ({ sessionId, path }) => {
          const match = /[\\/]dsh-video-[a-zA-Z0-9]{6}[\\/]([^\\/]+)$/.exec(path);
          if (!match) return [];
          return [{
            id: 'save',
            label: '保存到本机（分段下载）',
            icon: { key: 'file-actions.download' },
            failureLabel: '保存失败，请检查文件是否仍在并重试',
            async run() {
              const result = await ctx.fileActions.save({
                url: path,
                name: match[1],
                read: signal => readFile(ctx.remote.workspaceFiles, sessionId, path, signal),
              }, 'download');
              if (result.status !== 'cancelled') ctx.contextMenus.notify('已提交到本机下载', true);
            },
          }];
        },
      }), 'video-download: save file');
    }

    function apply(ctx) { ctx.inject(['contextMenus', 'fileActions', 'remote', 'remote:workspaceFiles'], registerMenu); }
    return { inject: [], apply };
  },
});
