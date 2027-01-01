// SPDX-License-Identifier: GPL-3.0-or-later
import test from 'node:test';
import assert from 'node:assert/strict';
import { nightjarEnvelope, nightjarHosts, nightjarGames, moonlightGames, gameKey, launchArgs, updateLibrary } from './contracts.mjs';

const packet = data => JSON.stringify({ interface: 1, nightjar: '8.3.1', ok: true, ...data });
const host = { id: 'host-a', name: 'Gaming PC', state: 'on', can_wake: true };
const rawGame = { id: 42, uuid: 'app-a', name: 'Example Game', hidden: false, running: false, cover: 'C:\\cache\\42.img' };
const njHost = () => nightjarHosts(packet({ hosts: [host] }))[0];
const njList = (games = [rawGame], live = true) => nightjarGames(packet({ host: host.id, live, games }), host.id);
const header = 'Name, ID, HDR Support, App Collection Game, Hidden, Direct Launch, Boxart URL\n';
const moonRow = '"Game, Deluxe",42,true,false,false,true,"file:///C:/cache/art.png"\n';
const mlHost = { client: 'moonlight', id: 'host-a', state: 'reachable' };

test('Nightjar host list uses paired stable IDs, not display names', () => {
  const h = njHost();
  assert.deepEqual(h, { client: 'nightjar', id: 'host-a', name: 'Gaming PC', state: 'on', canWake: true, running: null });
});
test('Nightjar ignores unknown fields and treats unknown states as unknown', () => {
  const [h] = nightjarHosts(packet({ hosts: [{ ...host, state: 'future-state', unknown: 'ignored' }] }));
  assert.equal(h.state, 'unknown');
});
test('Nightjar version and schema errors fail closed', () => {
  assert.throws(() => nightjarEnvelope('', 64), { code: 'unsupported_interface' });
  assert.throws(() => nightjarEnvelope(packet({ interface: 2 }), 0), { code: 'unsupported_interface' });
  assert.throws(() => nightjarEnvelope('junk', 0), { code: 'invalid_output' });
  assert.throws(() => nightjarEnvelope(packet({}), 1), { code: 'provider_error' });
});
test('Nightjar provider failure exposes only stable code', () => {
  const p = packet({ ok: false, error: { code: 'unpaired', message: 'private host address' } });
  assert.throws(() => nightjarEnvelope(p, 1), e => e.code === 'unpaired' && !e.message.includes('private'));
});
test('Nightjar game list rejects wrong host and duplicate UUID', () => {
  assert.throws(() => nightjarGames(packet({ host: 'wrong', games: [], live: true }), host.id), { code: 'host_mismatch' });
  assert.throws(() => njList([rawGame, { ...rawGame, id: 43 }]), { code: 'duplicate_game_id' });
});
test('Cached Nightjar games do not fabricate live state or quit permissions', () => {
  const g = njList([{ ...rawGame, running: true, can_quit: true }], false).games[0];
  assert.equal(g.running, false); assert.equal(g.canQuit, false);
  assert.throws(() => launchArgs(njHost(), g, [g]), { code: 'stale_or_unavailable' });
});
test('Nightjar launch keeps remote game alive and uses UUID', () => {
  const games = njList().games;
  assert.deepEqual(launchArgs(njHost(), games[0], games), ['--host','host-a','--app','app-a','--quit-on-exit','--no-quit-after']);
});
test('Nightjar blocks switching to another active game', () => {
  const h = { ...njHost(), state: 'playing', running: { id: 99, uuid: 'other' } };
  const games = njList().games;
  assert.throws(() => launchArgs(h, games[0], games), { code: 'other_game_running' });
});
test('Nightjar same running game can resume', () => {
  const h = { ...njHost(), state: 'playing', running: { id: 42, uuid: 'app-a' } };
  const games = njList().games;
  assert.equal(launchArgs(h, games[0], games)[3], 'app-a');
});
test('Moonlight v6.2.0 CSV supports commas and CRLF', () => {
  const g = moonlightGames((header + moonRow).replaceAll('\n', '\r\n'), host.id).games[0];
  assert.equal(g.name, 'Game, Deluxe'); assert.equal(g.remoteId, 42);
  assert.equal(g.coverCandidate, 'file:///C:/cache/art.png');
  assert.equal(g.running, false); assert.equal(g.canQuit, false);
});
test('Moonlight malformed/unescaped quotes and nonzero status fail closed', () => {
  assert.throws(() => moonlightGames(header + '"Game "quoted"",42,true,false,false,true,"art"\n', host.id), { code: 'invalid_csv_row' });
  assert.throws(() => moonlightGames(header, host.id, 1), { code: 'provider_error' });
  assert.throws(() => moonlightGames('new format\n', host.id), { code: 'unsupported_csv' });
});
test('Moonlight launch uses name and refuses case-insensitive duplicates', () => {
  const games = moonlightGames(header + moonRow, host.id).games;
  assert.deepEqual(launchArgs(mlHost, games[0], games), ['stream','host-a','Game, Deluxe','--no-quit-after']);
  const another = { ...games[0], remoteId: 43, name: 'GAME, DELUXE', hidden: true };
  assert.throws(() => launchArgs(mlHost, games[0], [...games, another]), { code: 'ambiguous_game_name' });
});
test('No merging by title: host/client identity is part of the key', () => {
  const game = njList().games[0];
  assert.notEqual(gameKey(game), gameKey({ ...game, hostId: 'host-b' }));
  assert.notEqual(gameKey(game), gameKey({ ...game, client: 'moonlight' }));
});
test('Nightjar no-UUID launch also rejects ambiguous names', () => {
  const games = njList([{ ...rawGame, uuid: '' }, { ...rawGame, uuid: '', id: 43 }]).games;
  assert.throws(() => launchArgs(njHost(), games[0], games), { code: 'ambiguous_game_name' });
});
test('Hidden, offline and option-like names never become launch requests', () => {
  const g = njList([{ ...rawGame, hidden: true }]).games[0];
  assert.throws(() => launchArgs(njHost(), g, [g]), { code: 'stale_or_unavailable' });
  const games = moonlightGames(header + '"--quit-after",42,true,false,false,true,"art"\n', host.id).games;
  assert.throws(() => launchArgs(mlHost, games[0], games), { code: 'unsafe_cli_argument' });
});
test('Unreachable or malformed refresh retains previous library as stale', () => {
  const games = njList().games;
  assert.deepEqual(updateLibrary(games, { status: 'error' }), { stale: true, games: [{ ...games[0], live: false, running: false, canQuit: false }] });
});
test('First offline refresh can show existing client cache, but not launch it', () => {
  const cache = njList([rawGame], false);
  assert.equal(updateLibrary([], { status: 'ok', list: cache }).games.length, 1);
  assert.equal(updateLibrary([], { status: 'ok', list: cache }).games[0].live, false);
});
test('Only a successful live empty list may remove prior cached games', () => {
  assert.deepEqual(updateLibrary(njList().games, { status: 'ok', list: njList([]) }), { stale: false, games: [] });
});
test('Excessive output fails without parsing', () => {
  assert.throws(() => nightjarEnvelope('x'.repeat(4 * 1024 * 1024 + 1), 0), { code: 'output_limit' });
});
