// SPDX-License-Identifier: GPL-3.0-or-later
// Experimental, standalone reference engine. Never writes launcher databases.
import * as fs from 'node:fs/promises';
import { createReadStream } from 'node:fs';
import path from 'node:path';
import { createHash, randomUUID } from 'node:crypto';

const VERSION = 1;
const ID = /^[a-z0-9][a-z0-9_-]{0,95}$/;
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const GAME = /^(steam-[1-9][0-9]{0,9}|(?:epic|gog|custom)-[a-z0-9][a-z0-9_-]{0,80})$/;
const HASH = /^[0-9a-f]{64}$/;
const MAX_FILES = 50000;
const MAX_BYTES = 8 * 1024 ** 3;
const kind = (message, code = 'INVALID') => Object.assign(new Error(message), { code });
const check = (value, message) => { if (!value) throw kind(message); };
const unique = xs => new Set(xs).size === xs.length;
const exists = async p => { try { await fs.lstat(p); return true; } catch (e) { if (e.code === 'ENOENT') return false; throw e; } };
const contained = (root, candidate) => {
  const rel = path.relative(root, candidate);
  return rel === '' || (!rel.startsWith('..' + path.sep) && rel !== '..' && !path.isAbsolute(rel));
};
function namePart(part) {
  check(typeof part === 'string' && part.length > 0 && part !== '.' && part !== '..' &&
    !/[<>:"/\\|?*\x00-\x1f]/.test(part) && !/[. ]$/.test(part) &&
    !/^(con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i.test(part), 'Unsafe filename: ' + part);
  return part;
}
function parts(relative) {
  check(typeof relative === 'string' && relative.length <= 2048, 'Invalid relative path');
  return relative.split('/').map(namePart);
}
function gameKey(game) { check(typeof game === 'string' && GAME.test(game), 'Use a verified game ID such as steam-1091500'); return game; }
function snapshotId(id) { check(typeof id === 'string' && UUID.test(id), 'Invalid snapshot ID'); return id; }
function deviceKey(device) { check(typeof device === 'string' && ID.test(device), 'Invalid device ID'); return device; }
async function dataRoot(cloud, game) {
  gameKey(game);
  check(cloud && path.isAbsolute(cloud), 'Cloud folder must be absolute');
  await fs.mkdir(cloud, { recursive: true });
  const real = await fs.realpath(cloud);
  let cursor = real;
  for (const part of ['aster-personal-sync-v1', game]) {
    cursor = path.join(cursor, part);
    await fs.mkdir(cursor, { recursive: false }).catch(e => { if (e.code !== 'EEXIST') throw e; });
    const stat = await fs.lstat(cursor);
    check(stat.isDirectory() && !stat.isSymbolicLink(), 'Invalid storage directory');
  }
  return cursor;
}
async function subdir(root, name) {
  const p = path.join(root, name);
  await fs.mkdir(p).catch(e => { if (e.code !== 'EEXIST') throw e; });
  const stat = await fs.lstat(p);
  check(stat.isDirectory() && !stat.isSymbolicLink(), 'Invalid storage directory');
  return p;
}
async function plainFile(root, relative) {
  let cur = root;
  const ps = parts(relative);
  for (let i = 0; i < ps.length; i++) {
    cur = path.join(cur, ps[i]);
    const st = await fs.lstat(cur);
    check(!st.isSymbolicLink() && (i === ps.length - 1 ? st.isFile() : st.isDirectory()), 'Unsafe or missing file: ' + relative);
  }
  return cur;
}
async function jsonFile(root, relative) {
  const file = await plainFile(root, relative);
  const st = await fs.stat(file);
  check(st.size <= 32 * 1024 ** 2, 'Metadata is too large');
  return JSON.parse(await fs.readFile(file, 'utf8'));
}
async function digest(file) {
  const h = createHash('sha256');
  for await (const chunk of createReadStream(file)) h.update(chunk);
  return h.digest('hex');
}
function manifestValid(m, id, game) {
  check(m && m.version === VERSION && m.game === game && m.id === id &&
    (m.parent === null || UUID.test(m.parent)) && m.parent !== id &&
    typeof m.device === 'string' && ID.test(m.device) &&
    Array.isArray(m.files) && m.files.length > 0 && m.files.length <= MAX_FILES, 'Invalid snapshot manifest: ' + id);
  let bytes = 0;
  const names = [];
  for (const f of m.files) {
    parts(f.path);
    check(Number.isSafeInteger(f.size) && f.size >= 0 && HASH.test(f.sha256), 'Invalid file entry');
    bytes += f.size; names.push(f.path.toLowerCase());
  }
  check(bytes <= MAX_BYTES && unique(names), 'Snapshot too large or case-conflicting paths');
  return m;
}
async function snapshots(root, game) {
  const dir = await subdir(root, 'snapshots');
  const list = [];
  for (const e of await fs.readdir(dir, { withFileTypes: true })) {
    if (!UUID.test(e.name)) continue;
    check(e.isDirectory() && !e.isSymbolicLink(), 'Invalid snapshot directory');
    const folder = path.join(dir, e.name);
    // A cloud client might still be transferring a committed snapshot.
    if (!(await exists(path.join(folder, 'manifest.json')))) throw kind('Snapshot transfer incomplete: ' + e.name, 'PENDING');
    list.push(manifestValid(await jsonFile(folder, 'manifest.json'), e.name, game));
  }
  const ids = new Set(list.map(m => m.id));
  const parents = new Set();
  const map = new Map(list.map(m => [m.id, m]));
  const visited = new Set();
  for (const m of list) {
    if (m.parent !== null && !ids.has(m.parent)) throw kind('Waiting for parent snapshot: ' + m.parent, 'PENDING');
    if (m.parent !== null) parents.add(m.parent);
    let current = m;
    const chain = new Set();
    while (current && !visited.has(current.id)) {
      check(!chain.has(current.id), 'Snapshot parent cycle');
      chain.add(current.id);
      current = current.parent === null ? null : map.get(current.parent);
    }
    for (const id of chain) visited.add(id);
  }
  return { dir, list, heads: list.filter(m => !parents.has(m.id)).map(m => m.id).sort() };
}
async function copyTree(source, destination) {
  const entries = [];
  let bytes = 0;
  async function visit(dir, relative = '') {
    const localNames = new Set();
    for (const e of (await fs.readdir(dir, { withFileTypes: true })).sort((a,b) => a.name.localeCompare(b.name))) {
      namePart(e.name);
      check(!localNames.has(e.name.toLowerCase()), 'Case-conflicting filenames');
      localNames.add(e.name.toLowerCase());
      const rel = relative ? relative + '/' + e.name : e.name;
      parts(rel);
      const src = path.join(dir, e.name);
      const dst = path.join(destination, ...parts(rel));
      const before = await fs.lstat(src);
      check(!before.isSymbolicLink(), 'Symbolic links are not supported: ' + rel);
      if (before.isDirectory()) { await fs.mkdir(dst); await visit(src, rel); continue; }
      check(before.isFile(), 'Unsupported save file type: ' + rel);
      bytes += before.size;
      check(entries.length < MAX_FILES && bytes <= MAX_BYTES, 'Snapshot exceeds proof-of-concept limits');
      await fs.copyFile(src, dst);
      const hash = await digest(dst);
      const after = await fs.lstat(src);
      check(after.isFile() && !after.isSymbolicLink() && before.size === after.size &&
        before.mtimeMs === after.mtimeMs && before.ctimeMs === after.ctimeMs &&
        hash === await digest(src), 'Save changed during backup: ' + rel);
      entries.push({ path: rel, size: before.size, sha256: hash });
    }
  }
  await visit(source);
  check(entries.length > 0, 'No save files found');
  return entries.sort((a,b) => a.path < b.path ? -1 : a.path > b.path ? 1 : 0);
}
function expectedHead(heads, parent) {
  if (heads.length > 1) throw kind('Multiple save heads; retain all versions and resolve manually', 'CONFLICT');
  if ((heads[0] ?? null) !== parent) throw kind('Remote head differs from your declared parent; restore or inspect first', 'CONFLICT');
}
export async function backup({ cloud, game, source, device, parent = null }) {
  deviceKey(device); if (parent !== null) snapshotId(parent);
  const root = await dataRoot(cloud, game);
  const real = await fs.realpath(source);
  check((await fs.stat(real)).isDirectory(), 'Source must be a directory');
  const storage = await fs.realpath(cloud);
  check(!contained(real, storage) && !contained(storage, real), 'Save and cloud directories must not overlap');
  const state = await snapshots(root, game);
  expectedHead(state.heads, parent);
  const id = randomUUID();
  const stageRoot = await subdir(root, 'staging');
  const stage = path.join(stageRoot, id);
  await fs.mkdir(stage);
  try {
    const filesDir = path.join(stage, 'files');
    await fs.mkdir(filesDir);
    const files = await copyTree(real, filesDir);
    const manifest = { version: VERSION, id, game, device, parent, createdAt: new Date().toISOString(), files };
    await fs.writeFile(path.join(stage, 'manifest.json'), JSON.stringify(manifest) + '\n', { flag: 'wx' });
    expectedHead((await snapshots(root, game)).heads, parent);
    await fs.rename(stage, path.join(state.dir, id));
    return { id, game, parent, files: files.length, status: 'stored-locally' };
  } finally { await fs.rm(stage, { recursive: true, force: true }); }
}
export async function restore({ cloud, game, id, destination }) {
  snapshotId(id);
  const root = await dataRoot(cloud, game);
  const state = await snapshots(root, game);
  const m = state.list.find(row => row.id === id);
  check(m, 'Snapshot does not exist');
  check(path.isAbsolute(destination), 'Restore destination must be absolute');
  const parent = await fs.realpath(path.dirname(destination));
  const dest = path.join(parent, namePart(path.basename(destination)));
  const storage = await fs.realpath(cloud);
  check(!contained(storage, dest) && !contained(dest, storage), 'Restore destination overlaps cloud directory');
  // Explicitly require a new folder; never overwrite a running game or live save.
  await fs.mkdir(dest);
  let complete = false;
  try {
    const filesRoot = path.join(state.dir, id, 'files');
    const st = await fs.lstat(filesRoot);
    check(st.isDirectory() && !st.isSymbolicLink(), 'Invalid snapshot file directory');
    for (const f of m.files) {
      const src = await plainFile(filesRoot, f.path);
      const out = path.join(dest, ...parts(f.path));
      await fs.mkdir(path.dirname(out), { recursive: true });
      await fs.copyFile(src, out, 1); // COPYFILE_EXCL
      check((await fs.stat(out)).size === f.size && await digest(out) === f.sha256, 'Snapshot checksum mismatch: ' + f.path);
    }
    complete = true;
    return { id, game, destination: dest, files: m.files.length, status: 'restored-to-new-folder' };
  } finally {
    if (!complete) await fs.rm(dest, { recursive: true, force: true });
  }
}
function normalizedUnlocks(unlocks) {
  check(Array.isArray(unlocks) && unlocks.length <= 100000, 'Invalid unlock collection');
  const map = new Map();
  for (const u of unlocks) {
    check(u && typeof u.id === 'string' && u.id.length > 0 && u.id.length <= 256 &&
      !/[\x00-\x1f]/.test(u.id) && (u.unlockedAt === null ||
      (Number.isSafeInteger(u.unlockedAt) && u.unlockedAt > 0 && u.unlockedAt <= 4102444800000)), 'Invalid achievement record (timestamp must be milliseconds or null)');
    const current = map.get(u.id);
    if (!current || (u.unlockedAt !== null && (current.unlockedAt === null || u.unlockedAt < current.unlockedAt))) {
      map.set(u.id, { id: u.id, unlockedAt: u.unlockedAt });
    }
  }
  return [...map.values()].sort((a,b) => a.id < b.id ? -1 : a.id > b.id ? 1 : 0);
}
export async function importUnlocks({ cloud, game, device, unlocks }) {
  deviceKey(device);
  const root = await dataRoot(cloud, game);
  const dir = await subdir(root, 'unlocks');
  const rows = normalizedUnlocks(unlocks);
  if (!rows.length) return { imported: 0 };
  const id = randomUUID();
  const tmp = path.join(dir, '.' + id + '.tmp');
  try {
    await fs.writeFile(tmp, JSON.stringify({ version: VERSION, id, game, device, unlocks: rows }) + '\n', { flag: 'wx' });
    await fs.rename(tmp, path.join(dir, id + '.json'));
  } finally { await fs.rm(tmp, { force: true }); }
  return { imported: rows.length, id };
}
export async function exportUnlocks({ cloud, game }) {
  const root = await dataRoot(cloud, game);
  const dir = await subdir(root, 'unlocks');
  const all = [];
  for (const e of await fs.readdir(dir, { withFileTypes: true })) {
    if (!e.name.endsWith('.json') || !UUID.test(e.name.slice(0,-5))) continue;
    const doc = await jsonFile(dir, e.name);
    check(doc.version === VERSION && doc.game === game && doc.id + '.json' === e.name, 'Invalid achievement batch');
    deviceKey(doc.device);
    all.push(...normalizedUnlocks(doc.unlocks));
    check(all.length <= 100000, 'Achievement history exceeds prototype limit');
  }
  return normalizedUnlocks(all);
}
export async function status({ cloud, game }) {
  const root = await dataRoot(cloud, game);
  const { heads, list } = await snapshots(root, game);
  return { game, heads, snapshots: list.map(({ id, parent, device, createdAt, files }) => ({ id, parent, device, createdAt, files: files.length })),
    achievements: (await exportUnlocks({ cloud, game })).length,
    state: heads.length > 1 ? 'conflict' : heads.length === 1 ? 'snapshot-present' : 'empty' };
}
