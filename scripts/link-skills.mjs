#!/usr/bin/env node
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import readline from 'node:readline';
import { stdin as input, stdout as output } from 'node:process';
import { fileURLToPath } from 'node:url';

const scriptPath = fs.realpathSync(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(path.dirname(scriptPath), '..');
const skillsDir = path.join(repoRoot, 'skills');
const homeDir = os.homedir();
const systemTargetDir = path.join(homeDir, '.agents', 'skills');

const useColor = Boolean(output.isTTY) && !('NO_COLOR' in process.env);
const style = {
  bold: (s) => (useColor ? `\x1b[1m${s}\x1b[0m` : s),
  dim: (s) => (useColor ? `\x1b[2m${s}\x1b[0m` : s),
  cyan: (s) => (useColor ? `\x1b[36m${s}\x1b[0m` : s),
  green: (s) => (useColor ? `\x1b[32m${s}\x1b[0m` : s),
  yellow: (s) => (useColor ? `\x1b[33m${s}\x1b[0m` : s),
  red: (s) => (useColor ? `\x1b[31m${s}\x1b[0m` : s),
};

function charWidth(codePoint) {
  if (
    (codePoint >= 0x1100 && codePoint <= 0x115f) ||
    codePoint === 0x2329 ||
    codePoint === 0x232a ||
    (codePoint >= 0x2e80 && codePoint <= 0x303e) ||
    (codePoint >= 0x3040 && codePoint <= 0xa4cf) ||
    (codePoint >= 0xac00 && codePoint <= 0xd7a3) ||
    (codePoint >= 0xf900 && codePoint <= 0xfaff) ||
    (codePoint >= 0xfe10 && codePoint <= 0xfe19) ||
    (codePoint >= 0xfe30 && codePoint <= 0xfe6f) ||
    (codePoint >= 0xff00 && codePoint <= 0xff60) ||
    (codePoint >= 0xffe0 && codePoint <= 0xffe6) ||
    (codePoint >= 0x20000 && codePoint <= 0x3fffd)
  ) {
    return 2;
  }
  return 1;
}

function displayWidth(text) {
  let width = 0;
  for (const ch of text) {
    width += charWidth(ch.codePointAt(0));
  }
  return width;
}

function padEndDisplay(text, targetWidth) {
  const diff = targetWidth - displayWidth(text);
  return diff > 0 ? text + ' '.repeat(diff) : text;
}

function truncateDisplay(text, maxWidth) {
  if (maxWidth <= 0) return '';
  if (displayWidth(text) <= maxWidth) return text;
  if (maxWidth === 1) return '…';
  let result = '';
  let width = 0;
  for (const ch of text) {
    const w = charWidth(ch.codePointAt(0));
    if (width + w > maxWidth - 1) break;
    result += ch;
    width += w;
  }
  return `${result}…`;
}

function wrapDisplay(text, maxWidth) {
  if (!text) return [];
  if (maxWidth <= 2) return [text];
  const lines = [];
  let current = '';
  let width = 0;
  for (const ch of text) {
    const w = charWidth(ch.codePointAt(0));
    if (width + w > maxWidth && current) {
      lines.push(current);
      current = ch === ' ' ? '' : ch;
      width = ch === ' ' ? 0 : w;
    } else {
      current += ch;
      width += w;
    }
  }
  if (current) lines.push(current);
  return lines;
}

function formatDisplayPath(fullPath) {
  if (fullPath === homeDir) return '~';
  if (fullPath.startsWith(`${homeDir}${path.sep}`)) {
    return `~${fullPath.slice(homeDir.length)}`;
  }
  return fullPath;
}

function readSkillDescription(skillMdPath) {
  const content = fs.readFileSync(skillMdPath, 'utf8');
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---/);
  if (!match) return '';
  const descLine = match[1]
    .split(/\r?\n/)
    .find((line) => /^description\s*:/.test(line));
  if (!descLine) return '';
  const raw = descLine.replace(/^description\s*:/, '').trim();
  if (!raw || raw === '|' || raw === '>' || raw === '|-' || raw === '>-') return '';
  return raw.replace(/^['"]|['"]$/g, '');
}

function discoverSkills() {
  if (!fs.existsSync(skillsDir)) return [];
  const entries = fs.readdirSync(skillsDir, { withFileTypes: true });
  const skills = [];
  for (const entry of entries) {
    if (!entry.isDirectory() && !entry.isSymbolicLink()) continue;
    const skillPath = path.join(skillsDir, entry.name);
    let stat;
    try {
      stat = fs.statSync(skillPath);
    } catch {
      continue;
    }
    if (!stat.isDirectory()) continue;
    const skillMdPath = path.join(skillPath, 'SKILL.md');
    if (!fs.existsSync(skillMdPath) || !fs.statSync(skillMdPath).isFile()) continue;
    skills.push({
      name: entry.name,
      sourcePath: skillPath,
      description: readSkillDescription(skillMdPath),
    });
  }
  return skills.sort((a, b) => a.name.localeCompare(b.name));
}

function inspectTarget(targetPath, sourcePath) {
  let stat;
  try {
    stat = fs.lstatSync(targetPath);
  } catch (error) {
    if (error && error.code === 'ENOENT') return { status: 'none' };
    throw error;
  }
  if (!stat.isSymbolicLink()) {
    return { status: 'conflict' };
  }
  const rawLink = fs.readlinkSync(targetPath);
  const resolvedLink = path.resolve(path.dirname(targetPath), rawLink);
  if (resolvedLink === path.resolve(sourcePath)) {
    return { status: 'same', currentTarget: rawLink };
  }
  return { status: 'other-symlink', currentTarget: rawLink };
}

function getStatusBadge(status) {
  if (status === 'same') return { text: '已链接', color: style.green };
  if (status === 'other-symlink') return { text: '其他软链接', color: style.yellow };
  if (status === 'conflict') return { text: '同名冲突', color: style.red };
  return { text: '', color: (s) => s };
}

let cursorHidden = false;
process.on('exit', () => {
  if (cursorHidden && output.isTTY) {
    output.write('\x1b[?25h');
  }
});

function runPrompt({ render, onKey }) {
  return new Promise((resolve) => {
    const wasRaw = input.isRaw;
    input.setRawMode(true);
    input.resume();
    output.write('\x1b[?25l');
    cursorHidden = true;

    let renderedLines = 0;

    const clearBlock = () => {
      if (renderedLines === 0) return;
      output.write('\r');
      if (renderedLines > 1) {
        output.write(`\x1b[${renderedLines - 1}A`);
      }
      output.write('\x1b[J');
      renderedLines = 0;
    };

    const draw = () => {
      clearBlock();
      const width = Math.max(40, (output.columns || 80) - 1);
      const lines = render(width);
      output.write(lines.join('\n'));
      renderedLines = lines.length;
    };

    const finish = (result, summaryLine) => {
      clearBlock();
      input.off('keypress', handleKeypress);
      output.off('resize', draw);
      input.setRawMode(Boolean(wasRaw));
      input.pause();
      output.write('\x1b[?25h');
      cursorHidden = false;
      if (summaryLine) {
        output.write(`${summaryLine}\n`);
      }
      resolve(result);
    };

    const handleKeypress = (str, key = {}) => {
      if ((key.ctrl && key.name === 'c') || key.name === 'escape' || key.name === 'q') {
        finish(null, `${style.yellow('!')} ${style.dim('已取消')}`);
        return;
      }
      const action = onKey(str, key);
      if (action && action.done) {
        finish(action.value, action.summary);
        return;
      }
      draw();
    };

    input.on('keypress', handleKeypress);
    output.on('resize', draw);
    draw();
  });
}

async function promptTargetDir() {
  const cwdTargetDir = path.join(process.cwd(), '.agents', 'skills');
  const options = [
    {
      label: '系统目录',
      dir: systemTargetDir,
    },
    {
      label: '当前目录',
      dir: cwdTargetDir,
    },
  ];
  let cursor = 0;

  return runPrompt({
    render(width) {
      const lines = [
        `${style.cyan('◆')} ${style.bold('选择软链接目标目录')}`,
        '',
      ];
      options.forEach((option, index) => {
        const active = index === cursor;
        const pointer = active ? style.cyan('❯') : ' ';
        const radio = active ? style.cyan('●') : style.dim('○');
        const label = active ? style.bold(style.cyan(option.label)) : option.label;
        const pathBudget = width - (2 + 2 + 2 + displayWidth(option.label) + 2);
        const dirText = truncateDisplay(formatDisplayPath(option.dir), pathBudget);
        lines.push(`  ${pointer} ${radio} ${label}  ${style.dim(dirText)}`);
      });
      lines.push('');
      lines.push(style.dim(truncateDisplay('  ↑/↓ 切换 · Enter 确认 · q 退出', width)));
      return lines;
    },
    onKey(_str, key) {
      if (key.name === 'up' || key.name === 'k') {
        cursor = (cursor - 1 + options.length) % options.length;
      } else if (key.name === 'down' || key.name === 'j') {
        cursor = (cursor + 1) % options.length;
      } else if (key.name === 'return' || key.name === 'enter') {
        const chosen = options[cursor];
        return {
          done: true,
          value: chosen.dir,
          summary: `${style.green('✓')} ${style.bold('目标目录')}  ${style.dim(formatDisplayPath(chosen.dir))}`,
        };
      }
      return null;
    },
  });
}

async function promptSkills(skills, targetBaseDir) {
  const items = skills.map((skill) => {
    const targetPath = path.join(targetBaseDir, skill.name);
    const inspected = inspectTarget(targetPath, skill.sourcePath);
    return {
      ...skill,
      targetPath,
      inspected,
      badge: getStatusBadge(inspected.status),
    };
  });

  const nameColWidth = Math.max(...items.map((item) => displayWidth(item.name)));
  const badgeColWidth = Math.max(0, ...items.map((item) => displayWidth(item.badge.text)));
  const selected = new Set();
  let cursor = 0;
  let notice = '';

  return runPrompt({
    render(width) {
      const lines = [
        `${style.cyan('◆')} ${style.bold('选择要链接的 Skill')}`,
        '',
      ];

      items.forEach((item, index) => {
        const active = index === cursor;
        const checked = selected.has(index);
        const pointer = active ? style.cyan('❯') : ' ';
        const checkbox = checked ? style.green('[✓]') : style.dim('[ ]');
        const paddedName = padEndDisplay(item.name, nameColWidth);
        const styledName = active ? style.bold(style.cyan(paddedName)) : paddedName;

        let statusPart = '';
        let usedWidth = 2 + 2 + 4 + nameColWidth;
        if (badgeColWidth > 0) {
          const paddedBadge = padEndDisplay(item.badge.text, badgeColWidth);
          statusPart = `  ${item.badge.text ? item.badge.color(paddedBadge) : paddedBadge}`;
          usedWidth += 2 + badgeColWidth;
        }

        let descPart = '';
        const descBudget = width - usedWidth - 2;
        if (item.description && descBudget >= 8) {
          descPart = `  ${style.dim(truncateDisplay(item.description, descBudget))}`;
        }

        lines.push(`  ${pointer} ${checkbox} ${styledName}${statusPart}${descPart}`);
      });

      const current = items[cursor];
      if (current.description || current.inspected.status === 'other-symlink') {
        lines.push('');
        const detailWidth = Math.max(10, width - 6);
        if (current.description) {
          const descLines = wrapDisplay(current.description, detailWidth);
          for (const descLine of descLines) {
            lines.push(`  ${style.dim(`│ ${descLine}`)}`);
          }
        }
        if (current.inspected.status === 'other-symlink') {
          const linkText = truncateDisplay(
            `当前指向: ${formatDisplayPath(current.inspected.currentTarget)}`,
            detailWidth
          );
          lines.push(`  ${style.dim('│')} ${style.yellow(linkText)}`);
        }
      }

      lines.push('');
      if (notice) {
        lines.push(`  ${style.yellow(truncateDisplay(notice, width - 2))}`);
      }
      const footer = `  ↑/↓ 移动 · Space 勾选 · a 全选 · Enter 确认 · q 退出  (已选 ${selected.size}/${items.length})`;
      lines.push(style.dim(truncateDisplay(footer, width)));
      return lines;
    },
    onKey(str, key) {
      notice = '';
      if (key.name === 'up' || key.name === 'k') {
        cursor = (cursor - 1 + items.length) % items.length;
      } else if (key.name === 'down' || key.name === 'j') {
        cursor = (cursor + 1) % items.length;
      } else if (key.name === 'space' || str === ' ') {
        if (selected.has(cursor)) {
          selected.delete(cursor);
        } else {
          selected.add(cursor);
        }
      } else if (key.name === 'a') {
        if (selected.size === items.length) {
          selected.clear();
        } else {
          items.forEach((_, idx) => selected.add(idx));
        }
      } else if (key.name === 'return' || key.name === 'enter') {
        if (selected.size === 0) {
          notice = '请先按 Space 勾选至少一个 Skill';
          return null;
        }
        const chosen = items.filter((_, idx) => selected.has(idx));
        return {
          done: true,
          value: chosen,
          summary: `${style.green('✓')} ${style.bold('已选 Skill')}  ${style.dim(chosen.map((s) => s.name).join(', '))}`,
        };
      }
      return null;
    },
  });
}

async function promptOverwrite(targetPath, currentTarget) {
  let overwrite = false;

  return runPrompt({
    render(width) {
      const title = truncateDisplay(`覆盖已有软链接? ${formatDisplayPath(targetPath)}`, width - 2);
      const currentLine = truncateDisplay(
        `当前指向: ${formatDisplayPath(currentTarget)}`,
        width - 4
      );
      const skipLabel = !overwrite
        ? `${style.cyan('❯ ●')} ${style.bold(style.cyan('跳过'))}`
        : `  ${style.dim('○ 跳过')}`;
      const overwriteLabel = overwrite
        ? `${style.yellow('❯ ●')} ${style.bold(style.yellow('覆盖'))}`
        : `  ${style.dim('○ 覆盖')}`;

      return [
        `${style.yellow('◆')} ${style.bold(title)}`,
        `  ${style.dim(currentLine)}`,
        '',
        `  ${skipLabel}    ${overwriteLabel}`,
        '',
        style.dim(truncateDisplay('  ←/→ 切换 · y/n 快捷选择 · Enter 确认 · q 退出', width)),
      ];
    },
    onKey(_str, key) {
      if (
        key.name === 'left' ||
        key.name === 'right' ||
        key.name === 'up' ||
        key.name === 'down' ||
        key.name === 'tab' ||
        key.name === 'h' ||
        key.name === 'l'
      ) {
        overwrite = !overwrite;
      } else if (key.name === 'y') {
        return { done: true, value: true };
      } else if (key.name === 'n') {
        return { done: true, value: false };
      } else if (key.name === 'return' || key.name === 'enter') {
        return { done: true, value: overwrite };
      }
      return null;
    },
  });
}

async function linkSkill(skill, targetBaseDir) {
  const targetPath = path.join(targetBaseDir, skill.name);
  const displayTarget = formatDisplayPath(targetPath);
  const inspected = inspectTarget(targetPath, skill.sourcePath);

  if (inspected.status === 'same') {
    console.log(`${style.dim('·')} ${style.dim('已链接')}  ${displayTarget}`);
    return true;
  }

  if (inspected.status === 'conflict') {
    console.log(`${style.red('✗')} ${style.red('冲突')}    ${displayTarget} ${style.dim('(存在同名非软链接文件/目录，请手动处理)')}`);
    return true;
  }

  if (inspected.status === 'other-symlink') {
    const confirmed = await promptOverwrite(targetPath, inspected.currentTarget);
    if (confirmed === null) return false;
    if (!confirmed) {
      console.log(`${style.yellow('!')} ${style.yellow('已跳过')}  ${displayTarget}`);
      return true;
    }
    fs.unlinkSync(targetPath);
  }

  fs.symlinkSync(skill.sourcePath, targetPath, 'dir');
  console.log(`${style.green('✓')} ${style.green('已创建')}  ${displayTarget} ${style.dim(`-> ${formatDisplayPath(skill.sourcePath)}`)}`);
  return true;
}

async function main() {
  if (!input.isTTY || !output.isTTY) {
    console.error('此脚本需要在交互式终端中运行。');
    process.exitCode = 1;
    return;
  }

  const skills = discoverSkills();
  if (skills.length === 0) {
    console.log(`未在 ${skillsDir} 中找到包含 SKILL.md 的 Skill。`);
    return;
  }

  readline.emitKeypressEvents(input);

  const targetBaseDir = await promptTargetDir();
  if (!targetBaseDir) return;

  const selected = await promptSkills(skills, targetBaseDir);
  if (!selected) return;

  fs.mkdirSync(targetBaseDir, { recursive: true });
  console.log('');
  for (const skill of selected) {
    const ok = await linkSkill(skill, targetBaseDir);
    if (!ok) return;
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error));
  process.exitCode = 1;
});
