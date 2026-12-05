#!/usr/bin/env node
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import readline from 'node:readline/promises';
import { stdin as input, stdout as output } from 'node:process';
import { fileURLToPath } from 'node:url';

const scriptPath = fs.realpathSync(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(path.dirname(scriptPath), '..');
const skillsDir = path.join(repoRoot, 'skills');
const systemTargetDir = path.join(os.homedir(), '.agents', 'skills');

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

function formatStatusTag(status) {
  if (status === 'same') return ' [已链接]';
  if (status === 'other-symlink') return ' [已有其他软链接]';
  if (status === 'conflict') return ' [存在同名文件/目录]';
  return '';
}

function parseSelection(answer, max) {
  const trimmed = answer.trim().toLowerCase();
  if (!trimmed) return null;
  if (trimmed === 'q' || trimmed === 'quit') return 'quit';
  if (trimmed === 'a' || trimmed === 'all') {
    return Array.from({ length: max }, (_, index) => index);
  }
  const parts = trimmed.split(/[\s,，]+/).filter(Boolean);
  const indices = [];
  const seen = new Set();
  for (const part of parts) {
    if (!/^\d+$/.test(part)) return null;
    const num = Number(part);
    if (num < 1 || num > max) return null;
    const idx = num - 1;
    if (!seen.has(idx)) {
      seen.add(idx);
      indices.push(idx);
    }
  }
  return indices.length > 0 ? indices : null;
}

async function promptTargetDir(rl) {
  const cwdTargetDir = path.join(process.cwd(), '.agents', 'skills');
  console.log('选择软链接目标目录:');
  console.log(`  1. 系统 .agents 目录 (${systemTargetDir}/<skill>)`);
  console.log(`  2. 当前目录 .agents (${cwdTargetDir}/<skill>)`);

  while (true) {
    const answer = (await rl.question('请输入选项 [1/2] (q 退出): ')).trim().toLowerCase();
    if (answer === 'q' || answer === 'quit') return null;
    if (answer === '1') return systemTargetDir;
    if (answer === '2') return cwdTargetDir;
    console.log('无效选项，请输入 1、2 或 q。');
  }
}

async function promptSkills(rl, skills, targetBaseDir) {
  console.log(`\n可链接的 Skill (目标: ${targetBaseDir}):`);
  skills.forEach((skill, index) => {
    const targetPath = path.join(targetBaseDir, skill.name);
    const { status } = inspectTarget(targetPath, skill.sourcePath);
    const desc = skill.description ? ` - ${skill.description}` : '';
    console.log(`  ${index + 1}. ${skill.name}${desc}${formatStatusTag(status)}`);
  });

  while (true) {
    const answer = await rl.question('请输入编号 (如 1 或 1,2，输入 all 全选，q 退出): ');
    const parsed = parseSelection(answer, skills.length);
    if (parsed === 'quit') return null;
    if (parsed) return parsed.map((idx) => skills[idx]);
    console.log('输入无效，请输入有效编号、all 或 q。');
  }
}

async function linkSkill(rl, skill, targetBaseDir) {
  const targetPath = path.join(targetBaseDir, skill.name);
  const inspected = inspectTarget(targetPath, skill.sourcePath);

  if (inspected.status === 'same') {
    console.log(`[已存在] ${targetPath} -> ${skill.sourcePath}`);
    return;
  }

  if (inspected.status === 'conflict') {
    console.log(`[跳过] ${targetPath} 已存在非软链接的文件或目录，请手动处理。`);
    return;
  }

  if (inspected.status === 'other-symlink') {
    const answer = (
      await rl.question(
        `${targetPath} 已是指向 ${inspected.currentTarget} 的软链接，是否覆盖? [y/N]: `
      )
    )
      .trim()
      .toLowerCase();
    if (answer !== 'y' && answer !== 'yes') {
      console.log(`[已跳过] ${targetPath}`);
      return;
    }
    fs.unlinkSync(targetPath);
  }

  fs.symlinkSync(skill.sourcePath, targetPath, 'dir');
  console.log(`[已创建] ${targetPath} -> ${skill.sourcePath}`);
}

async function main() {
  const skills = discoverSkills();
  if (skills.length === 0) {
    console.log(`未在 ${skillsDir} 中找到包含 SKILL.md 的 Skill。`);
    return;
  }

  const rl = readline.createInterface({ input, output });
  try {
    const targetBaseDir = await promptTargetDir(rl);
    if (!targetBaseDir) return;

    const selected = await promptSkills(rl, skills, targetBaseDir);
    if (!selected) return;

    fs.mkdirSync(targetBaseDir, { recursive: true });
    console.log('');
    for (const skill of selected) {
      await linkSkill(rl, skill, targetBaseDir);
    }
  } finally {
    rl.close();
  }
}

main().catch((error) => {
  if (error && (error.code === 'ABORT_ERR' || error.code === 'ERR_USE_AFTER_CLOSE')) {
    return;
  }
  console.error(error instanceof Error ? error.message : String(error));
  process.exitCode = 1;
});
