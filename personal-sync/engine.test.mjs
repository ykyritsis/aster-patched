// SPDX-License-Identifier: GPL-3.0-or-later
import test from 'node:test';
import assert from 'node:assert/strict';
import * as fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { randomUUID } from 'node:crypto';
import { backup, restore, status, importUnlocks, exportUnlocks } from './engine.mjs';

async function fixture(t) {
  const root = await fs.mkdtemp(path.join(os.tmpdir(), 'aster-personal-sync-'));
  t.after(() => fs.rm(root, { recursive: true, force: true }));
  const cloud = path.join(root, 'cloud');
  const source = path.join(root, 'save');
  await fs.mkdir(source);
  await fs.mkdir(path.join(source, 'slot'));
  await fs.writeFile(path.join(source, 'slot', 'progress.bin'), 'level 1');
  return { root, cloud, source, game: 'steam-1091500', device: 'desktop' };
}
const snapshotRoot = f => path.join(f.cloud, 'aster-personal-sync-v1', f.game, 'snapshots');

test('first backup, status and restore to a new folder preserve bytes', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  assert.equal(first.status, 'stored-locally');
  assert.deepEqual((await status(f)).heads, [first.id]);
  const destination = path.join(f.root, 'ally');
  await restore({ ...f, id: first.id, destination });
  assert.equal(await fs.readFile(path.join(destination, 'slot', 'progress.bin'), 'utf8'), 'level 1');
});
test('second device can create a descendant; previous revision is retained', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  const destination = path.join(f.root, 'ally');
  await restore({ ...f, id: first.id, destination });
  await fs.writeFile(path.join(destination, 'slot', 'progress.bin'), 'level 2');
  const second = await backup({ ...f, source: destination, device: 'ally', parent: first.id });
  assert.deepEqual((await status(f)).heads, [second.id]);
  await restore({ ...f, id: first.id, destination: path.join(f.root, 'old') });
  assert.equal(await fs.readFile(path.join(f.root, 'old', 'slot', 'progress.bin'), 'utf8'), 'level 1');
});
test('stale parent fails closed and preserves remote snapshot', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  const second = await backup({ ...f, parent: first.id });
  await assert.rejects(backup({ ...f, parent: first.id }), { code: 'CONFLICT' });
  assert.deepEqual((await status(f)).heads, [second.id]);
});
test('simulated concurrent cloud branches are both preserved and block backup', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  const second = await backup({ ...f, parent: first.id });
  const alternate = randomUUID();
  const folder = path.join(snapshotRoot(f), alternate);
  await fs.cp(path.join(snapshotRoot(f), second.id), folder, { recursive: true });
  const mf = path.join(folder, 'manifest.json');
  const m = JSON.parse(await fs.readFile(mf, 'utf8'));
  await fs.writeFile(mf, JSON.stringify({ ...m, id: alternate, device: 'ally' }));
  const s = await status(f);
  assert.equal(s.state, 'conflict');
  assert.deepEqual(s.heads, [second.id, alternate].sort());
  await assert.rejects(backup({ ...f, parent: second.id }), { code: 'CONFLICT' });
});
test('restore never replaces an existing destination', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  await assert.rejects(restore({ ...f, id: first.id, destination: f.source }), { code: 'EEXIST' });
  assert.equal(await fs.readFile(path.join(f.source, 'slot', 'progress.bin'), 'utf8'), 'level 1');
});
test('corrupted snapshot fails checksum and removes incomplete destination', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  await fs.writeFile(path.join(snapshotRoot(f), first.id, 'files', 'slot', 'progress.bin'), 'corrupt');
  const destination = path.join(f.root, 'restore');
  await assert.rejects(restore({ ...f, id: first.id, destination }), /checksum mismatch/);
  await assert.rejects(fs.stat(destination), { code: 'ENOENT' });
});
test('reject path traversal in a cloud manifest', async t => {
  const f = await fixture(t);
  const first = await backup(f);
  const file = path.join(snapshotRoot(f), first.id, 'manifest.json');
  const manifest = JSON.parse(await fs.readFile(file, 'utf8'));
  manifest.files[0].path = '../escape';
  await fs.writeFile(file, JSON.stringify(manifest));
  await assert.rejects(status(f), /Unsafe filename/);
});
test('cloud and source cannot overlap', async t => {
  const f = await fixture(t);
  await assert.rejects(backup({ ...f, cloud: path.join(f.source, 'cloud') }), /must not overlap/);
});
test('pending cloud transfer fails closed', async t => {
  const f = await fixture(t);
  await backup(f);
  await fs.mkdir(path.join(snapshotRoot(f), randomUUID()));
  await assert.rejects(status(f), { code: 'PENDING' });
});
test('merges achievements across devices, earliest timestamp wins and unknown is preserved', async t => {
  const f = await fixture(t);
  await importUnlocks({ ...f, unlocks: [{ id: 'FIRST', unlockedAt: 1700000000000 }, { id: 'SECOND', unlockedAt: null }] });
  await importUnlocks({ ...f, device: 'ally', unlocks: [{ id: 'FIRST', unlockedAt: 1690000000000 }, { id: 'THIRD', unlockedAt: null }] });
  assert.deepEqual(await exportUnlocks(f), [
    { id: 'FIRST', unlockedAt: 1690000000000 },
    { id: 'SECOND', unlockedAt: null },
    { id: 'THIRD', unlockedAt: null },
  ]);
  assert.equal((await status(f)).achievements, 3);
});
test('game IDs and malformed achievement timestamps are rejected', async t => {
  const f = await fixture(t);
  await assert.rejects(status({ ...f, game: '../bad' }), /verified game ID/);
  await assert.rejects(importUnlocks({ ...f, unlocks: [{ id: 'X', unlockedAt: -1 }] }), /Invalid achievement/);
});
test('symbolic links in source are rejected', async t => {
  const f = await fixture(t);
  try { await fs.symlink(path.join(f.source, 'slot', 'progress.bin'), path.join(f.source, 'link')); }
  catch (error) { if (process.platform === 'win32' && error.code === 'EPERM') return t.skip('Creating a symlink requires Windows Developer Mode or privilege'); throw error; }
  await assert.rejects(backup(f), /Symbolic links/);
});
